import { cn } from "@/lib/utils";
import { PROJECT_STATUS_LABELS, type ProjectStatus } from "@/lib/constants";

const projectStatusStyles: Record<ProjectStatus, string> = {
  develop:   "bg-dp-tint-sky text-dp-link-blue border-transparent",
  maintain:  "bg-dp-tint-yellow text-dp-brand-orange border-transparent",
  on_hold:   "bg-dp-tint-gray text-dp-ink-muted border-transparent",
  completed: "bg-dp-tint-mint text-dp-brand-green border-transparent",
  archived:  "bg-dp-tint-gray text-dp-ink-tertiary border-transparent",
};

interface ProjectStatusBadgeProps {
  status: ProjectStatus;
  className?: string;
}

export function ProjectStatusBadge({ status, className }: ProjectStatusBadgeProps) {
  return (
    <span
      className={cn(
        "inline-flex items-center rounded-full border px-2.5 py-0.5 text-xs font-semibold",
        projectStatusStyles[status] ?? "bg-dp-tint-gray text-dp-ink-muted",
        className
      )}
    >
      {PROJECT_STATUS_LABELS[status] ?? status}
    </span>
  );
}
