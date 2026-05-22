// TODO: Replace this placeholder style with final design from DESIGN.md.
import type { TaskPriority } from "@/features/tasks/types";

const PRIORITY_CONFIG: Record<TaskPriority, { label: string; className: string }> = {
  p0: { label: "P0 – Critical", className: "bg-red-500/15 text-red-400 border border-red-500/30" },
  p1: { label: "P1 – High",     className: "bg-orange-500/15 text-orange-400 border border-orange-500/30" },
  p2: { label: "P2 – Medium",   className: "bg-yellow-500/15 text-yellow-400 border border-yellow-500/30" },
  p3: { label: "P3 – Low",      className: "bg-[var(--dp-surface-2)] text-[var(--dp-ink-muted)] border border-[var(--dp-hairline)]" },
};

interface Props {
  priority: TaskPriority;
  size?: "sm" | "md";
}

export function TaskPriorityBadge({ priority, size = "md" }: Props) {
  const cfg = PRIORITY_CONFIG[priority] ?? PRIORITY_CONFIG.p2;
  const padding = size === "sm" ? "px-1.5 py-0.5 text-[10px]" : "px-2 py-0.5 text-xs";
  return (
    <span className={`inline-flex items-center rounded font-medium ${padding} ${cfg.className}`}>
      {cfg.label}
    </span>
  );
}

