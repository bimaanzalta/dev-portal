package constants

// User statuses
const (
	UserStatusPendingApproval = "pending_approval"
	UserStatusActive          = "active"
	UserStatusRejected        = "rejected"
	UserStatusSuspended       = "suspended"
)

// Role slugs
const (
	RoleSuperAdmin     = "super_admin"
	RoleLeadDeveloper  = "lead_developer"
	RoleProjectManager = "project_manager"
	RoleReporter       = "reporter"
	RoleClient         = "client"
	RoleDeveloper      = "developer"
)

// Project statuses
const (
	ProjectStatusDevelop   = "develop"
	ProjectStatusMaintain  = "maintain"
	ProjectStatusOnHold    = "on_hold"
	ProjectStatusCompleted = "completed"
	ProjectStatusArchived  = "archived"
)

// Ticket statuses
const (
	TicketStatusNew          = "new"
	TicketStatusAssigned     = "assigned"
	TicketStatusInProgress   = "in_progress"
	TicketStatusNeedReview   = "need_review"
	TicketStatusNeedFeedback = "need_feedback"
	TicketStatusResolved     = "resolved"
	TicketStatusClosed       = "closed"
	TicketStatusBlocked      = "blocked"
	TicketStatusReopened     = "reopened"
)

// Ticket priorities
const (
	PriorityLow    = "low"
	PriorityMedium = "medium"
	PriorityHigh   = "high"
	PriorityUrgent = "urgent"
)

// Ticket types
const (
	TicketTypeBug            = "bug"
	TicketTypeError          = "error"
	TicketTypeFeatureRequest = "feature_request"
	TicketTypeMaintenance    = "maintenance"
	TicketTypeImprovement    = "improvement"
	TicketTypeSupport        = "support"
	TicketTypeTask           = "task"
	TicketTypeDeployment     = "deployment"
	TicketTypeDocumentation  = "documentation"
)

// Comment visibility
const (
	VisibilityPublic   = "public"
	VisibilityInternal = "internal"
)

// Activity actions
const (
	ActionCreated         = "created"
	ActionAssigned        = "assigned"
	ActionAssigneeAdded   = "assignee_added"
	ActionAssigneeRemoved = "assignee_removed"
	ActionStatusChanged   = "status_changed"
	ActionPriorityChanged = "priority_changed"
	ActionDueDateChanged  = "due_date_changed"
	ActionCommentAdded    = "comment_added"
	ActionWorklogAdded    = "worklog_added"
	ActionAttachmentAdded   = "attachment_added"
	ActionAttachmentDeleted = "attachment_deleted"
	ActionResolved          = "resolved"
	ActionClosed          = "closed"
	ActionReopened        = "reopened"
)

// Task priorities
const (
	TaskPriorityP0 = "p0"
	TaskPriorityP1 = "p1"
	TaskPriorityP2 = "p2"
	TaskPriorityP3 = "p3"
)

// Task statuses
const (
	TaskStatusTodo       = "todo"
	TaskStatusInProgress = "in_progress"
	TaskStatusBlocked    = "blocked"
	TaskStatusReview     = "review"
	TaskStatusCompleted  = "completed"
	TaskStatusCancelled  = "cancelled"
)

// Ticket sources
const (
	TicketSourceInternal = "internal"
	TicketSourcePublic   = "public"
)

// Discord event types
const (
	DiscordEventTicketCreated       = "ticket_created"
	DiscordEventTicketAssigned      = "ticket_assigned"
	DiscordEventPublicTicketCreated = "public_ticket_created"
)

// Discord notification statuses
const (
	DiscordNotificationPending = "pending"
	DiscordNotificationSent    = "sent"
	DiscordNotificationFailed  = "failed"
)
