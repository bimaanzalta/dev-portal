import { z } from "zod";

export const TASK_PRIORITIES = ["p0", "p1", "p2", "p3"] as const;
export const TASK_STATUSES = [
  "todo",
  "in_progress",
  "blocked",
  "review",
  "completed",
  "cancelled",
] as const;

export const createTaskSchema = z.object({
  title: z.string().min(1, "Title is required").max(500),
  description: z.string().optional(),
  priority: z.enum(TASK_PRIORITIES),
  status: z.enum(TASK_STATUSES).optional(),
  project_id: z.number().optional(),
  owner_id: z.number().optional(),
  start_date: z.string().optional(),
  end_date: z.string().optional(),
  notes: z.string().optional(),
  discord_thread_url: z.string().url("Must be a valid URL").optional().or(z.literal("")),
  source: z.string().max(100).optional(),
});

export const updateTaskSchema = createTaskSchema.partial();

export const updateStatusSchema = z.object({
  status: z.enum(TASK_STATUSES),
});

export const updatePrioritySchema = z.object({
  priority: z.enum(TASK_PRIORITIES),
});

export type CreateTaskInput = z.infer<typeof createTaskSchema>;
export type UpdateTaskInput = z.infer<typeof updateTaskSchema>;
export type UpdateStatusInput = z.infer<typeof updateStatusSchema>;
