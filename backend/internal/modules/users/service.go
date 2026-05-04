package users

import (
	"fmt"
	"time"

	"github.com/dev-portal/backend/internal/modules/roles"
	apperrors "github.com/dev-portal/backend/internal/pkg/errors"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// UserRepo is the minimal interface the users service needs.
// Using an interface allows clean unit testing without a real DB.
type UserRepo interface {
	Create(u *User) error
	Update(u *User) error
	FindByID(id uint) (*User, error)
	FindByIDWithRole(id uint) (*User, error)
	FindByGitHubID(id int64) (*User, error)
	FindByEmail(email string) (*User, error)
	FindAll() ([]User, error)
	FindByStatus(status string) ([]User, error)
	FindDevelopers() ([]User, error)
	FindActiveUsers() ([]User, error)
	FindByUsername(username string) (*User, error)
	FindByEmailOrUsername(identifier string) (*User, error)
	FindRoleBySlug(slug string) (*roles.Role, error)
	Delete(id uint) error
}

type Service struct {
	repo UserRepo
	db   *gorm.DB // used for transactional project_clients operations; nil in unit tests
}

func NewService(repo UserRepo, db *gorm.DB) *Service {
	return &Service{repo: repo, db: db}
}

func (s *Service) GetAllUsers() ([]UserResponse, error) {
	userList, err := s.repo.FindAll()
	if err != nil {
		return nil, err
	}
	return ToUserResponseList(userList), nil
}

func (s *Service) GetPendingUsers() ([]UserResponse, error) {
	userList, err := s.repo.FindByStatus(StatusPendingApproval)
	if err != nil {
		return nil, err
	}
	return ToUserResponseList(userList), nil
}

func (s *Service) ApproveUser(userID uint, roleID uint, approverID uint) error {
	user, err := s.repo.FindByID(userID)
	if err != nil {
		return apperrors.ErrNotFound
	}

	if user.Status != StatusPendingApproval {
		return fmt.Errorf("user is not pending approval")
	}

	now := time.Now()
	user.Status = StatusActive
	user.RoleID = &roleID
	user.ApprovedBy = &approverID
	user.ApprovedAt = &now

	return s.repo.Update(user)
}

func (s *Service) RejectUser(userID uint, rejectorID uint) error {
	user, err := s.repo.FindByID(userID)
	if err != nil {
		return apperrors.ErrNotFound
	}

	if user.Status != StatusPendingApproval {
		return fmt.Errorf("user is not pending approval")
	}

	now := time.Now()
	user.Status = StatusRejected
	user.RejectedBy = &rejectorID
	user.RejectedAt = &now

	return s.repo.Update(user)
}

func (s *Service) SuspendUser(userID uint) error {
	user, err := s.repo.FindByID(userID)
	if err != nil {
		return apperrors.ErrNotFound
	}

	if user.Status != StatusActive {
		return fmt.Errorf("user is not active")
	}

	now := time.Now()
	user.Status = StatusSuspended
	user.SuspendedAt = &now

	return s.repo.Update(user)
}

func (s *Service) ActivateUser(userID uint) error {
	user, err := s.repo.FindByID(userID)
	if err != nil {
		return apperrors.ErrNotFound
	}

	if user.Status != StatusSuspended && user.Status != StatusRejected {
		return fmt.Errorf("user cannot be activated from current status")
	}

	user.Status = StatusActive
	return s.repo.Update(user)
}

func (s *Service) UpdateDiscord(userID uint, req *UpdateDiscordRequest) error {
	user, err := s.repo.FindByID(userID)
	if err != nil {
		return apperrors.ErrNotFound
	}

	user.DiscordUserID = req.DiscordUserID
	user.DiscordUsername = req.DiscordUsername

	return s.repo.Update(user)
}

func (s *Service) GetDevelopers() ([]UserResponse, error) {
	userList, err := s.repo.FindDevelopers()
	if err != nil {
		return nil, err
	}
	return ToUserResponseList(userList), nil
}

// CreateUser creates a username/password user (client or reporter) by an authorized admin.
// createdBy is the ID of the admin performing the action (used for project_clients.created_by).
func (s *Service) CreateUser(req *CreateUserRequest, createdBy uint) (*UserResponse, error) {
	if req.RoleSlug != "client" && req.RoleSlug != "reporter" {
		return nil, fmt.Errorf("only client and reporter accounts can be created via this endpoint")
	}

	role, err := s.repo.FindRoleBySlug(req.RoleSlug)
	if err != nil {
		return nil, fmt.Errorf("role not found: %s", req.RoleSlug)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password")
	}

	username := req.Username
	hashStr := string(hash)
	now := time.Now()
	user := &User{
		Name:         req.Name,
		Email:        req.Email,
		Username:     &username,
		PasswordHash: &hashStr,
		RoleID:       &role.ID,
		Status:       StatusActive,
		ApprovedAt:   &now,
	}

	// When projectIDs are provided for a client, wrap everything in a transaction.
	if req.RoleSlug == "client" && len(req.ProjectIDs) > 0 && s.db != nil {
		err = s.db.Transaction(func(tx *gorm.DB) error {
			if err := tx.Create(user).Error; err != nil {
				return err
			}
			// Validate all project IDs exist and are not soft-deleted.
			var count int64
			if err := tx.Table("projects").
				Where("id IN ? AND deleted_at IS NULL", req.ProjectIDs).
				Count(&count).Error; err != nil {
				return err
			}
			if int(count) != len(req.ProjectIDs) {
				return fmt.Errorf("one or more project IDs are invalid or deleted")
			}
			for _, pid := range req.ProjectIDs {
				if err := tx.Table("project_clients").Create(map[string]interface{}{
					"project_id": pid,
					"client_id":  user.ID,
					"created_by": createdBy,
					"created_at": now,
					"updated_at": now,
				}).Error; err != nil {
					return err
				}
			}
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("failed to create user: %w", err)
		}
	} else {
		if err := s.repo.Create(user); err != nil {
			return nil, fmt.Errorf("failed to create user: %w", err)
		}
	}

	user, _ = s.repo.FindByIDWithRole(user.ID)
	resp := ToUserResponse(user)
	return &resp, nil
}

// GetUserProjects returns the projects a client user is assigned to.
func (s *Service) GetUserProjects(userID uint) ([]ProjectSummary, error) {
	if s.db == nil {
		return nil, fmt.Errorf("database not available")
	}
	type row struct {
		ID   uint   `gorm:"column:id"`
		Name string `gorm:"column:name"`
		Slug string `gorm:"column:slug"`
	}
	var rows []row
	err := s.db.Table("projects").
		Select("projects.id, projects.name, projects.slug").
		Joins("JOIN project_clients ON project_clients.project_id = projects.id AND project_clients.deleted_at IS NULL").
		Where("project_clients.client_id = ? AND projects.deleted_at IS NULL", userID).
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	result := make([]ProjectSummary, len(rows))
	for i, r := range rows {
		result[i] = ProjectSummary{ID: r.ID, Name: r.Name, Slug: r.Slug}
	}
	return result, nil
}

// SyncUserProjects replaces a client's project access using soft-delete semantics:
// - Removes (soft-deletes) access to projects no longer in projectIDs.
// - Restores access to previously removed projects if re-selected.
// - Adds new project_clients records for genuinely new assignments.
func (s *Service) SyncUserProjects(userID uint, projectIDs []uint, updatedBy uint) error {
	if s.db == nil {
		return fmt.Errorf("database not available")
	}
	return s.db.Transaction(func(tx *gorm.DB) error {
		// Collect current active project IDs for this client.
		var currentIDs []uint
		tx.Table("project_clients").
			Where("client_id = ? AND deleted_at IS NULL", userID).
			Pluck("project_id", &currentIDs)

		currentSet := make(map[uint]bool, len(currentIDs))
		for _, id := range currentIDs {
			currentSet[id] = true
		}
		newSet := make(map[uint]bool, len(projectIDs))
		for _, id := range projectIDs {
			newSet[id] = true
		}

		// Soft-delete relations that are no longer selected.
		for _, id := range currentIDs {
			if !newSet[id] {
				if err := tx.Table("project_clients").
					Where("client_id = ? AND project_id = ? AND deleted_at IS NULL", userID, id).
					Update("deleted_at", time.Now()).Error; err != nil {
					return err
				}
			}
		}

		now := time.Now()
		// Add or restore relations for newly selected projects.
		for _, pid := range projectIDs {
			if currentSet[pid] {
				continue // already active, skip
			}
			// Try to restore a soft-deleted record first.
			result := tx.Table("project_clients").
				Where("client_id = ? AND project_id = ?", userID, pid).
				Updates(map[string]interface{}{"deleted_at": nil, "updated_at": now})
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected == 0 {
				// No existing record — create a new one.
				if err := tx.Table("project_clients").Create(map[string]interface{}{
					"project_id": pid,
					"client_id":  userID,
					"created_by": updatedBy,
					"created_at": now,
					"updated_at": now,
				}).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
}

// SetPassword allows an admin to set/reset a user's password.
func (s *Service) SetPassword(targetUserID uint, req *SetPasswordRequest) error {
	user, err := s.repo.FindByID(targetUserID)
	if err != nil {
		return apperrors.ErrNotFound
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash password")
	}

	hashStr := string(hash)
	user.PasswordHash = &hashStr
	return s.repo.Update(user)
}

func (s *Service) GetUserByID(userID uint) (*UserResponse, error) {
	user, err := s.repo.FindByIDWithRole(userID)
	if err != nil {
		return nil, apperrors.ErrNotFound
	}
	resp := ToUserResponse(user)
	return &resp, nil
}
