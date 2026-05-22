// TODO: Replace this placeholder style with final design from DESIGN.md.
import type { TaskStatus } from "@/features/tasks/types";

const STATUS_CONFIG: Record<TaskStatus, { label: string; className: string }> = {
  todo:        { label: "To Do",      className: "bg-[var(--dp-surface-3)] text-[var(--dp-ink-muted)]" },
  in_progress: { label: "In Progress", className: "bg-blue-500/10 text-blue-400" },
  blocked:     { label: "Blocked",    className: "bg-red-500/10 text-red-400" },
  review:      { label: "Review",     className: "bg-purple-500/10 text-purple-400" },
  completed:   { label: "Completed",  className: "bg-green-500/10 text-green-400" },
  cancelled:   { label: "Cancelled",  className: "bg-[var(--dp-surface-2)] text-[var(--dp-ink-tertiary)] line-through" },
};

interface Props {
  status: TaskStatus;
  size?: "sm" | "md";
}

export function TaskStatusBadge({ status, size = "md" }: Props) {
  const cfg = STATUS_CONFIG[status] ?? STATUS_CONFIG.todo;
  const padding = size === "sm" ? "px-1.5 py-0.5 text-[10px]" : "px-2 py-0.5 text-xs";
  return (
    <span className={`inline-flex items-center rounded-full font-medium ${padding} ${cfg.className}`}>
      {cfg.label}
    </span>
  );
}
