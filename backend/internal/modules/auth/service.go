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
)

type Service struct {
	cfg      *config.Config
	userRepo *users.Repository
}

func NewService(cfg *config.Config, userRepo *users.Repository) *Service {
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
		// Create new user with pending status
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
