"use client";

// TODO: Replace this placeholder UI with final design from DESIGN.md.
import { useUpdateTaskStatus } from "@/features/tasks/hooks";
import type { Task, TaskStatus } from "@/features/tasks/types";

const TRANSITIONS: Record<TaskStatus, TaskStatus[]> = {
  todo:        ["in_progress", "cancelled"],
  in_progress: ["review", "blocked", "completed"],
  blocked:     ["in_progress", "cancelled"],
  review:      ["completed", "in_progress"],
  completed:   ["todo"],
  cancelled:   ["todo"],
};

const ACTION_LABELS: Partial<Record<TaskStatus, string>> = {
  todo:        "Reset",
  in_progress: "Start",
  review:      "Send for Review",
  completed:   "Complete",
  blocked:     "Mark Blocked",
  cancelled:   "Cancel",
};

interface Props {
  task: Task;
  onSuccess?: () => void;
}

export function TaskQuickStatusActions({ task, onSuccess }: Props) {
  const mutation = useUpdateTaskStatus(task.id);
  const next = TRANSITIONS[task.status as TaskStatus] ?? [];

  if (next.length === 0) return null;

  return (
    <div className="flex flex-wrap gap-1.5">
      {next.map((status) => (
        <button
          key={status}
          disabled={mutation.isPending}
          onClick={() => mutation.mutate(status, { onSuccess })}
          className="rounded-md border border-[var(--dp-hairline)] px-2.5 py-1 text-xs font-medium text-[var(--dp-ink-muted)] hover:border-[var(--dp-primary)] hover:text-[var(--dp-primary)] disabled:opacity-50 transition-colors"
        >
          {ACTION_LABELS[status] ?? status.replace(/_/g, " ")}
        </button>
      ))}
    </div>
  );
}
