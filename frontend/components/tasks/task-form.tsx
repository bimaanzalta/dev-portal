"use client";

// TODO: Replace this placeholder UI with final design from DESIGN.md.
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { useQuery } from "@tanstack/react-query";
import api from "@/lib/api";
import { createTaskSchema, TASK_PRIORITIES, TASK_STATUSES, type CreateTaskInput } from "@/features/tasks/schemas";
import type { Developer, Project } from "@/types";

const PRIORITY_LABELS: Record<string, string> = {
  p0: "P0 – Critical", p1: "P1 – High", p2: "P2 – Medium", p3: "P3 – Low",
};
const STATUS_LABELS: Record<string, string> = {
  todo: "To Do", in_progress: "In Progress", blocked: "Blocked",
  review: "Review", completed: "Completed", cancelled: "Cancelled",
};

interface Props {
  defaultValues?: Partial<CreateTaskInput>;
  onSubmit: (data: CreateTaskInput) => void;
  isLoading?: boolean;
  error?: string;
  submitLabel?: string;
  children?: React.ReactNode;
}

const inputClass =
  "w-full rounded-md border border-[var(--dp-hairline)] bg-[var(--dp-surface-2)] px-3 py-2 text-sm text-[var(--dp-ink)] placeholder-[var(--dp-ink-subtle)] focus:outline-none focus:ring-2 focus:ring-[var(--dp-primary)]";

export function TaskForm({ defaultValues, onSubmit, isLoading, error, submitLabel = "Save", children }: Props) {
  const { register, handleSubmit, formState: { errors } } = useForm<CreateTaskInput>({
    resolver: zodResolver(createTaskSchema),
    defaultValues: { priority: "p2", status: "todo", ...defaultValues },
  });

  const { data: projects = [] } = useQuery<Project[]>({
    queryKey: ["projects-list"],
    queryFn: async () => (await api.get("/projects")).data.data,
  });

  const { data: developers = [] } = useQuery<Developer[]>({
    queryKey: ["developers"],
    queryFn: async () => (await api.get("/users/developers")).data.data,
  });

  return (
    <form onSubmit={handleSubmit(onSubmit)} className="space-y-4">
      {/* Title */}
      <div>
        <label className="mb-1 block text-sm font-medium text-[var(--dp-ink)]">Title *</label>
        <input {...register("title")} placeholder="Task title" className={inputClass} />
        {errors.title && <p className="mt-1 text-xs text-dp-error">{errors.title.message}</p>}
      </div>

      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
        {/* Project */}
        <div>
          <label className="mb-1 block text-sm font-medium text-[var(--dp-ink)]">Project</label>
          <select {...register("project_id", { valueAsNumber: true })} className={inputClass}>
            <option value="">None</option>
            {projects.map((p) => (
              <option key={p.id} value={p.id}>{p.name}</option>
            ))}
          </select>
        </div>

        {/* Owner */}
        <div>
          <label className="mb-1 block text-sm font-medium text-[var(--dp-ink)]">Owner</label>
          <select {...register("owner_id", { valueAsNumber: true })} className={inputClass}>
            <option value="">Unassigned</option>
            {developers.map((d) => (
              <option key={d.id} value={d.id}>{d.name}</option>
            ))}
          </select>
        </div>
      </div>

      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
        {/* Priority */}
        <div>
          <label className="mb-1 block text-sm font-medium text-[var(--dp-ink)]">Priority *</label>
          <select {...register("priority")} className={inputClass}>
            {TASK_PRIORITIES.map((p) => (
              <option key={p} value={p}>{PRIORITY_LABELS[p]}</option>
            ))}
          </select>
          {errors.priority && <p className="mt-1 text-xs text-dp-error">{errors.priority.message}</p>}
        </div>

        {/* Status */}
        <div>
          <label className="mb-1 block text-sm font-medium text-[var(--dp-ink)]">Status</label>
          <select {...register("status")} className={inputClass}>
            {TASK_STATUSES.map((s) => (
              <option key={s} value={s}>{STATUS_LABELS[s]}</option>
            ))}
          </select>
        </div>
      </div>

      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
        {/* Start Date */}
        <div>
          <label className="mb-1 block text-sm font-medium text-[var(--dp-ink)]">Start Date</label>
          <input type="date" {...register("start_date")} className={inputClass} />
        </div>

        {/* End Date */}
        <div>
          <label className="mb-1 block text-sm font-medium text-[var(--dp-ink)]">End Date</label>
          <input type="date" {...register("end_date")} className={inputClass} />
        </div>
      </div>

      {/* Description */}
      <div>
        <label className="mb-1 block text-sm font-medium text-[var(--dp-ink)]">Description</label>
        <textarea {...register("description")} rows={3} placeholder="Optional description" className={inputClass} />
      </div>

      {/* Notes */}
      <div>
        <label className="mb-1 block text-sm font-medium text-[var(--dp-ink)]">Notes</label>
        <textarea {...register("notes")} rows={2} placeholder="Additional notes" className={inputClass} />
      </div>

      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
        {/* Source */}
        <div>
          <label className="mb-1 block text-sm font-medium text-[var(--dp-ink)]">Source</label>
          <input {...register("source")} placeholder="e.g. client request, internal" className={inputClass} />
        </div>

        {/* Discord Thread URL */}
        <div>
          <label className="mb-1 block text-sm font-medium text-[var(--dp-ink)]">Discord Thread URL</label>
          <input {...register("discord_thread_url")} placeholder="https://discord.com/..." className={inputClass} />
          {errors.discord_thread_url && (
            <p className="mt-1 text-xs text-dp-error">{errors.discord_thread_url.message}</p>
          )}
        </div>
      </div>

      {children}

      {error && <p className="text-sm text-dp-error">{error}</p>}

      <button
        type="submit"
        disabled={isLoading}
        className="w-full rounded-md bg-[var(--dp-primary)] px-4 py-2 text-sm font-medium text-white hover:bg-[var(--dp-primary-hover)] disabled:opacity-50 sm:w-auto"
      >
        {isLoading ? "Saving…" : submitLabel}
      </button>
    </form>
  );
}
