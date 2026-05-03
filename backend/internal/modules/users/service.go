package users

import (
	"fmt"
	"time"

	apperrors "github.com/dev-portal/backend/internal/pkg/errors"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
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
