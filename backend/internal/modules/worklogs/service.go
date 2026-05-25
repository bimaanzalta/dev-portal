package worklogs

import (
	"time"

	"github.com/dev-portal/backend/internal/modules/activity"
	"github.com/dev-portal/backend/internal/pkg/constants"
)

type Service struct {
	repo         *Repository
	activityRepo *activity.Repository
}

func NewService(repo *Repository, activityRepo *activity.Repository) *Service {
	return &Service{repo: repo, activityRepo: activityRepo}
}

func (s *Service) Create(ticketID, developerID uint, req *CreateWorklogRequest) (*WorklogResponse, error) {
	workDate, err := time.Parse("2006-01-02", req.WorkDate)
	if err != nil {
		return nil, err
	}

	worklog := &TicketWorklog{
		TicketID:        ticketID,
		DeveloperID:     developerID,
		DurationMinutes: req.DurationMinutes,
		WorkDate:        workDate,
		Description:     req.Description,
	}

	if err := s.repo.Create(worklog); err != nil {
		return nil, err
	}

	// Log activity
	s.activityRepo.Create(&activity.TicketActivity{
		TicketID:  ticketID,
		UserID:    &developerID,
		Action:    constants.ActionWorklogAdded,
		CreatedAt: time.Now(),
	})

	resp := ToWorklogResponse(worklog)
	return &resp, nil
}

func (s *Service) GetByTicketID(ticketID uint) ([]WorklogResponse, error) {
	worklogList, err := s.repo.FindByTicketID(ticketID)
	if err != nil {
		return nil, err
	}
	return ToWorklogResponseList(worklogList), nil
}

func (s *Service) GetByDeveloperID(developerID uint) ([]WorklogResponse, error) {
	worklogList, err := s.repo.FindByDeveloperID(developerID)
	if err != nil {
		return nil, err
	}
	return ToWorklogResponseList(worklogList), nil
}
