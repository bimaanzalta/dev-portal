import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import {
  fetchTasks,
  fetchMyTasks,
  fetchTask,
  createTask,
  updateTask,
  deleteTask,
  updateTaskStatus,
  updateTaskOwner,
  updateTaskPriority,
  fetchTaskSummary,
  fetchMyTaskSummary,
  fetchTaskAttachments,
  uploadTaskAttachment,
  deleteTaskAttachment,
  type TaskFilters,
} from "./api";
import type { CreateTaskInput, UpdateTaskInput } from "./schemas";

export const taskKeys = {
  all: ["tasks"] as const,
  list: (filters: TaskFilters) => ["tasks", "list", filters] as const,
  my: (filters?: { status?: string; priority?: string }) => ["tasks", "my", filters] as const,
  detail: (id: number) => ["tasks", id] as const,
  attachments: (id: number) => ["tasks", id, "attachments"] as const,
  summary: () => ["tasks", "summary"] as const,
  mySummary: () => ["tasks", "my-summary"] as const,
};

export function useTasks(filters: TaskFilters = {}) {
  return useQuery({
    queryKey: taskKeys.list(filters),
    queryFn: () => fetchTasks(filters),
  });
}

export function useMyTasks(filters: { status?: string; priority?: string } = {}) {
  return useQuery({
    queryKey: taskKeys.my(filters),
    queryFn: () => fetchMyTasks(filters),
  });
}

export function useTask(id: number) {
  return useQuery({
    queryKey: taskKeys.detail(id),
    queryFn: () => fetchTask(id),
    enabled: !!id,
  });
}

export function useTaskSummary() {
  return useQuery({
    queryKey: taskKeys.summary(),
    queryFn: fetchTaskSummary,
  });
}

export function useMyTaskSummary() {
  return useQuery({
    queryKey: taskKeys.mySummary(),
    queryFn: fetchMyTaskSummary,
  });
}

export function useCreateTask() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ data, files }: { data: CreateTaskInput; files?: File[] }) =>
      createTask(data, files),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: taskKeys.all });
    },
  });
}

export function useUpdateTask(id: number) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (data: UpdateTaskInput) => updateTask(id, data),
    onSuccess: (updated) => {
      qc.setQueryData(taskKeys.detail(id), updated);
      qc.invalidateQueries({ queryKey: taskKeys.all });
    },
  });
}

export function useDeleteTask() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (id: number) => deleteTask(id),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: taskKeys.all });
    },
  });
}

export function useUpdateTaskStatus(id: number) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (status: string) => updateTaskStatus(id, status),
    onSuccess: (updated) => {
      qc.setQueryData(taskKeys.detail(id), updated);
      qc.invalidateQueries({ queryKey: taskKeys.all });
    },
  });
}

export function useUpdateTaskOwner(id: number) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (owner_id: number | null) => updateTaskOwner(id, owner_id),
    onSuccess: (updated) => {
      qc.setQueryData(taskKeys.detail(id), updated);
      qc.invalidateQueries({ queryKey: taskKeys.all });
    },
  });
}

export function useUpdateTaskPriority(id: number) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (priority: string) => updateTaskPriority(id, priority),
    onSuccess: (updated) => {
      qc.setQueryData(taskKeys.detail(id), updated);
      qc.invalidateQueries({ queryKey: taskKeys.all });
    },
  });
}

export function useTaskAttachments(taskId: number) {
  return useQuery({
    queryKey: taskKeys.attachments(taskId),
    queryFn: () => fetchTaskAttachments(taskId),
    enabled: !!taskId,
  });
}

export function useUploadTaskAttachment(taskId: number) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (file: File) => uploadTaskAttachment(taskId, file),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: taskKeys.attachments(taskId) });
    },
  });
}

export function useDeleteTaskAttachment(taskId: number) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (attachmentId: number) => deleteTaskAttachment(taskId, attachmentId),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: taskKeys.attachments(taskId) });
    },
  });
}
