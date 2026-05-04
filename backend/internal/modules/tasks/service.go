package tasks

import (
	"fmt"
	"time"

	"github.com/dev-portal/backend/internal/pkg/constants"
	apperrors "github.com/dev-portal/backend/internal/pkg/errors"
	"github.com/dev-portal/backend/internal/pkg/validator"
)

// TaskRepo is the interface the service depends on, enabling clean unit tests.
type TaskRepo interface {
	Create(task *DeveloperTask) error
	Update(task *DeveloperTask) error
	Delete(id uint) error
	FindByID(id uint) (*DeveloperTask, error)
	FindAll(ownerID *uint, projectID *uint, status, priority string) ([]DeveloperTask, error)
	FindByOwnerOrCreator(userID uint, status, priority string) ([]DeveloperTask, error)
}

type Service struct {
	repo TaskRepo
}

func NewService(repo TaskRepo) *Service {
	return &Service{repo: repo}
}

// isManager returns true for roles with full task management access.
func isManager(roleSlug string) bool {
	return roleSlug == constants.RoleSuperAdmin ||
		roleSlug == constants.RoleLeadDeveloper ||
		roleSlug == constants.RoleProjectManager
}

func (s *Service) Create(req *CreateTaskRequest, createdBy uint) (*TaskResponse, error) {
	if !validator.IsValidTaskPriority(req.Priority) {
		return nil, fmt.Errorf("invalid priority: %s", req.Priority)
	}

	status := req.Status
	if status == "" {
		status = constants.TaskStatusTodo
	}
	if !validator.IsValidTaskStatus(status) {
		return nil, fmt.Errorf("invalid status: %s", status)
	}

	task := &DeveloperTask{
		Title:            req.Title,
		Description:      req.Description,
		Priority:         req.Priority,
		Status:           status,
		ProjectID:        req.ProjectID,
		OwnerID:          req.OwnerID,
		CreatedBy:        createdBy,
		Notes:            req.Notes,
		DiscordThreadURL: req.DiscordThreadURL,
		Source:           req.Source,
	}

	if err := parseDate(req.StartDate, &task.StartDate); err != nil {
		return nil, fmt.Errorf("invalid start_date: %w", err)
	}
	if err := parseDate(req.EndDate, &task.EndDate); err != nil {
		return nil, fmt.Errorf("invalid end_date: %w", err)
	}

	if status == constants.TaskStatusCompleted {
		now := time.Now()
		task.CompletedDate = &now
	}

	if err := s.repo.Create(task); err != nil {
		return nil, fmt.Errorf("failed to create task: %w", err)
	}

	task, _ = s.repo.FindByID(task.ID)
	resp := ToTaskResponse(task)
	return &resp, nil
}

func (s *Service) GetByID(id uint) (*TaskResponse, error) {
	task, err := s.repo.FindByID(id)
	if err != nil {
		return nil, apperrors.ErrNotFound
	}
	resp := ToTaskResponse(task)
	return &resp, nil
}

// GetAll returns tasks. If callerRole is developer, only returns tasks owned by or created by callerID.
func (s *Service) GetAll(callerID uint, callerRole string, projectID *uint, status, priority string) ([]TaskResponse, error) {
	var tasks []DeveloperTask
	var err error

	if isManager(callerRole) {
		tasks, err = s.repo.FindAll(nil, projectID, status, priority)
	} else {
		// Developer: only their own tasks
		tasks, err = s.repo.FindByOwnerOrCreator(callerID, status, priority)
	}

	if err != nil {
		return nil, err
	}
	return ToTaskResponseList(tasks), nil
}

// GetMy returns tasks for which the caller is owner or creator.
func (s *Service) GetMy(callerID uint, status, priority string) ([]TaskResponse, error) {
	tasks, err := s.repo.FindByOwnerOrCreator(callerID, status, priority)
	if err != nil {
		return nil, err
	}
	return ToTaskResponseList(tasks), nil
}

func (s *Service) Update(id uint, req *UpdateTaskRequest, callerID uint, callerRole string) (*TaskResponse, error) {
	task, err := s.repo.FindByID(id)
	if err != nil {
		return nil, apperrors.ErrNotFound
	}

	if !isManager(callerRole) {
		return nil, apperrors.ErrForbidden
	}

	if req.Title != nil {
		task.Title = *req.Title
	}
	if req.Description != nil {
		task.Description = req.Description
	}
	if req.Priority != nil {
		if !validator.IsValidTaskPriority(*req.Priority) {
			return nil, fmt.Errorf("invalid priority: %s", *req.Priority)
		}
		task.Priority = *req.Priority
	}
	if req.Status != nil {
		if !validator.IsValidTaskStatus(*req.Status) {
			return nil, fmt.Errorf("invalid status: %s", *req.Status)
		}
		oldStatus := task.Status
		task.Status = *req.Status
		applyCompletedDate(task, oldStatus, *req.Status)
	}
	if req.ProjectID != nil {
		task.ProjectID = req.ProjectID
	}
	if req.OwnerID != nil {
		task.OwnerID = req.OwnerID
	}
	if req.StartDate != nil {
		if err := parseDate(req.StartDate, &task.StartDate); err != nil {
			return nil, fmt.Errorf("invalid start_date: %w", err)
		}
	}
	if req.EndDate != nil {
		if err := parseDate(req.EndDate, &task.EndDate); err != nil {
			return nil, fmt.Errorf("invalid end_date: %w", err)
		}
	}
	if req.Notes != nil {
		task.Notes = req.Notes
	}
	if req.DiscordThreadURL != nil {
		task.DiscordThreadURL = req.DiscordThreadURL
	}
	if req.Source != nil {
		task.Source = req.Source
	}

	if err := s.repo.Update(task); err != nil {
		return nil, err
	}

	task, _ = s.repo.FindByID(task.ID)
	resp := ToTaskResponse(task)
	return &resp, nil
}

func (s *Service) Delete(id uint, callerRole string) error {
	if !isManager(callerRole) {
		return apperrors.ErrForbidden
	}
	_, err := s.repo.FindByID(id)
	if err != nil {
		return apperrors.ErrNotFound
	}
	return s.repo.Delete(id)
}

func (s *Service) UpdateStatus(id uint, newStatus string, callerID uint, callerRole string) (*TaskResponse, error) {
	if !validator.IsValidTaskStatus(newStatus) {
		return nil, fmt.Errorf("invalid status: %s", newStatus)
	}

	task, err := s.repo.FindByID(id)
	if err != nil {
		return nil, apperrors.ErrNotFound
	}

	// Developer can only update tasks they own or created.
	if !isManager(callerRole) {
		ownerMatch := task.OwnerID != nil && *task.OwnerID == callerID
		if !ownerMatch && task.CreatedBy != callerID {
			return nil, apperrors.ErrForbidden
		}
	}

	oldStatus := task.Status
	task.Status = newStatus
	applyCompletedDate(task, oldStatus, newStatus)

	if err := s.repo.Update(task); err != nil {
		return nil, err
	}

	task, _ = s.repo.FindByID(task.ID)
	resp := ToTaskResponse(task)
	return &resp, nil
}

func (s *Service) UpdateOwner(id uint, ownerID *uint, callerRole string) (*TaskResponse, error) {
	if !isManager(callerRole) {
		return nil, apperrors.ErrForbidden
	}

	task, err := s.repo.FindByID(id)
	if err != nil {
		return nil, apperrors.ErrNotFound
	}

	task.OwnerID = ownerID

	if err := s.repo.Update(task); err != nil {
		return nil, err
	}

	task, _ = s.repo.FindByID(task.ID)
	resp := ToTaskResponse(task)
	return &resp, nil
}

func (s *Service) UpdatePriority(id uint, priority string, callerRole string) (*TaskResponse, error) {
	if !isManager(callerRole) {
		return nil, apperrors.ErrForbidden
	}
	if !validator.IsValidTaskPriority(priority) {
		return nil, fmt.Errorf("invalid priority: %s", priority)
	}

	task, err := s.repo.FindByID(id)
	if err != nil {
		return nil, apperrors.ErrNotFound
	}

	task.Priority = priority

	if err := s.repo.Update(task); err != nil {
		return nil, err
	}

	task, _ = s.repo.FindByID(task.ID)
	resp := ToTaskResponse(task)
	return &resp, nil
}

// --- Helpers ---

// applyCompletedDate sets or clears completed_date based on status transition.
func applyCompletedDate(task *DeveloperTask, oldStatus, newStatus string) {
	if newStatus == constants.TaskStatusCompleted && oldStatus != constants.TaskStatusCompleted {
		now := time.Now()
		task.CompletedDate = &now
	} else if newStatus != constants.TaskStatusCompleted {
		task.CompletedDate = nil
	}
}

// parseDate parses an optional "2006-01-02" date string into a *time.Time.
func parseDate(s *string, dest **time.Time) error {
	if s == nil || *s == "" {
		*dest = nil
		return nil
	}
	t, err := time.Parse("2006-01-02", *s)
	if err != nil {
		return err
	}
	*dest = &t
	return nil
}
