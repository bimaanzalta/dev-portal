"use client";

import Link from "next/link";
import { useQuery } from "@tanstack/react-query";
import api from "@/lib/api";
import { useAuth } from "@/lib/auth";
import { PageHeader } from "@/components/shared/page-header";
import { StatusBadge } from "@/components/shared/status-badge";
import { PriorityBadge } from "@/components/shared/priority-badge";
import { EmptyState } from "@/components/shared/empty-state";
import type { Ticket } from "@/types";
import { ListTodo } from "lucide-react";

export default function MyTicketsPage() {
  const { user } = useAuth();

  const { data: tickets } = useQuery({
    queryKey: ["my-tickets", user?.id],
    queryFn: async () => {
      const res = await api.get(`/tickets?assignee_id=${user!.id}`);
      return res.data.data as Ticket[];
    },
    enabled: !!user?.id,
  });

  return (
    <div>
      <PageHeader title="My Tickets" description="Tickets assigned to you" />
      {!tickets?.length ? (
        <EmptyState
          title="No tickets assigned"
          description="You have no tickets assigned to you"
          icon={<ListTodo className="h-8 w-8" />}
        />
      ) : (
        <div className="space-y-2">
          {tickets.map((ticket) => (
            <Link
              key={ticket.id}
              href={`/tickets/${ticket.ticket_number}`}
              className="flex flex-col gap-2 rounded-lg border border-[var(--dp-hairline)] bg-[var(--dp-surface-1)] px-4 py-3 transition-colors hover:bg-[var(--dp-surface-2)] sm:flex-row sm:items-center sm:justify-between"
            >
              <div className="flex items-center gap-3 min-w-0">
                <span className="shrink-0 font-mono text-xs text-[var(--dp-ink-subtle)]">{ticket.ticket_number}</span>
                <span className="truncate text-sm text-[var(--dp-ink)]">{ticket.title}</span>
              </div>
              <div className="flex items-center gap-2 shrink-0">
                <PriorityBadge priority={ticket.priority} />
                <StatusBadge status={ticket.status} />
              </div>
            </Link>
          ))}
        </div>
      )}
    </div>
  );
}
