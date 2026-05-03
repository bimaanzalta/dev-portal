package tickets

import (
	"fmt"
	"time"

	"github.com/dev-portal/backend/internal/modules/activity"
	"github.com/dev-portal/backend/internal/pkg/constants"
	apperrors "github.com/dev-portal/backend/internal/pkg/errors"
	"github.com/dev-portal/backend/internal/pkg/validator"
)

type Service struct {
	repo         *Repository
	activityRepo *activity.Repository
}

func NewService(repo *Repository, activityRepo *activity.Repository) *Service {
	return &Service{repo: repo, activityRepo: activityRepo}
}

func (s *Service) Create(req *CreateTicketRequest, createdBy uint) (*TicketDetailResponse, error) {
	if !validator.IsValidTicketType(req.Type) {
		return nil, fmt.Errorf("invalid ticket type: %s", req.Type)
	}

	priority := req.Priority
	if priority == "" {
		priority = constants.PriorityMedium
	}
	if !validator.IsValidTicketPriority(priority) {
		return nil, fmt.Errorf("invalid priority: %s", priority)
	}

	ticketNumber, err := s.repo.GenerateTicketNumber(req.ProjectID)
	if err != nil {
		return nil, err
	}

	ticket := &Ticket{
		TicketNumber:   ticketNumber,
		ProjectID:      req.ProjectID,
		Title:          req.Title,
		Description:    req.Description,
		Type:           req.Type,
		Status:         constants.TicketStatusNew,
		Priority:       priority,
		CreatedBy:      createdBy,
		EstimatedHours: req.EstimatedHours,
	}

	if req.DueDate != nil {
		t, err := time.Parse("2006-01-02", *req.DueDate)
		if err == nil {
			ticket.DueDate = &t
		}
	}

	if err := s.repo.Create(ticket); err != nil {
		return nil, err
	}

	// Log activity
	s.activityRepo.Create(&activity.TicketActivity{
		TicketID:  ticket.ID,
		UserID:    createdBy,
		Action:    constants.ActionCreated,
		CreatedAt: time.Now(),
	})

	ticket, _ = s.repo.FindByID(ticket.ID)
	return s.toDetailResponse(ticket), nil
}

func (s *Service) GetByID(id uint) (*TicketDetailResponse, error) {
	ticket, err := s.repo.FindByID(id)
	if err != nil {
		return nil, apperrors.ErrNotFound
	}
	return s.toDetailResponse(ticket), nil
}

func (s *Service) GetByTicketNumber(ticketNumber string) (*TicketDetailResponse, error) {
	ticket, err := s.repo.FindByTicketNumber(ticketNumber)
	if err != nil {
		return nil, apperrors.ErrNotFound
	}
	return s.toDetailResponse(ticket), nil
}

func (s *Service) GetAll(projectID *uint, status, priority, ticketType string, assigneeID *uint, createdBy *uint) ([]TicketResponse, error) {
	tickets, err := s.repo.FindAll(projectID, status, priority, ticketType, assigneeID, createdBy)
	if err != nil {
		return nil, err
	}
	return ToTicketResponseList(tickets), nil
}

func (s *Service) Update(id uint, req *UpdateTicketRequest, userID uint) (*TicketResponse, error) {
	ticket, err := s.repo.FindByID(id)
	if err != nil {
		return nil, apperrors.ErrNotFound
	}

	if req.Title != nil {
		ticket.Title = *req.Title
	}
	if req.Description != nil {
		ticket.Description = req.Description
	}
	if req.Type != nil {
		if !validator.IsValidTicketType(*req.Type) {
			return nil, fmt.Errorf("invalid ticket type: %s", *req.Type)
		}
		ticket.Type = *req.Type
	}
	if req.Priority != nil {
		if !validator.IsValidTicketPriority(*req.Priority) {
			return nil, fmt.Errorf("invalid priority: %s", *req.Priority)
		}
		oldPriority := ticket.Priority
		ticket.Priority = *req.Priority
		s.logFieldChange(ticket.ID, userID, constants.ActionPriorityChanged, "priority", oldPriority, *req.Priority)
	}
	if req.DueDate != nil {
		t, err := time.Parse("2006-01-02", *req.DueDate)
		if err == nil {
			oldDue := ""
			if ticket.DueDate != nil {
				oldDue = ticket.DueDate.Format("2006-01-02")
			}
			ticket.DueDate = &t
			s.logFieldChange(ticket.ID, userID, constants.ActionDueDateChanged, "due_date", oldDue, *req.DueDate)
		}
	}
	if req.EstimatedHours != nil {
		ticket.EstimatedHours = req.EstimatedHours
	}

	if err := s.repo.Update(ticket); err != nil {
		return nil, err
	}

	resp := ToTicketResponse(ticket)
	return &resp, nil
}

func (s *Service) Assign(ticketID uint, req *AssignTicketRequest, assignedBy uint) error {
	ticket, err := s.repo.FindByID(ticketID)
	if err != nil {
		return apperrors.ErrNotFound
	}

	now := time.Now()
	for _, devID := range req.DeveloperIDs {
		if s.repo.IsAssignee(ticketID, devID) {
			continue
		}
		assignee := &TicketAssignee{
			TicketID:    ticketID,
			DeveloperID: devID,
			AssignedBy:  assignedBy,
			AssignedAt:  now,
		}
		if err := s.repo.AddAssignee(assignee); err != nil {
			return err
		}

		devIDStr := fmt.Sprintf("%d", devID)
		s.logFieldChange(ticketID, assignedBy, constants.ActionAssigneeAdded, "assignee", "", devIDStr)
	}

	// Set primary assignee to first if not set
	if ticket.PrimaryAssigneeID == nil && len(req.DeveloperIDs) > 0 {
		ticket.PrimaryAssigneeID = &req.DeveloperIDs[0]
	}

	// Update status to assigned if still new
	if ticket.Status == constants.TicketStatusNew || ticket.Status == constants.TicketStatusReopened {
		ticket.Status = constants.TicketStatusAssigned
		ticket.AssignedAt = &now
	}

	return s.repo.Update(ticket)
}

func (s *Service) UpdateStatus(ticketID uint, newStatus string, userID uint) error {
	if !validator.IsValidTicketStatus(newStatus) {
		return fmt.Errorf("invalid ticket status: %s", newStatus)
	}

	ticket, err := s.repo.FindByID(ticketID)
	if err != nil {
		return apperrors.ErrNotFound
	}

	if !validator.IsValidTransition(ticket.Status, newStatus) {
		return fmt.Errorf("cannot transition from %s to %s", ticket.Status, newStatus)
	}

	oldStatus := ticket.Status
	ticket.Status = newStatus

	now := time.Now()
	switch newStatus {
	case constants.TicketStatusInProgress:
		if ticket.StartedAt == nil {
			ticket.StartedAt = &now
		}
	case constants.TicketStatusResolved:
		ticket.ResolvedAt = &now
	case constants.TicketStatusClosed:
		ticket.ClosedAt = &now
	}

	if err := s.repo.Update(ticket); err != nil {
		return err
	}

	s.logFieldChange(ticketID, userID, constants.ActionStatusChanged, "status", oldStatus, newStatus)
	return nil
}

func (s *Service) UpdatePriority(ticketID uint, newPriority string, userID uint) error {
	if !validator.IsValidTicketPriority(newPriority) {
		return fmt.Errorf("invalid priority: %s", newPriority)
	}

	ticket, err := s.repo.FindByID(ticketID)
	if err != nil {
		return apperrors.ErrNotFound
	}

	oldPriority := ticket.Priority
	ticket.Priority = newPriority

	if err := s.repo.Update(ticket); err != nil {
		return err
	}

	s.logFieldChange(ticketID, userID, constants.ActionPriorityChanged, "priority", oldPriority, newPriority)
	return nil
}

func (s *Service) Close(ticketID uint, userID uint) error {
	ticket, err := s.repo.FindByID(ticketID)
	if err != nil {
		return apperrors.ErrNotFound
	}

	if ticket.Status != constants.TicketStatusResolved && ticket.Status != constants.TicketStatusNeedFeedback {
		if !validator.IsValidTransition(ticket.Status, constants.TicketStatusClosed) {
			return fmt.Errorf("ticket cannot be closed from status: %s", ticket.Status)
		}
	}

	now := time.Now()
	oldStatus := ticket.Status
	ticket.Status = constants.TicketStatusClosed
	ticket.ClosedAt = &now

	if err := s.repo.Update(ticket); err != nil {
		return err
	}

	s.logFieldChange(ticketID, userID, constants.ActionClosed, "status", oldStatus, constants.TicketStatusClosed)
	return nil
}

func (s *Service) Reopen(ticketID uint, userID uint) error {
	ticket, err := s.repo.FindByID(ticketID)
	if err != nil {
		return apperrors.ErrNotFound
	}

	if ticket.Status != constants.TicketStatusClosed && ticket.Status != constants.TicketStatusResolved {
		return fmt.Errorf("ticket cannot be reopened from status: %s", ticket.Status)
	}

	oldStatus := ticket.Status
	ticket.Status = constants.TicketStatusReopened

	if err := s.repo.Update(ticket); err != nil {
		return err
	}

	s.logFieldChange(ticketID, userID, constants.ActionReopened, "status", oldStatus, constants.TicketStatusReopened)
	return nil
}

func (s *Service) logFieldChange(ticketID, userID uint, action, field, oldVal, newVal string) {
	s.activityRepo.Create(&activity.TicketActivity{
		TicketID:  ticketID,
		UserID:    userID,
		Action:    action,
		Field:     &field,
		OldValue:  &oldVal,
		NewValue:  &newVal,
		CreatedAt: time.Now(),
	})
}

func (s *Service) toDetailResponse(ticket *Ticket) *TicketDetailResponse {
	resp := &TicketDetailResponse{
		TicketResponse: ToTicketResponse(ticket),
	}

	assignees := make([]AssigneeResponse, len(ticket.Assignees))
	for i, a := range ticket.Assignees {
		assignees[i] = AssigneeResponse{
			ID:          a.ID,
			DeveloperID: a.DeveloperID,
			Name:        a.Developer.Name,
			Email:       a.Developer.Email,
			AvatarURL:   a.Developer.AvatarURL,
			AssignedAt:  a.AssignedAt.Format("2006-01-02T15:04:05Z"),
		}
	}
	resp.Assignees = assignees

	return resp
}
