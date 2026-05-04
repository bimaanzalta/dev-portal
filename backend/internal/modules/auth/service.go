package auth

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/dev-portal/backend/internal/config"
	"github.com/dev-portal/backend/internal/modules/users"
	"github.com/dev-portal/backend/internal/pkg/security"
	"golang.org/x/crypto/bcrypt"
)

// UserRepository is the minimal interface the auth service needs.
type UserRepository interface {
	FindByGitHubID(id int64) (*users.User, error)
	FindByEmail(email string) (*users.User, error)
	FindByIDWithRole(id uint) (*users.User, error)
	FindByEmailOrUsername(identifier string) (*users.User, error)
	Create(u *users.User) error
	Update(u *users.User) error
}

type Service struct {
	cfg      *config.Config
	userRepo UserRepository
}

func NewService(cfg *config.Config, userRepo *users.Repository) *Service {
	return &Service{cfg: cfg, userRepo: userRepo}
}

// NewServiceWithRepo is used in tests to inject a custom UserRepository.
func NewServiceWithRepo(cfg *config.Config, userRepo UserRepository) *Service {
	return &Service{cfg: cfg, userRepo: userRepo}
}

func (s *Service) GetGitHubAuthURL() string {
	return fmt.Sprintf(
		"https://github.com/login/oauth/authorize?client_id=%s&redirect_uri=%s&scope=user:email",
		s.cfg.GitHub.ClientID,
		s.cfg.GitHub.CallbackURL,
	)
}

func (s *Service) ExchangeCodeForToken(code string) (*TokenResponse, error) {
	req, err := http.NewRequest("POST", "https://github.com/login/oauth/access_token", nil)
	if err != nil {
		return nil, err
	}

	q := req.URL.Query()
	q.Add("client_id", s.cfg.GitHub.ClientID)
	q.Add("client_secret", s.cfg.GitHub.ClientSecret)
	q.Add("code", code)
	req.URL.RawQuery = q.Encode()
	req.Header.Set("Accept", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var tokenResp TokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return nil, err
	}

	if tokenResp.AccessToken == "" {
		return nil, fmt.Errorf("failed to get access token from GitHub")
	}

	return &tokenResp, nil
}

func (s *Service) GetGitHubUser(accessToken string) (*GitHubUser, error) {
	req, err := http.NewRequest("GET", "https://api.github.com/user", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var ghUser GitHubUser
	if err := json.Unmarshal(body, &ghUser); err != nil {
		return nil, err
	}

	if ghUser.ID == 0 {
		return nil, fmt.Errorf("invalid GitHub user response")
	}

	// If no public email, fetch from emails endpoint
	if ghUser.Email == "" {
		ghUser.Email, _ = s.fetchPrimaryEmail(accessToken)
	}

	return &ghUser, nil
}

func (s *Service) fetchPrimaryEmail(accessToken string) (string, error) {
	req, err := http.NewRequest("GET", "https://api.github.com/user/emails", nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var emails []struct {
		Email   string `json:"email"`
		Primary bool   `json:"primary"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&emails); err != nil {
		return "", err
	}

	for _, e := range emails {
		if e.Primary {
			return e.Email, nil
		}
	}
	if len(emails) > 0 {
		return emails[0].Email, nil
	}
	return "", nil
}

func (s *Service) HandleGitHubCallback(ghUser *GitHubUser) (*users.User, string, error) {
	// Check if user exists by GitHub ID
	user, err := s.userRepo.FindByGitHubID(ghUser.ID)
	if err != nil {
		// Not found by GitHub ID — check if email already exists (e.g. seeded or manually created)
		user, err = s.userRepo.FindByEmail(ghUser.Email)
		if err != nil {
			// Truly new user — create with pending status
			user = &users.User{
				Name:            ghUser.Name,
				Email:           ghUser.Email,
				GitHubID:        &ghUser.ID,
				GitHubUsername:  &ghUser.Login,
				GitHubEmail:     &ghUser.Email,
				GitHubAvatarURL: &ghUser.AvatarURL,
				AvatarURL:       &ghUser.AvatarURL,
				Status:          users.StatusPendingApproval,
			}
			if user.Name == "" {
				user.Name = ghUser.Login
			}
			if err := s.userRepo.Create(user); err != nil {
				return nil, "", fmt.Errorf("failed to create user: %w", err)
			}
		} else {
			// Existing account found by email — link GitHub identity
			user.GitHubID = &ghUser.ID
			user.GitHubUsername = &ghUser.Login
			user.GitHubEmail = &ghUser.Email
			user.GitHubAvatarURL = &ghUser.AvatarURL
			if user.AvatarURL == nil || *user.AvatarURL == "" {
				user.AvatarURL = &ghUser.AvatarURL
			}
			if user.Name == "" {
				user.Name = ghUser.Name
				if user.Name == "" {
					user.Name = ghUser.Login
				}
			}
			if user.Status == users.StatusActive {
				now := time.Now()
				user.LastLoginAt = &now
			}
			if err := s.userRepo.Update(user); err != nil {
				return nil, "", fmt.Errorf("failed to link GitHub account: %w", err)
			}
		}
	} else {
		// Update GitHub info
		user.GitHubUsername = &ghUser.Login
		user.GitHubEmail = &ghUser.Email
		user.GitHubAvatarURL = &ghUser.AvatarURL
		user.AvatarURL = &ghUser.AvatarURL

		if user.Status == users.StatusActive {
			now := time.Now()
			user.LastLoginAt = &now
		}

		if err := s.userRepo.Update(user); err != nil {
			return nil, "", fmt.Errorf("failed to update user: %w", err)
		}
	}

	// Load role
	if user.RoleID != nil {
		user, _ = s.userRepo.FindByIDWithRole(user.ID)
	}

	var roleID uint
	if user.RoleID != nil {
		roleID = *user.RoleID
	}

	token, err := security.GenerateToken(s.cfg.JWT.Secret, user.ID, roleID, user.Status)
	if err != nil {
		return nil, "", fmt.Errorf("failed to generate token: %w", err)
	}

	return user, token, nil
}

// Login authenticates a user by email/username and password.
// Only active users with a password hash may log in this way.
func (s *Service) Login(identifier, password string) (*users.User, string, error) {
	user, err := s.userRepo.FindByEmailOrUsername(identifier)
	if err != nil {
		return nil, "", fmt.Errorf("invalid credentials")
	}

	if user.PasswordHash == nil || *user.PasswordHash == "" {
		return nil, "", fmt.Errorf("password login is not enabled for this account")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(*user.PasswordHash), []byte(password)); err != nil {
		return nil, "", fmt.Errorf("invalid credentials")
	}

	switch user.Status {
	case users.StatusActive:
		// ok
	case users.StatusPendingApproval:
		return nil, "", fmt.Errorf("account is pending approval")
	case users.StatusRejected:
		return nil, "", fmt.Errorf("account has been rejected")
	case users.StatusSuspended:
		return nil, "", fmt.Errorf("account is suspended")
	default:
		return nil, "", fmt.Errorf("account is not active")
	}

	now := time.Now()
	user.LastLoginAt = &now
	_ = s.userRepo.Update(user)

	if user.RoleID != nil {
		user, _ = s.userRepo.FindByIDWithRole(user.ID)
	}

	var roleID uint
	if user.RoleID != nil {
		roleID = *user.RoleID
	}

	token, err := security.GenerateToken(s.cfg.JWT.Secret, user.ID, roleID, user.Status)
	if err != nil {
		return nil, "", fmt.Errorf("failed to generate token: %w", err)
	}

	return user, token, nil
}

// IssueToken generates a fresh JWT. Used by the /auth/me endpoint to transparently
// refresh a stale token when the DB state (role, status) has changed.
func (s *Service) IssueToken(userID uint, roleID uint, status string) (string, error) {
	return security.GenerateToken(s.cfg.JWT.Secret, userID, roleID, status)
}

func (s *Service) GetCurrentUser(userID uint) (*MeResponse, error) {
	user, err := s.userRepo.FindByIDWithRole(userID)
	if err != nil {
		return nil, err
	}

	resp := &MeResponse{
		ID:              user.ID,
		Name:            user.Name,
		Email:           user.Email,
		AvatarURL:       user.AvatarURL,
		Status:          user.Status,
		RoleID:          user.RoleID,
		GitHubUsername:  user.GitHubUsername,
		DiscordUserID:   user.DiscordUserID,
		DiscordUsername: user.DiscordUsername,
	}

	if user.Role != nil {
		resp.RoleName = &user.Role.Name
		resp.RoleSlug = &user.Role.Slug
	}

	return resp, nil
}
