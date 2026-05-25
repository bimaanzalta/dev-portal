export type TaskPriority = "p0" | "p1" | "p2" | "p3";
export type TaskStatus =
  | "todo"
  | "in_progress"
  | "blocked"
  | "review"
  | "completed"
  | "cancelled";

export interface Task {
  id: number;
  title: string;
  description?: string;
  priority: TaskPriority;
  status: TaskStatus;
  project_id?: number;
  project_name?: string;
  owner_id?: number;
  owner_name?: string;
  created_by: number;
  creator_name: string;
  start_date?: string;
  end_date?: string;
  completed_date?: string;
  notes?: string;
  discord_thread_url?: string;
  source?: string;
  is_overdue: boolean;
  created_at: string;
  updated_at: string;
}

export interface TaskSummary {
  total_tasks: number;
  open_tasks: number;
  completed_this_week: number;
  overdue_tasks: number;
  tasks_by_status: Record<string, number>;
  tasks_by_priority: Record<string, number>;
  tasks_per_developer: Array<{
    owner_id?: number;
    owner_name: string;
    count: number;
  }>;
}

export interface TaskAttachment {
  id: number;
  task_id: number;
  original_name: string;
  file_ext: string;
  mime_type: string;
  file_size: number;
  uploader_id: number;
  uploader_name: string;
  created_at: string;
}

export interface MyTaskSummary {
  open_tasks: number;
  overdue_tasks: number;
  completed_this_week: number;
  blocked_tasks: number;
}
