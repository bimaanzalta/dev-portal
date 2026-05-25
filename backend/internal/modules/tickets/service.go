package tickets

import (
	"fmt"
	"mime/multipart"
	"time"

	"github.com/dev-portal/backend/internal/modules/activity"
	"github.com/dev-portal/backend/internal/pkg/constants"
	apperrors "github.com/dev-portal/backend/internal/pkg/errors"
	"github.com/dev-portal/backend/internal/pkg/storage"
	"github.com/dev-portal/backend/internal/pkg/validator"
)

// NotifyFn is called after a successful ticket assignment to send Discord notifications.
// It must never block ticket operations — implementations should fire-and-forget.
type NotifyFn func(projectID uint, ticketNumber, title string, assignees []NotifyAssignee)

type Service struct {
	repo         *Repository
	activityRepo *activity.Repository
	storageSvc   *storage.Service
	notifyFn     NotifyFn // optional; nil means no notification
	maxAttach    int
}

func NewService(repo *Repository, activityRepo *activity.Repository, storageSvc *storage.Service, maxAttach int, notifyFn NotifyFn) *Service {
	return &Service{repo: repo, activityRepo: activityRepo, storageSvc: storageSvc, maxAttach: maxAttach, notifyFn: notifyFn}
}

// Create creates a ticket and optionally saves uploaded file attachments.
// files may be nil — the ticket is created regardless.
func (s *Service) CreateWithFiles(req *CreateTicketRequest, createdBy uint, files []*multipart.FileHeader) (*TicketDetailResponse, error) {
	// Validate files before touching the DB.
	if len(files) > s.maxAttach {
		return nil, fmt.Errorf("too many files: maximum %d attachments allowed", s.maxAttach)
	}
	for _, fh := range files {
		if err := s.storageSvc.ValidateFile(fh); err != nil {
			return nil, err
		}
	}

	detail, err := s.Create(req, createdBy)
	if err != nil {
		return nil, err
	}

	for _, fh := range files {
		saved, err := s.storageSvc.Save(fh)
		if err != nil {
			// Best-effort: skip failed files, ticket creation already succeeded.
			continue
		}
		att := &TicketAttachment{
			TicketID:     detail.ID,
			UploadedBy:   &createdBy,
			OriginalName: saved.OriginalName,
			FileName:     saved.StoredName,
			FilePath:     saved.FilePath,
			StorageDisk:  "local",
			FileExt:      saved.FileExt,
			MimeType:     saved.MimeType,
			FileSize:     saved.FileSize,
		}
		if err := s.repo.CreateAttachment(att); err != nil {
			s.storageSvc.Delete(saved.StoredName)
			continue
		}
		fieldName := saved.OriginalName
		s.activityRepo.Create(&activity.TicketActivity{
			TicketID:  detail.ID,
			UserID:    &createdBy,
			Action:    constants.ActionAttachmentAdded,
			Field:     &fieldName,
			CreatedAt: time.Now(),
		})
	}

	return detail, nil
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
		CreatedBy:      &createdBy,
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
		UserID:    &createdBy,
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

func (s *Service) Assign(ticketID uint, req *AssignTicketRequest, assignedBy uint) (*TicketDetailResponse, error) {
	ticket, err := s.repo.FindByID(ticketID)
	if err != nil {
		return nil, apperrors.ErrNotFound
	}

	now := time.Now()

	// Build set of current active assignee developer IDs.
	currentAssignees, _ := s.repo.FindAssignees(ticketID)
	currentSet := make(map[uint]bool, len(currentAssignees))
	for _, a := range currentAssignees {
		currentSet[a.DeveloperID] = true
	}

	// Build set of requested developer IDs.
	newSet := make(map[uint]bool, len(req.DeveloperIDs))
	for _, id := range req.DeveloperIDs {
		newSet[id] = true
	}

	// Remove assignees that are no longer in the list.
	for _, a := range currentAssignees {
		if !newSet[a.DeveloperID] {
			if err := s.repo.RemoveAssignee(ticketID, a.DeveloperID); err != nil {
				return nil, err
			}
			devIDStr := fmt.Sprintf("%d", a.DeveloperID)
			s.logFieldChange(ticketID, assignedBy, constants.ActionAssigneeRemoved, "assignee", devIDStr, "")
		}
	}

	// Add or restore assignees that are new to the list.
	for _, devID := range req.DeveloperIDs {
		if currentSet[devID] {
			continue // already active — skip
		}
		// Try to restore a soft-deleted record first.
		if existing, err := s.repo.FindSoftDeletedAssignee(ticketID, devID); err == nil {
			if restoreErr := s.repo.RestoreAssignee(existing.ID); restoreErr != nil {
				return nil, restoreErr
			}
		} else {
			// No prior record — create a new one.
			assignee := &TicketAssignee{
				TicketID:    ticketID,
				DeveloperID: devID,
				AssignedBy:  assignedBy,
				AssignedAt:  now,
			}
			if err := s.repo.AddAssignee(assignee); err != nil {
				return nil, err
			}
		}
		devIDStr := fmt.Sprintf("%d", devID)
		s.logFieldChange(ticketID, assignedBy, constants.ActionAssigneeAdded, "assignee", "", devIDStr)
	}

	// Resolve primary assignee: use explicit value, fallback to first, clear when no assignees.
	if req.PrimaryAssigneeID != nil {
		ticket.PrimaryAssigneeID = req.PrimaryAssigneeID
	} else if len(req.DeveloperIDs) > 0 {
		if ticket.PrimaryAssigneeID == nil || !newSet[*ticket.PrimaryAssigneeID] {
			ticket.PrimaryAssigneeID = &req.DeveloperIDs[0]
		}
	} else {
		ticket.PrimaryAssigneeID = nil
	}

	// Advance status to assigned when the ticket is still in an unstarted state.
	if len(req.DeveloperIDs) > 0 &&
		(ticket.Status == constants.TicketStatusNew || ticket.Status == constants.TicketStatusReopened) {
		ticket.Status = constants.TicketStatusAssigned
		ticket.AssignedAt = &now
	}

	if err := s.repo.Update(ticket); err != nil {
		return nil, err
	}

	// Reload to get fresh data including preloaded associations.
	ticket, _ = s.repo.FindByID(ticketID)
	detail := s.toDetailResponse(ticket)

	// Fire Discord notification (must not block or fail the response).
	if s.notifyFn != nil && len(req.DeveloperIDs) > 0 {
		notifyAssignees := make([]NotifyAssignee, 0, len(ticket.Assignees))
		for _, a := range ticket.Assignees {
			discordID := ""
			if a.Developer.DiscordUserID != nil {
				discordID = *a.Developer.DiscordUserID
			}
			notifyAssignees = append(notifyAssignees, NotifyAssignee{
				Name:          a.Developer.Name,
				DiscordUserID: discordID,
			})
		}
		go s.notifyFn(ticket.ProjectID, ticket.TicketNumber, ticket.Title, notifyAssignees)
	}

	return detail, nil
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
		UserID:    &userID,
		Action:    action,
		Field:     &field,
		OldValue:  &oldVal,
		NewValue:  &newVal,
		CreatedAt: time.Now(),
	})
}

// --- Attachment operations ---

func (s *Service) GetAttachments(ticketID uint) ([]AttachmentResponse, error) {
	attachments, err := s.repo.FindAttachmentsByTicketID(ticketID)
	if err != nil {
		return nil, err
	}
	return ToAttachmentResponseList(attachments), nil
}

// UploadAttachment saves one file to an existing ticket.
func (s *Service) UploadAttachment(ticketID, uploaderID uint, fh *multipart.FileHeader) (*AttachmentResponse, error) {
	// Check the ticket exists.
	if _, err := s.repo.FindByID(ticketID); err != nil {
		return nil, apperrors.ErrNotFound
	}

	count, err := s.repo.CountAttachmentsByTicketID(ticketID)
	if err != nil {
		return nil, err
	}
	if int(count) >= s.maxAttach {
		return nil, fmt.Errorf("attachment limit reached: maximum %d files per ticket", s.maxAttach)
	}

	if err := s.storageSvc.ValidateFile(fh); err != nil {
		return nil, err
	}

	saved, err := s.storageSvc.Save(fh)
	if err != nil {
		return nil, err
	}

	att := &TicketAttachment{
		TicketID:     ticketID,
		UploadedBy:   &uploaderID,
		OriginalName: saved.OriginalName,
		FileName:     saved.StoredName,
		FilePath:     saved.FilePath,
		StorageDisk:  "local",
		FileExt:      saved.FileExt,
		MimeType:     saved.MimeType,
		FileSize:     saved.FileSize,
	}
	if err := s.repo.CreateAttachment(att); err != nil {
		s.storageSvc.Delete(saved.StoredName)
		return nil, err
	}

	fieldName := saved.OriginalName
	s.activityRepo.Create(&activity.TicketActivity{
		TicketID:  ticketID,
		UserID:    &uploaderID,
		Action:    constants.ActionAttachmentAdded,
		Field:     &fieldName,
		CreatedAt: time.Now(),
	})

	// Reload to get uploader info.
	att, _ = s.repo.FindAttachmentByID(att.ID)
	resp := ToAttachmentResponse(att)
	return &resp, nil
}

// DownloadAttachment returns the stored filename and an open reader for streaming.
// The caller is responsible for closing the reader.
func (s *Service) DownloadAttachment(attachmentID uint) (*TicketAttachment, error) {
	att, err := s.repo.FindAttachmentByID(attachmentID)
	if err != nil {
		return nil, apperrors.ErrNotFound
	}
	return att, nil
}

// DeleteAttachment soft-deletes the DB record and removes the file from disk.
func (s *Service) DeleteAttachment(ticketID, attachmentID, userID uint) error {
	att, err := s.repo.FindAttachmentByID(attachmentID)
	if err != nil {
		return apperrors.ErrNotFound
	}
	if att.TicketID != ticketID {
		return apperrors.ErrNotFound
	}

	storedName := att.FileName
	originalName := att.OriginalName

	if err := s.repo.SoftDeleteAttachment(attachmentID); err != nil {
		return err
	}

	// Best-effort: remove file from disk; failure is logged, not returned.
	_ = s.storageSvc.Delete(storedName)

	s.activityRepo.Create(&activity.TicketActivity{
		TicketID:  ticketID,
		UserID:    &userID,
		Action:    constants.ActionAttachmentDeleted,
		Field:     &originalName,
		CreatedAt: time.Now(),
	})
	return nil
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

	if ticket.Source == "public" && (ticket.GuestName != nil || ticket.GuestEmail != nil || ticket.GuestPhone != nil) {
		resp.GuestReporter = &GuestReporterInfo{
			Name:  ticket.GuestName,
			Email: ticket.GuestEmail,
			Phone: ticket.GuestPhone,
		}
	}

	return resp
}
