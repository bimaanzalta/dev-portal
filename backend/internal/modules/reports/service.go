package reports

import (
	"time"

	"github.com/dev-portal/backend/internal/modules/projects"
	"github.com/dev-portal/backend/internal/modules/tickets"
	"github.com/dev-portal/backend/internal/modules/users"
	"github.com/dev-portal/backend/internal/modules/worklogs"
	"github.com/dev-portal/backend/internal/pkg/constants"
	"gorm.io/gorm"
)

type Service struct {
	db          *gorm.DB
	projectRepo *projects.Repository
	ticketRepo  *tickets.Repository
	userRepo    *users.Repository
	worklogRepo *worklogs.Repository
}

func NewService(db *gorm.DB, projectRepo *projects.Repository, ticketRepo *tickets.Repository, userRepo *users.Repository, worklogRepo *worklogs.Repository) *Service {
	return &Service{db: db, projectRepo: projectRepo, ticketRepo: ticketRepo, userRepo: userRepo, worklogRepo: worklogRepo}
}

type DashboardResponse struct {
	DevelopProjects   int64              `json:"develop_projects"`
	MaintainProjects  int64              `json:"maintain_projects"`
	ActiveTickets     int64              `json:"active_tickets"`
	NewTickets        int64              `json:"new_tickets"`
	UnassignedTickets int64              `json:"unassigned_tickets"`
	UrgentTickets     int64              `json:"urgent_tickets"`
	BlockedTickets    int64              `json:"blocked_tickets"`
	OverdueTickets    int64              `json:"overdue_tickets"`
	TicketsByStatus   map[string]int64   `json:"tickets_by_status"`
	TicketsByPriority map[string]int64   `json:"tickets_by_priority"`
}

type DeveloperWorkloadResponse struct {
	DeveloperID      uint   `json:"developer_id"`
	Name             string `json:"name"`
	AvatarURL        *string `json:"avatar_url"`
	ActiveTickets    int64  `json:"active_tickets"`
	InProgressCount  int64  `json:"in_progress_count"`
	BlockedCount     int64  `json:"blocked_count"`
	CompletedThisWeek int64 `json:"completed_this_week"`
}

type DeveloperPerformanceResponse struct {
	DeveloperID       uint    `json:"developer_id"`
	Name              string  `json:"name"`
	AssignedTickets   int64   `json:"assigned_tickets"`
	CompletedTickets  int64   `json:"completed_tickets"`
	ActiveTickets     int64   `json:"active_tickets"`
	BlockedTickets    int64   `json:"blocked_tickets"`
	OverdueTickets    int64   `json:"overdue_tickets"`
	TotalWorkMinutes  int     `json:"total_work_minutes"`
	ReopenedCount     int64   `json:"reopened_count"`
}

func (s *Service) GetDashboard() (*DashboardResponse, error) {
	developCount, _ := s.projectRepo.CountByStatus(constants.ProjectStatusDevelop)
	maintainCount, _ := s.projectRepo.CountByStatus(constants.ProjectStatusMaintain)

	activeStatuses := []string{constants.TicketStatusAssigned, constants.TicketStatusInProgress, constants.TicketStatusNeedReview, constants.TicketStatusNeedFeedback, constants.TicketStatusBlocked}
	var activeCount int64
	s.db.Model(&tickets.Ticket{}).Where("status IN ?", activeStatuses).Count(&activeCount)

	newCount, _ := s.ticketRepo.CountByStatus(constants.TicketStatusNew)
	unassignedCount, _ := s.ticketRepo.CountUnassigned()
	urgentCount, _ := s.ticketRepo.CountByPriority(constants.PriorityUrgent)
	blockedCount, _ := s.ticketRepo.CountByStatus(constants.TicketStatusBlocked)
	overdueCount, _ := s.ticketRepo.CountOverdue()

	// Tickets by status
	ticketsByStatus := make(map[string]int64)
	for _, status := range []string{"new", "assigned", "in_progress", "need_review", "need_feedback", "resolved", "closed", "blocked", "reopened"} {
		count, _ := s.ticketRepo.CountByStatus(status)
		ticketsByStatus[status] = count
	}

	// Tickets by priority
	ticketsByPriority := make(map[string]int64)
	for _, priority := range []string{"low", "medium", "high", "urgent"} {
		count, _ := s.ticketRepo.CountByPriority(priority)
		ticketsByPriority[priority] = count
	}

	return &DashboardResponse{
		DevelopProjects:   developCount,
		MaintainProjects:  maintainCount,
		ActiveTickets:     activeCount,
		NewTickets:        newCount,
		UnassignedTickets: unassignedCount,
		UrgentTickets:     urgentCount,
		BlockedTickets:    blockedCount,
		OverdueTickets:    overdueCount,
		TicketsByStatus:   ticketsByStatus,
		TicketsByPriority: ticketsByPriority,
	}, nil
}

func (s *Service) GetDeveloperWorkload() ([]DeveloperWorkloadResponse, error) {
	devUsers, err := s.userRepo.FindDevelopers()
	if err != nil {
		return nil, err
	}

	now := time.Now()
	weekStart := now.AddDate(0, 0, -int(now.Weekday()))

	var results []DeveloperWorkloadResponse
	for _, dev := range devUsers {
		activeCount, _ := s.ticketRepo.CountActiveByDeveloper(dev.ID)

		var inProgressCount int64
		s.db.Model(&tickets.Ticket{}).
			Where("id IN (SELECT ticket_id FROM ticket_assignees WHERE developer_id = ?) AND status = ?", dev.ID, constants.TicketStatusInProgress).
			Count(&inProgressCount)

		var blockedCount int64
		s.db.Model(&tickets.Ticket{}).
			Where("id IN (SELECT ticket_id FROM ticket_assignees WHERE developer_id = ?) AND status = ?", dev.ID, constants.TicketStatusBlocked).
			Count(&blockedCount)

		var completedThisWeek int64
		s.db.Model(&tickets.Ticket{}).
			Where("id IN (SELECT ticket_id FROM ticket_assignees WHERE developer_id = ?) AND status IN ? AND resolved_at >= ?",
				dev.ID, []string{constants.TicketStatusResolved, constants.TicketStatusClosed}, weekStart).
			Count(&completedThisWeek)

		results = append(results, DeveloperWorkloadResponse{
			DeveloperID:       dev.ID,
			Name:              dev.Name,
			AvatarURL:         dev.AvatarURL,
			ActiveTickets:     activeCount,
			InProgressCount:   inProgressCount,
			BlockedCount:      blockedCount,
			CompletedThisWeek: completedThisWeek,
		})
	}

	return results, nil
}

func (s *Service) GetDeveloperPerformance() ([]DeveloperPerformanceResponse, error) {
	devUsers, err := s.userRepo.FindDevelopers()
	if err != nil {
		return nil, err
	}

	thirtyDaysAgo := time.Now().AddDate(0, 0, -30)

	var results []DeveloperPerformanceResponse
	for _, dev := range devUsers {
		var assignedCount int64
		s.db.Model(&tickets.TicketAssignee{}).Where("developer_id = ?", dev.ID).Count(&assignedCount)

		var completedCount int64
		s.db.Model(&tickets.Ticket{}).
			Where("id IN (SELECT ticket_id FROM ticket_assignees WHERE developer_id = ?) AND status IN ?",
				dev.ID, []string{constants.TicketStatusResolved, constants.TicketStatusClosed}).
			Count(&completedCount)

		activeCount, _ := s.ticketRepo.CountActiveByDeveloper(dev.ID)

		var blockedCount int64
		s.db.Model(&tickets.Ticket{}).
			Where("id IN (SELECT ticket_id FROM ticket_assignees WHERE developer_id = ?) AND status = ?", dev.ID, constants.TicketStatusBlocked).
			Count(&blockedCount)

		var overdueCount int64
		s.db.Model(&tickets.Ticket{}).
			Where("id IN (SELECT ticket_id FROM ticket_assignees WHERE developer_id = ?) AND due_date < ? AND status NOT IN ?",
				dev.ID, time.Now(), []string{constants.TicketStatusClosed, constants.TicketStatusResolved}).
			Count(&overdueCount)

		totalMinutes, _ := s.worklogRepo.SumDurationByDeveloper(dev.ID, thirtyDaysAgo, time.Now())

		var reopenedCount int64
		s.db.Model(&tickets.Ticket{}).
			Where("id IN (SELECT ticket_id FROM ticket_assignees WHERE developer_id = ?) AND status = ?", dev.ID, constants.TicketStatusReopened).
			Count(&reopenedCount)

		results = append(results, DeveloperPerformanceResponse{
			DeveloperID:      dev.ID,
			Name:             dev.Name,
			AssignedTickets:  assignedCount,
			CompletedTickets: completedCount,
			ActiveTickets:    activeCount,
			BlockedTickets:   blockedCount,
			OverdueTickets:   overdueCount,
			TotalWorkMinutes: totalMinutes,
			ReopenedCount:    reopenedCount,
		})
	}

	return results, nil
}
