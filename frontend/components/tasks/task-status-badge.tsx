import type { TaskStatus } from "@/features/tasks/types";

const STATUS_CONFIG: Record<TaskStatus, { label: string; className: string }> = {
  todo:        { label: "To Do",       className: "bg-dp-tint-gray text-dp-ink-muted" },
  in_progress: { label: "In Progress", className: "bg-dp-tint-sky text-dp-link-blue" },
  blocked:     { label: "Blocked",     className: "bg-dp-tint-rose text-dp-error" },
  review:      { label: "Review",      className: "bg-dp-tint-lavender text-dp-brand-purple-800" },
  completed:   { label: "Completed",   className: "bg-dp-tint-mint text-dp-brand-green" },
  cancelled:   { label: "Cancelled",   className: "bg-dp-tint-gray text-dp-ink-tertiary line-through" },
};

interface Props {
  status: TaskStatus;
  size?: "sm" | "md";
}

export function TaskStatusBadge({ status, size = "md" }: Props) {
  const cfg = STATUS_CONFIG[status] ?? STATUS_CONFIG.todo;
  const padding = size === "sm" ? "px-1.5 py-0.5 text-[10px]" : "px-2 py-0.5 text-xs";
  return (
    <span className={`inline-flex items-center rounded-full font-semibold ${padding} ${cfg.className}`}>
      {cfg.label}
    </span>
  );
}
