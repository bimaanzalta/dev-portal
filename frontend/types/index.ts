import type { ProjectStatus, TicketStatus, TicketPriority, TicketType, RoleSlug, UserStatus, TicketSource } from "@/lib/constants";

export interface User {
  id: number;
  name: string;
  email: string;
  avatar_url?: string;
  status: UserStatus;
  role_id?: number;
  role_name?: string;
  role_slug?: RoleSlug;
  github_username?: string;
  discord_user_id?: string;
  discord_username?: string;
  created_at: string;
}

export interface MeResponse {
  id: number;
  name: string;
  email: string;
  avatar_url?: string;
  status: UserStatus;
  role_id?: number;
  role_name?: string;
  role_slug?: RoleSlug;
  github_username?: string;
  discord_user_id?: string;
  discord_username?: string;
}

export interface Project {
  id: number;
  name: string;
  slug: string;
  description?: string;
  client_name?: string;
  status: ProjectStatus;
  priority: TicketPriority;
  start_date?: string;
  deadline?: string;
  created_by: number;
  creator_name: string;
  created_at: string;
  updated_at: string;
  public_ticket_enabled: boolean;
  public_ticket_title?: string;
  public_ticket_description?: string;
  public_ticket_success_message?: string;
}

export interface ProjectDetail extends Project {
  developers: ProjectDeveloper[];
}

export interface ProjectDeveloper {
  id: number;
  developer_id: number;
  name: string;
  email: string;
  avatar_url?: string;
  role_in_project: string;
  joined_at: string;
}

export interface GuestReporter {
  name?: string;
  email?: string;
  phone?: string;
}

export interface Ticket {
  id: number;
  ticket_number: string;
  project_id: number;
  project_name: string;
  project_slug: string;
  title: string;
  description?: string;
  type: TicketType;
  status: TicketStatus;
  priority: TicketPriority;
  source: TicketSource;
  created_by: number;
  creator_name: string;
  primary_assignee_id?: number;
  primary_assignee_name?: string;
  due_date?: string;
  estimated_hours?: number;
  assigned_at?: string;
  started_at?: string;
  resolved_at?: string;
  closed_at?: string;
  created_at: string;
  updated_at: string;
}

export interface TicketDetail extends Ticket {
  assignees: TicketAssignee[];
  guest_reporter?: GuestReporter;
}

export interface TicketAssignee {
  id: number;
  developer_id: number;
  name: string;
  email: string;
  avatar_url?: string;
  assigned_at: string;
}

export interface TicketComment {
  id: number;
  ticket_id: number;
  user_id: number;
  user_name: string;
  avatar_url?: string;
  comment: string;
  visibility: "public" | "internal";
  created_at: string;
}

export interface TicketWorklog {
  id: number;
  ticket_id: number;
  developer_id: number;
  developer_name: string;
  duration_minutes: number;
  work_date: string;
  description?: string;
  created_at: string;
}

export interface TicketActivity {
  id: number;
  ticket_id: number;
  user_id: number;
  user_name: string;
  action: string;
  field?: string;
  old_value?: string;
  new_value?: string;
  created_at: string;
}

export interface DashboardData {
  develop_projects: number;
  maintain_projects: number;
  active_tickets: number;
  new_tickets: number;
  unassigned_tickets: number;
  urgent_tickets: number;
  blocked_tickets: number;
  overdue_tickets: number;
  tickets_by_status: Record<string, number>;
  tickets_by_priority: Record<string, number>;
}

export interface TaskDashboardData {
  total_tasks: number;
  open_tasks: number;
  completed_this_week: number;
  overdue_tasks: number;
  tasks_by_status: Record<string, number>;
  tasks_by_priority: Record<string, number>;
  tasks_per_developer: Array<{ owner_id?: number; owner_name: string; count: number }>;
}

export interface DeveloperWorkload {
  developer_id: number;
  name: string;
  avatar_url?: string;
  active_tickets: number;
  in_progress_count: number;
  blocked_count: number;
  completed_this_week: number;
}

export interface DeveloperPerformance {
  developer_id: number;
  name: string;
  assigned_tickets: number;
  completed_tickets: number;
  active_tickets: number;
  blocked_tickets: number;
  overdue_tickets: number;
  total_work_minutes: number;
  reopened_count: number;
}

export interface Developer {
  id: number;
  name: string;
  email: string;
  avatar_url?: string;
  role_name?: string;
  role_slug?: string;
  discord_user_id?: string;
  discord_username?: string;
}

export interface ProjectSummary {
  id: number;
  name: string;
  slug: string;
}

export interface TicketAttachment {
  id: number;
  ticket_id: number;
  original_name: string;
  file_ext: string;
  mime_type: string;
  file_size: number;
  uploader_id: number;
  uploader_name: string;
  created_at: string;
}

export interface DiscordWebhook {
  id: number;
  project_id?: number;
  name: string;
  webhook_url: string;
  channel_name?: string;
  is_active: boolean;
  created_at: string;
}
