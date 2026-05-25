import { cn } from "@/lib/utils";
import { TICKET_PRIORITY_LABELS, type TicketPriority } from "@/lib/constants";

const priorityStyles: Record<TicketPriority, string> = {
  low:    "bg-dp-tint-gray text-dp-ink-muted",
  medium: "bg-dp-tint-sky text-dp-link-blue",
  high:   "bg-dp-tint-peach text-dp-brand-orange-deep",
  urgent: "bg-dp-tint-rose text-dp-error",
};

interface PriorityBadgeProps {
  priority: TicketPriority;
  className?: string;
}

export function PriorityBadge({ priority, className }: PriorityBadgeProps) {
  return (
    <span
      className={cn(
        "inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-semibold",
        priorityStyles[priority],
        className
      )}
    >
      {TICKET_PRIORITY_LABELS[priority]}
    </span>
  );
}
