package comments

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

func (s *Service) Create(ticketID, userID uint, req *CreateCommentRequest) (*CommentResponse, error) {
	visibility := req.Visibility
	if visibility == "" {
		visibility = VisibilityPublic
	}

	comment := &TicketComment{
		TicketID:   ticketID,
		UserID:     userID,
		Comment:    req.Comment,
		Visibility: visibility,
	}

	if err := s.repo.Create(comment); err != nil {
		return nil, err
	}

	// Log activity
	s.activityRepo.Create(&activity.TicketActivity{
		TicketID:  ticketID,
		UserID:    &userID,
		Action:    constants.ActionCommentAdded,
		CreatedAt: time.Now(),
	})

	resp := ToCommentResponse(comment)
	return &resp, nil
}

func (s *Service) GetByTicketID(ticketID uint, includeInternal bool) ([]CommentResponse, error) {
	commentList, err := s.repo.FindByTicketID(ticketID, includeInternal)
	if err != nil {
		return nil, err
	}
	return ToCommentResponseList(commentList), nil
}
