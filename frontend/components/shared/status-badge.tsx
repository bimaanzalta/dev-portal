import { cn } from "@/lib/utils";
import { TICKET_STATUS_LABELS, type TicketStatus } from "@/lib/constants";

// TODO: Replace this placeholder style with final design from DESIGN.md
const statusColors: Record<TicketStatus, string> = {
  new: "bg-blue-500/10 text-blue-400 border-blue-500/20",
  assigned: "bg-indigo-500/10 text-indigo-400 border-indigo-500/20",
  in_progress: "bg-amber-500/10 text-amber-400 border-amber-500/20",
  need_review: "bg-purple-500/10 text-purple-400 border-purple-500/20",
  need_feedback: "bg-orange-500/10 text-orange-400 border-orange-500/20",
  resolved: "bg-green-500/10 text-green-400 border-green-500/20",
  closed: "bg-gray-500/10 text-gray-400 border-gray-500/20",
  blocked: "bg-red-500/10 text-red-400 border-red-500/20",
  reopened: "bg-yellow-500/10 text-yellow-400 border-yellow-500/20",
};

interface StatusBadgeProps {
  status: TicketStatus;
  className?: string;
}

export function StatusBadge({ status, className }: StatusBadgeProps) {
  return (
    <span
      className={cn(
        "inline-flex items-center rounded-full border px-2 py-0.5 text-xs font-medium",
        statusColors[status],
        className
      )}
    >
      {TICKET_STATUS_LABELS[status]}
    </span>
  );
}
