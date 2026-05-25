import api from "@/lib/api";
import type { Task, TaskSummary, MyTaskSummary, TaskAttachment } from "./types";
import type { CreateTaskInput, UpdateTaskInput } from "./schemas";

export interface TaskFilters {
  project_id?: number;
  status?: string;
  priority?: string;
}

export async function fetchTasks(filters: TaskFilters = {}): Promise<Task[]> {
  const params = new URLSearchParams();
  if (filters.project_id) params.set("project_id", String(filters.project_id));
  if (filters.status) params.set("status", filters.status);
  if (filters.priority) params.set("priority", filters.priority);
  const res = await api.get(`/tasks?${params.toString()}`);
  return res.data.data ?? [];
}

export async function fetchMyTasks(filters: { status?: string; priority?: string } = {}): Promise<Task[]> {
  const params = new URLSearchParams();
  if (filters.status) params.set("status", filters.status);
  if (filters.priority) params.set("priority", filters.priority);
  const res = await api.get(`/tasks/my?${params.toString()}`);
  return res.data.data ?? [];
}

export async function fetchTask(id: number): Promise<Task> {
  const res = await api.get(`/tasks/${id}`);
  return res.data.data;
}

export async function createTask(data: CreateTaskInput, files: File[] = []): Promise<Task> {
  const form = new FormData();
  form.append("title", data.title);
  form.append("priority", data.priority);
  if (data.description != null) form.append("description", data.description);
  if (data.status) form.append("status", data.status);
  if (data.project_id != null) form.append("project_id", String(data.project_id));
  if (data.owner_id != null) form.append("owner_id", String(data.owner_id));
  if (data.start_date) form.append("start_date", data.start_date);
  if (data.end_date) form.append("end_date", data.end_date);
  if (data.notes != null) form.append("notes", data.notes);
  if (data.discord_thread_url != null) form.append("discord_thread_url", data.discord_thread_url);
  if (data.source != null) form.append("source", data.source);
  for (const file of files) {
    form.append("attachments[]", file);
  }
  const res = await api.post("/tasks", form, {
    headers: { "Content-Type": "multipart/form-data" },
  });
  return res.data.data;
}

export async function updateTask(id: number, data: UpdateTaskInput): Promise<Task> {
  const res = await api.put(`/tasks/${id}`, data);
  return res.data.data;
}

export async function deleteTask(id: number): Promise<void> {
  await api.delete(`/tasks/${id}`);
}

export async function updateTaskStatus(id: number, status: string): Promise<Task> {
  const res = await api.patch(`/tasks/${id}/status`, { status });
  return res.data.data;
}

export async function updateTaskOwner(id: number, owner_id: number | null): Promise<Task> {
  const res = await api.patch(`/tasks/${id}/owner`, { owner_id });
  return res.data.data;
}

export async function updateTaskPriority(id: number, priority: string): Promise<Task> {
  const res = await api.patch(`/tasks/${id}/priority`, { priority });
  return res.data.data;
}

export async function fetchTaskSummary(): Promise<TaskSummary> {
  const res = await api.get("/reports/task-summary");
  return res.data.data;
}

export async function fetchMyTaskSummary(): Promise<MyTaskSummary> {
  const res = await api.get("/reports/my-task-summary");
  return res.data.data;
}

// --- Attachments ---

export async function fetchTaskAttachments(taskId: number): Promise<TaskAttachment[]> {
  const res = await api.get(`/tasks/${taskId}/attachments`);
  return res.data.data ?? [];
}

export async function uploadTaskAttachment(taskId: number, file: File): Promise<TaskAttachment> {
  const form = new FormData();
  form.append("file", file);
  const res = await api.post(`/tasks/${taskId}/attachments`, form, {
    headers: { "Content-Type": "multipart/form-data" },
  });
  return res.data.data;
}

export async function deleteTaskAttachment(taskId: number, attachmentId: number): Promise<void> {
  await api.delete(`/tasks/${taskId}/attachments/${attachmentId}`);
}

export function taskAttachmentDownloadUrl(taskId: number, attachmentId: number): string {
  const base = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080/api";
  return `${base}/tasks/${taskId}/attachments/${attachmentId}/download`;
}
