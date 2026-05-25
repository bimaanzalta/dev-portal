import { cn } from "@/lib/utils";
import { TICKET_STATUS_LABELS, type TicketStatus } from "@/lib/constants";

const statusStyles: Record<TicketStatus, string> = {
  new:           "bg-dp-tint-sky text-dp-link-blue border-transparent",
  assigned:      "bg-dp-tint-lavender text-dp-brand-purple border-transparent",
  in_progress:   "bg-dp-tint-yellow text-dp-brand-orange border-transparent",
  need_review:   "bg-dp-tint-lavender text-dp-brand-purple-800 border-transparent",
  need_feedback: "bg-dp-tint-peach text-dp-brand-orange-deep border-transparent",
  resolved:      "bg-dp-tint-mint text-dp-brand-green border-transparent",
  closed:        "bg-dp-tint-gray text-dp-ink-muted border-transparent",
  blocked:       "bg-dp-tint-rose text-dp-error border-transparent",
  reopened:      "bg-dp-tint-yellow-bold text-dp-brand-orange border-transparent",
};

interface StatusBadgeProps {
  status: TicketStatus;
  className?: string;
}

export function StatusBadge({ status, className }: StatusBadgeProps) {
  return (
    <span
      className={cn(
        "inline-flex items-center rounded-full border px-2.5 py-0.5 text-xs font-semibold",
        statusStyles[status],
        className
      )}
    >
      {TICKET_STATUS_LABELS[status]}
    </span>
  );
}
