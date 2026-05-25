import type { TaskPriority } from "@/features/tasks/types";

const PRIORITY_CONFIG: Record<TaskPriority, { label: string; className: string }> = {
  p0: { label: "P0 – Critical", className: "bg-dp-tint-rose text-dp-error border border-transparent" },
  p1: { label: "P1 – High",     className: "bg-dp-tint-peach text-dp-brand-orange-deep border border-transparent" },
  p2: { label: "P2 – Medium",   className: "bg-dp-tint-yellow text-dp-brand-orange border border-transparent" },
  p3: { label: "P3 – Low",      className: "bg-dp-tint-gray text-dp-ink-muted border border-transparent" },
};

interface Props {
  priority: TaskPriority;
  size?: "sm" | "md";
}

export function TaskPriorityBadge({ priority, size = "md" }: Props) {
  const cfg = PRIORITY_CONFIG[priority] ?? PRIORITY_CONFIG.p2;
  const padding = size === "sm" ? "px-1.5 py-0.5 text-[10px]" : "px-2 py-0.5 text-xs";
  return (
    <span className={`inline-flex items-center rounded font-semibold ${padding} ${cfg.className}`}>
      {cfg.label}
    </span>
  );
}
