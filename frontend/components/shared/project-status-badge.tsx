import { cn } from "@/lib/utils";
import { PROJECT_STATUS_LABELS, type ProjectStatus } from "@/lib/constants";

// TODO: Replace this placeholder style with final design from DESIGN.md

const projectStatusColors: Record<ProjectStatus, string> = {
  develop: "bg-blue-500/10 text-blue-400 border-blue-500/20",
  maintain: "bg-amber-500/10 text-amber-400 border-amber-500/20",
  on_hold: "bg-gray-500/10 text-gray-400 border-gray-500/20",
  completed: "bg-green-500/10 text-green-400 border-green-500/20",
  archived: "bg-gray-500/10 text-gray-500 border-gray-500/20",
};

interface ProjectStatusBadgeProps {
  status: ProjectStatus;
  className?: string;
}

export function ProjectStatusBadge({ status, className }: ProjectStatusBadgeProps) {
  return (
    <span
      className={cn(
        "inline-flex items-center rounded-full border px-2 py-0.5 text-xs font-medium",
        projectStatusColors[status] ?? "bg-gray-500/10 text-gray-400",
        className
      )}
    >
      {PROJECT_STATUS_LABELS[status] ?? status}
    </span>
  );
}
