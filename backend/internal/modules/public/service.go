package public

import (
	"fmt"
	"mime/multipart"
	"time"

	"github.com/dev-portal/backend/internal/modules/activity"
	"github.com/dev-portal/backend/internal/modules/projects"
	"github.com/dev-portal/backend/internal/modules/tickets"
	"github.com/dev-portal/backend/internal/pkg/constants"
	apperrors "github.com/dev-portal/backend/internal/pkg/errors"
	"github.com/dev-portal/backend/internal/pkg/storage"
	"github.com/dev-portal/backend/internal/pkg/validator"
)

// PublicProjectRepo is the minimal project access the public service needs.
type PublicProjectRepo interface {
	FindBySlug(slug string) (*projects.Project, error)
}

// PublicTicketRepo is the minimal ticket access the public service needs.
type PublicTicketRepo interface {
	Create(ticket *tickets.Ticket) error
	GenerateTicketNumber(projectID uint) (string, error)
	CreateAttachment(a *tickets.TicketAttachment) error
}

// PublicActivityRepo logs ticket events.
type PublicActivityRepo interface {
	Create(a *activity.TicketActivity) error
}

// StorageSvc saves uploaded files.
type StorageSvc interface {
	ValidateFile(fh *multipart.FileHeader) error
	Save(fh *multipart.FileHeader) (*storage.SavedFile, error)
	Delete(storedName string) error
}

// DiscordNotifier sends Discord notifications.
type DiscordNotifier interface {
	SendPublicTicketCreatedNotification(projectID uint, ticketNumber, title, projectName, guestName, guestEmail string, attachmentCount int)
}

type Service struct {
	projectRepo  PublicProjectRepo
	ticketRepo   PublicTicketRepo
	activityRepo PublicActivityRepo
	storageSvc   StorageSvc
	discordSvc   DiscordNotifier
	maxAttach    int
}

func NewService(
	projectRepo PublicProjectRepo,
	ticketRepo PublicTicketRepo,
	activityRepo PublicActivityRepo,
	storageSvc StorageSvc,
	discordSvc DiscordNotifier,
	maxAttach int,
) *Service {
	return &Service{
		projectRepo:  projectRepo,
		ticketRepo:   ticketRepo,
		activityRepo: activityRepo,
		storageSvc:   storageSvc,
		discordSvc:   discordSvc,
		maxAttach:    maxAttach,
	}
}

// GetPublicProject returns minimal project info for guests.
// Returns ErrNotFound if the project does not exist or public tickets are disabled.
func (s *Service) GetPublicProject(slug string) (*PublicProjectResponse, error) {
	project, err := s.projectRepo.FindBySlug(slug)
	if err != nil || !project.PublicTicketEnabled {
		return nil, apperrors.ErrNotFound
	}
	return &PublicProjectResponse{
		Name:           project.Name,
		Slug:           project.Slug,
		Title:          project.PublicTicketTitle,
		Description:    project.PublicTicketDescription,
		SuccessMessage: project.PublicTicketSuccessMessage,
	}, nil
}

// SubmitTicket creates a ticket on behalf of a guest.
func (s *Service) SubmitTicket(
	slug string,
	req *PublicTicketRequest,
	files []*multipart.FileHeader,
	ip, userAgent string,
) (*PublicTicketResponse, error) {
	project, err := s.projectRepo.FindBySlug(slug)
	if err != nil || !project.PublicTicketEnabled {
		return nil, apperrors.ErrNotFound
	}

	if !validator.IsValidTicketType(req.Type) {
		return nil, fmt.Errorf("invalid ticket type: %s", req.Type)
	}

	if len(files) > s.maxAttach {
		return nil, fmt.Errorf("too many files: maximum %d attachments allowed", s.maxAttach)
	}
	for _, fh := range files {
		if err := s.storageSvc.ValidateFile(fh); err != nil {
			return nil, err
		}
	}

	ticketNumber, err := s.ticketRepo.GenerateTicketNumber(project.ID)
	if err != nil {
		return nil, err
	}

	desc := req.Description
	phone := req.ReporterPhone

	ticket := &tickets.Ticket{
		TicketNumber:              ticketNumber,
		ProjectID:                 project.ID,
		Title:                     req.Title,
		Description:               &desc,
		Type:                      req.Type,
		Status:                    constants.TicketStatusNew,
		Priority:                  constants.PriorityMedium,
		Source:                    constants.TicketSourcePublic,
		CreatedBy:                 nil,
		GuestName:                 &req.ReporterName,
		GuestEmail:                &req.ReporterEmail,
		GuestPhone:                &phone,
		PublicSubmissionIP:        &ip,
		PublicSubmissionUserAgent: &userAgent,
	}

	if err := s.ticketRepo.Create(ticket); err != nil {
		return nil, err
	}

	s.activityRepo.Create(&activity.TicketActivity{
		TicketID:  ticket.ID,
		UserID:    nil,
		Action:    constants.ActionCreated,
		CreatedAt: time.Now(),
	})

	attachmentCount := s.saveAttachments(ticket.ID, files)

	// Discord notification — failure must never rollback the ticket
	go func() {
		s.discordSvc.SendPublicTicketCreatedNotification(
			project.ID,
			ticketNumber,
			req.Title,
			project.Name,
			req.ReporterName,
			req.ReporterEmail,
			attachmentCount,
		)
	}()

	return &PublicTicketResponse{
		TicketNumber:   ticketNumber,
		SuccessMessage: project.PublicTicketSuccessMessage,
	}, nil
}

func (s *Service) saveAttachments(ticketID uint, files []*multipart.FileHeader) int {
	count := 0
	for _, fh := range files {
		saved, err := s.storageSvc.Save(fh)
		if err != nil {
			continue
		}
		att := &tickets.TicketAttachment{
			TicketID:     ticketID,
			UploadedBy:   nil,
			OriginalName: saved.OriginalName,
			FileName:     saved.StoredName,
			FilePath:     saved.FilePath,
			StorageDisk:  "local",
			FileExt:      saved.FileExt,
			MimeType:     saved.MimeType,
			FileSize:     saved.FileSize,
		}
		if err := s.ticketRepo.CreateAttachment(att); err != nil {
			s.storageSvc.Delete(saved.StoredName)
			continue
		}
		count++
		fieldName := saved.OriginalName
		s.activityRepo.Create(&activity.TicketActivity{
			TicketID:  ticketID,
			UserID:    nil,
			Action:    constants.ActionAttachmentAdded,
			Field:     &fieldName,
			CreatedAt: time.Now(),
		})
	}
	return count
}
