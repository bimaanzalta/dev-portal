"use client";

import { useQuery } from "@tanstack/react-query";
import Link from "next/link";
import { useSearchParams } from "next/navigation";
import api from "@/lib/api";
import { PageHeader } from "@/components/shared/page-header";
import { EmptyState } from "@/components/shared/empty-state";
import { StatusBadge } from "@/components/shared/status-badge";
import { PriorityBadge } from "@/components/shared/priority-badge";
import type { Ticket } from "@/types";
import { Ticket as TicketIcon, PlusCircle } from "lucide-react";

// TODO: Replace this placeholder UI with final design from DESIGN.md.

export default function ReporterTicketsPage() {
  const searchParams = useSearchParams();
  const projectId = searchParams.get("project_id");

  const { data: tickets, isLoading } = useQuery<Ticket[]>({
    queryKey: ["reporter-tickets", projectId],
    queryFn: async () => {
      const params = new URLSearchParams();
      if (projectId) params.set("project_id", projectId);
      const res = await api.get(`/tickets/my?${params}`);
      return res.data.data ?? [];
    },
  });

  const newTicketBtn = (
    <Link
      href="/reporter/tickets/create"
      className="inline-flex items-center gap-1.5 rounded-md bg-[var(--dp-primary)] px-3 py-2 text-sm font-medium text-white hover:bg-[var(--dp-primary-hover)]"
    >
      <PlusCircle className="h-4 w-4" />
      New Ticket
    </Link>
  );

  return (
    <div className="space-y-6">
      <PageHeader
        title="Tickets"
        description="Tickets you have created or are handling"
        action={newTicketBtn}
      />

      {isLoading && (
        <div className="flex justify-center py-12">
          <div className="h-6 w-6 animate-spin rounded-full border-2 border-[var(--dp-primary)] border-t-transparent" />
        </div>
      )}

      {!isLoading && (!tickets || tickets.length === 0) && (
        <EmptyState
          icon={<TicketIcon className="h-8 w-8" />}
          title="No tickets yet"
          description="Create a ticket on behalf of a client."
          action={newTicketBtn}
        />
      )}

      {tickets && tickets.length > 0 && (
        <>
          {/* Mobile card list */}
          <div className="block sm:hidden space-y-2">
            {tickets.map((t) => (
              <div
                key={t.id}
                className="rounded-lg border border-[var(--dp-hairline)] bg-[var(--dp-surface-1)] p-4"
              >
                <div className="mb-2">
                  <p className="font-mono text-xs text-[var(--dp-ink-subtle)] mb-0.5">{t.ticket_number}</p>
                  <Link
                    href={`/reporter/tickets/${t.ticket_number}`}
                    className="font-medium text-[var(--dp-ink)] hover:text-[var(--dp-primary)] leading-snug"
                  >
                    {t.title}
                  </Link>
                  {t.project_name && (
                    <p className="text-xs text-[var(--dp-ink-tertiary)] mt-0.5">{t.project_name}</p>
                  )}
                </div>
                <div className="flex flex-wrap gap-2">
                  <StatusBadge status={t.status} />
                  <PriorityBadge priority={t.priority} />
                </div>
              </div>
            ))}
          </div>

          {/* Desktop table */}
          <div className="hidden sm:block overflow-hidden rounded-lg border border-[var(--dp-hairline)] bg-[var(--dp-surface-1)]">
            <div className="overflow-x-auto">
              <table className="w-full text-sm">
                <thead>
                  <tr className="border-b border-[var(--dp-hairline)] bg-[var(--dp-surface-2)]">
                    <th className="px-4 py-3 text-left font-medium text-[var(--dp-ink-subtle)]">#</th>
                    <th className="px-4 py-3 text-left font-medium text-[var(--dp-ink-subtle)]">Title</th>
                    <th className="px-4 py-3 text-left font-medium text-[var(--dp-ink-subtle)]">Status</th>
                    <th className="px-4 py-3 text-left font-medium text-[var(--dp-ink-subtle)]">Priority</th>
                    <th className="px-4 py-3 text-left font-medium text-[var(--dp-ink-subtle)]">Project</th>
                  </tr>
                </thead>
                <tbody>
                  {tickets.map((t) => (
                    <tr key={t.id} className="border-b border-[var(--dp-hairline)] hover:bg-[var(--dp-surface-2)]">
                      <td className="px-4 py-3 font-mono text-xs text-[var(--dp-ink-subtle)]">
                        {t.ticket_number}
                      </td>
                      <td className="px-4 py-3">
                        <Link
                          href={`/reporter/tickets/${t.ticket_number}`}
                          className="font-medium text-[var(--dp-ink)] hover:text-[var(--dp-primary)]"
                        >
                          {t.title}
                        </Link>
                      </td>
                      <td className="px-4 py-3"><StatusBadge status={t.status} /></td>
                      <td className="px-4 py-3"><PriorityBadge priority={t.priority} /></td>
                      <td className="px-4 py-3 text-[var(--dp-ink-subtle)]">{t.project_name}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </div>
        </>
      )}
    </div>
  );
}
