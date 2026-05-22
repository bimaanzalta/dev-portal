"use client";

import { useState } from "react";
import Link from "next/link";
import { useQuery } from "@tanstack/react-query";
import api from "@/lib/api";
import { PageHeader } from "@/components/shared/page-header";
import { StatusBadge } from "@/components/shared/status-badge";
import { PriorityBadge } from "@/components/shared/priority-badge";
import { EmptyState } from "@/components/shared/empty-state";
import type { Ticket } from "@/types";
import { Plus, Ticket as TicketIcon } from "lucide-react";
import { formatDate } from "@/lib/utils";

export default function TicketsPage() {
  const [status, setStatus] = useState("");
  const [priority, setPriority] = useState("");

  const { data: tickets } = useQuery({
    queryKey: ["tickets", status, priority],
    queryFn: async () => {
      const params = new URLSearchParams();
      if (status) params.set("status", status);
      if (priority) params.set("priority", priority);
      const res = await api.get(`/tickets?${params}`);
      return res.data.data as Ticket[];
    },
  });

  return (
    <div>
      <PageHeader
        title="Tickets"
        description="All project tickets"
        action={
          <Link href="/tickets/create" className="inline-flex items-center gap-1.5 rounded-md bg-[var(--dp-primary)] px-3 py-1.5 text-sm font-medium text-white hover:bg-[var(--dp-primary-hover)]">
            <Plus className="h-3.5 w-3.5" /> New Ticket
          </Link>
        }
      />

      <div className="mb-4 flex flex-wrap gap-2">
        <select value={status} onChange={(e) => setStatus(e.target.value)} className="rounded-md border border-[var(--dp-hairline)] bg-[var(--dp-surface-2)] px-2.5 py-1 text-xs text-[var(--dp-ink-muted)]">
          <option value="">All Statuses</option>
          <option value="new">New</option>
          <option value="assigned">Assigned</option>
          <option value="in_progress">In Progress</option>
          <option value="need_review">Need Review</option>
          <option value="blocked">Blocked</option>
          <option value="resolved">Resolved</option>
          <option value="closed">Closed</option>
        </select>
        <select value={priority} onChange={(e) => setPriority(e.target.value)} className="rounded-md border border-[var(--dp-hairline)] bg-[var(--dp-surface-2)] px-2.5 py-1 text-xs text-[var(--dp-ink-muted)]">
          <option value="">All Priorities</option>
          <option value="low">Low</option>
          <option value="medium">Medium</option>
          <option value="high">High</option>
          <option value="urgent">Urgent</option>
        </select>
      </div>

      {!tickets?.length ? (
        <EmptyState title="No tickets found" icon={<TicketIcon className="h-8 w-8" />} />
      ) : (
        <div className="overflow-hidden rounded-lg border border-[var(--dp-hairline)]">
          <table className="w-full text-sm">
            <thead className="bg-[var(--dp-surface-1)]">
              <tr className="border-b border-[var(--dp-hairline)]">
                <th className="px-4 py-3 text-left text-xs font-medium text-[var(--dp-ink-subtle)]">Ticket</th>
                <th className="px-4 py-3 text-left text-xs font-medium text-[var(--dp-ink-subtle)]">Title</th>
                <th className="px-4 py-3 text-left text-xs font-medium text-[var(--dp-ink-subtle)]">Status</th>
                <th className="px-4 py-3 text-left text-xs font-medium text-[var(--dp-ink-subtle)]">Priority</th>
                <th className="px-4 py-3 text-left text-xs font-medium text-[var(--dp-ink-subtle)]">Assignee</th>
                <th className="px-4 py-3 text-left text-xs font-medium text-[var(--dp-ink-subtle)]">Due</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-[var(--dp-hairline)]">
              {tickets.map((ticket) => (
                <tr key={ticket.id} className="bg-[var(--dp-surface-1)] hover:bg-[var(--dp-surface-2)] transition-colors">
                  <td className="px-4 py-3 font-mono text-xs text-[var(--dp-ink-subtle)]">{ticket.ticket_number}</td>
                  <td className="px-4 py-3">
                    <Link href={`/tickets/${ticket.ticket_number}`} className="text-[var(--dp-ink)] hover:text-[var(--dp-primary)]">
                      {ticket.title}
                    </Link>
                    <p className="text-xs text-[var(--dp-ink-tertiary)]">{ticket.project_name}</p>
                  </td>
                  <td className="px-4 py-3"><StatusBadge status={ticket.status} /></td>
                  <td className="px-4 py-3"><PriorityBadge priority={ticket.priority} /></td>
                  <td className="px-4 py-3 text-[var(--dp-ink-subtle)]">{ticket.primary_assignee_name || "-"}</td>
                  <td className="px-4 py-3 text-xs text-[var(--dp-ink-subtle)]">{formatDate(ticket.due_date)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}
