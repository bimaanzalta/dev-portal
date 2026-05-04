package reports

import (
	"time"

	"github.com/dev-portal/backend/internal/modules/projects"
	"github.com/dev-portal/backend/internal/modules/tasks"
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

type UserDashboardResponse struct {
	MyTickets       int64 `json:"my_tickets"`
	ActiveTickets   int64 `json:"active_tickets"`
	NeedFeedback    int64 `json:"need_feedback"`
	ResolvedTickets int64 `json:"resolved_tickets"`
}

// GetUserDashboard returns ticket counts for a client or reporter user.
func (s *Service) GetUserDashboard(userID uint) (*UserDashboardResponse, error) {
	var myTotal int64
	s.db.Model(&tickets.Ticket{}).Where("created_by = ?", userID).Count(&myTotal)

	activeStatuses := []string{
		constants.TicketStatusAssigned,
		constants.TicketStatusInProgress,
		constants.TicketStatusNeedReview,
		constants.TicketStatusBlocked,
	}
	var active int64
	s.db.Model(&tickets.Ticket{}).Where("created_by = ? AND status IN ?", userID, activeStatuses).Count(&active)

	var needFeedback int64
	s.db.Model(&tickets.Ticket{}).Where("created_by = ? AND status = ?", userID, constants.TicketStatusNeedFeedback).Count(&needFeedback)

	var resolved int64
	s.db.Model(&tickets.Ticket{}).Where("created_by = ? AND status IN ?", userID, []string{constants.TicketStatusResolved, constants.TicketStatusClosed}).Count(&resolved)

	return &UserDashboardResponse{
		MyTickets:       myTotal,
		ActiveTickets:   active,
		NeedFeedback:    needFeedback,
		ResolvedTickets: resolved,
	}, nil
}

// --- Task summary reports ---

type TaskSummaryResponse struct {
	TotalTasks          int64            `json:"total_tasks"`
	OpenTasks           int64            `json:"open_tasks"`
	CompletedThisWeek   int64            `json:"completed_this_week"`
	OverdueTasks        int64            `json:"overdue_tasks"`
	TasksByStatus       map[string]int64 `json:"tasks_by_status"`
	TasksByPriority     map[string]int64 `json:"tasks_by_priority"`
	TasksPerDeveloper   []OwnerTaskCount `json:"tasks_per_developer"`
}

type OwnerTaskCount struct {
	OwnerID   *uint  `json:"owner_id"`
	OwnerName string `json:"owner_name"`
	Count     int64  `json:"count"`
}

type MyTaskSummaryResponse struct {
	OpenTasks         int64 `json:"open_tasks"`
	OverdueTasks      int64 `json:"overdue_tasks"`
	CompletedThisWeek int64 `json:"completed_this_week"`
	BlockedTasks      int64 `json:"blocked_tasks"`
}

// GetTaskSummary returns aggregate task statistics for the manager dashboard.
func (s *Service) GetTaskSummary() (*TaskSummaryResponse, error) {
	var total int64
	s.db.Model(&tasks.DeveloperTask{}).Count(&total)

	var open int64
	s.db.Model(&tasks.DeveloperTask{}).
		Where("status NOT IN ?", []string{constants.TaskStatusCompleted, constants.TaskStatusCancelled}).
		Count(&open)

	now := time.Now()
	weekStart := now.AddDate(0, 0, -int(now.Weekday()))
	var completedWeek int64
	s.db.Model(&tasks.DeveloperTask{}).
		Where("status = ? AND completed_date >= ?", constants.TaskStatusCompleted, weekStart).
		Count(&completedWeek)

	var overdue int64
	s.db.Model(&tasks.DeveloperTask{}).
		Where("end_date < ? AND status NOT IN ?", now, []string{constants.TaskStatusCompleted, constants.TaskStatusCancelled}).
		Count(&overdue)

	byStatus := make(map[string]int64)
	for _, st := range []string{"todo", "in_progress", "blocked", "review", "completed", "cancelled"} {
		var c int64
		s.db.Model(&tasks.DeveloperTask{}).Where("status = ?", st).Count(&c)
		byStatus[st] = c
	}

	byPriority := make(map[string]int64)
	for _, p := range []string{"p0", "p1", "p2", "p3"} {
		var c int64
		s.db.Model(&tasks.DeveloperTask{}).Where("priority = ?", p).Count(&c)
		byPriority[p] = c
	}

	// tasks per developer (grouped by owner_id, joined with users)
	type ownerRow struct {
		OwnerID   *uint  `gorm:"column:owner_id"`
		OwnerName string `gorm:"column:owner_name"`
		Cnt       int64  `gorm:"column:cnt"`
	}
	var ownerRows []ownerRow
	s.db.Table("developer_tasks").
		Select("developer_tasks.owner_id, COALESCE(users.name, 'Unassigned') as owner_name, COUNT(*) as cnt").
		Joins("LEFT JOIN users ON users.id = developer_tasks.owner_id").
		Where("developer_tasks.deleted_at IS NULL").
		Group("developer_tasks.owner_id, users.name").
		Scan(&ownerRows)

	perDeveloper := make([]OwnerTaskCount, len(ownerRows))
	for i, r := range ownerRows {
		perDeveloper[i] = OwnerTaskCount{OwnerID: r.OwnerID, OwnerName: r.OwnerName, Count: r.Cnt}
	}

	return &TaskSummaryResponse{
		TotalTasks:        total,
		OpenTasks:         open,
		CompletedThisWeek: completedWeek,
		OverdueTasks:      overdue,
		TasksByStatus:     byStatus,
		TasksByPriority:   byPriority,
		TasksPerDeveloper: perDeveloper,
	}, nil
}

// GetMyTaskSummary returns task statistics for the current developer.
func (s *Service) GetMyTaskSummary(userID uint) (*MyTaskSummaryResponse, error) {
	var open int64
	s.db.Model(&tasks.DeveloperTask{}).
		Where("owner_id = ? AND status NOT IN ?", userID, []string{constants.TaskStatusCompleted, constants.TaskStatusCancelled}).
		Count(&open)

	now := time.Now()
	var overdue int64
	s.db.Model(&tasks.DeveloperTask{}).
		Where("owner_id = ? AND end_date < ? AND status NOT IN ?",
			userID, now, []string{constants.TaskStatusCompleted, constants.TaskStatusCancelled}).
		Count(&overdue)

	weekStart := now.AddDate(0, 0, -int(now.Weekday()))
	var completedWeek int64
	s.db.Model(&tasks.DeveloperTask{}).
		Where("owner_id = ? AND status = ? AND completed_date >= ?", userID, constants.TaskStatusCompleted, weekStart).
		Count(&completedWeek)

	var blocked int64
	s.db.Model(&tasks.DeveloperTask{}).
		Where("owner_id = ? AND status = ?", userID, constants.TaskStatusBlocked).
		Count(&blocked)

	return &MyTaskSummaryResponse{
		OpenTasks:         open,
		OverdueTasks:      overdue,
		CompletedThisWeek: completedWeek,
		BlockedTasks:      blocked,
	}, nil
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
