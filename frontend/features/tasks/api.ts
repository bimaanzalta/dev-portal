import api from "@/lib/api";
import type { Task, TaskSummary, MyTaskSummary } from "./types";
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

export async function createTask(data: CreateTaskInput): Promise<Task> {
  const res = await api.post("/tasks", data);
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
