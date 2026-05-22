import { cn } from "@/lib/utils";
import { TICKET_PRIORITY_LABELS, type TicketPriority } from "@/lib/constants";

// TODO: Replace this placeholder style with final design from DESIGN.md
const priorityColors: Record<TicketPriority, string> = {
  low: "bg-gray-500/10 text-gray-400",
  medium: "bg-blue-500/10 text-blue-400",
  high: "bg-orange-500/10 text-orange-400",
  urgent: "bg-red-500/10 text-red-400",
};

interface PriorityBadgeProps {
  priority: TicketPriority;
  className?: string;
}

export function PriorityBadge({ priority, className }: PriorityBadgeProps) {
  return (
    <span
      className={cn(
        "inline-flex items-center rounded-full px-2 py-0.5 text-xs font-medium",
        priorityColors[priority],
        className
      )}
    >
      {TICKET_PRIORITY_LABELS[priority]}
    </span>
  );
}
