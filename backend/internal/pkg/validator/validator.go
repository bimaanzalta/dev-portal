package validator

import (
	"slices"
)

// Project statuses
var ProjectStatuses = []string{"develop", "maintain", "on_hold", "completed", "archived"}

// Ticket types
var TicketTypes = []string{"bug", "error", "feature_request", "maintenance", "improvement", "support", "task", "deployment", "documentation"}

// Ticket statuses
var TicketStatuses = []string{"new", "assigned", "in_progress", "need_review", "need_feedback", "resolved", "closed", "blocked", "reopened"}

// Ticket priorities
var TicketPriorities = []string{"low", "medium", "high", "urgent"}

// User statuses
var UserStatuses = []string{"pending_approval", "active", "rejected", "suspended"}

// Comment visibility
var CommentVisibilities = []string{"public", "internal"}

// Role slugs
var RoleSlugs = []string{"super_admin", "lead_developer", "project_manager", "reporter", "client", "developer"}

func IsValidProjectStatus(status string) bool {
	return slices.Contains(ProjectStatuses, status)
}

func IsValidTicketType(t string) bool {
	return slices.Contains(TicketTypes, t)
}

func IsValidTicketStatus(status string) bool {
	return slices.Contains(TicketStatuses, status)
}

func IsValidTicketPriority(priority string) bool {
	return slices.Contains(TicketPriorities, priority)
}

func IsValidUserStatus(status string) bool {
	return slices.Contains(UserStatuses, status)
}

func IsValidCommentVisibility(visibility string) bool {
	return slices.Contains(CommentVisibilities, visibility)
}

func IsValidRoleSlug(slug string) bool {
	return slices.Contains(RoleSlugs, slug)
}

// Task priorities and statuses
var TaskPriorities = []string{"p0", "p1", "p2", "p3"}
var TaskStatuses = []string{"todo", "in_progress", "blocked", "review", "completed", "cancelled"}

func IsValidTaskPriority(priority string) bool {
	return slices.Contains(TaskPriorities, priority)
}

func IsValidTaskStatus(status string) bool {
	return slices.Contains(TaskStatuses, status)
}

// Valid ticket status transitions
var ValidTransitions = map[string][]string{
	"new":           {"assigned", "closed"},
	"assigned":      {"in_progress", "blocked", "closed"},
	"in_progress":   {"need_review", "blocked", "need_feedback"},
	"need_review":   {"resolved", "in_progress", "need_feedback"},
	"need_feedback": {"in_progress", "closed"},
	"resolved":      {"closed", "reopened"},
	"closed":        {"reopened"},
	"blocked":       {"in_progress", "assigned", "closed"},
	"reopened":      {"assigned", "in_progress"},
}

func IsValidTransition(from, to string) bool {
	allowed, exists := ValidTransitions[from]
	if !exists {
		return false
	}
	return slices.Contains(allowed, to)
}
