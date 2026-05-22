export const PROJECT_STATUSES = ["develop", "maintain", "on_hold", "completed", "archived"] as const;
export type ProjectStatus = (typeof PROJECT_STATUSES)[number];

export const TICKET_TYPES = ["bug", "error", "feature_request", "maintenance", "improvement", "support", "task", "deployment", "documentation"] as const;
export type TicketType = (typeof TICKET_TYPES)[number];

export const TICKET_STATUSES = ["new", "assigned", "in_progress", "need_review", "need_feedback", "resolved", "closed", "blocked", "reopened"] as const;
export type TicketStatus = (typeof TICKET_STATUSES)[number];

export const TICKET_PRIORITIES = ["low", "medium", "high", "urgent"] as const;
export type TicketPriority = (typeof TICKET_PRIORITIES)[number];

export const USER_STATUSES = ["pending_approval", "active", "rejected", "suspended"] as const;
export type UserStatus = (typeof USER_STATUSES)[number];

export const ROLE_SLUGS = ["super_admin", "lead_developer", "project_manager", "reporter", "client", "developer"] as const;
export type RoleSlug = (typeof ROLE_SLUGS)[number];

export const PROJECT_STATUS_LABELS: Record<ProjectStatus, string> = {
  develop: "In Development",
  maintain: "Maintenance",
  on_hold: "On Hold",
  completed: "Completed",
  archived: "Archived",
};

export const TICKET_TYPE_LABELS: Record<TicketType, string> = {
  bug: "Bug",
  error: "Error",
  feature_request: "Feature Request",
  maintenance: "Maintenance",
  improvement: "Improvement",
  support: "Support",
  task: "Task",
  deployment: "Deployment",
  documentation: "Documentation",
};

export const TICKET_STATUS_LABELS: Record<TicketStatus, string> = {
  new: "New",
  assigned: "Assigned",
  in_progress: "In Progress",
  need_review: "Need Review",
  need_feedback: "Need Feedback",
  resolved: "Resolved",
  closed: "Closed",
  blocked: "Blocked",
  reopened: "Reopened",
};

export const TICKET_PRIORITY_LABELS: Record<TicketPriority, string> = {
  low: "Low",
  medium: "Medium",
  high: "High",
  urgent: "Urgent",
};

export const TICKET_SOURCES = ["internal", "public"] as const;
export type TicketSource = (typeof TICKET_SOURCES)[number];

export const TICKET_SOURCE_LABELS: Record<TicketSource, string> = {
  internal: "Internal",
  public: "Public",
};

export const ROLE_LABELS: Record<RoleSlug, string> = {
  super_admin: "Super Admin",
  lead_developer: "Lead Developer",
  project_manager: "Project Manager",
  reporter: "Reporter",
  client: "Client",
  developer: "Developer",
};
