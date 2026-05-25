"use client";

import { use, useState } from "react";
import { useQuery } from "@tanstack/react-query";
import api from "@/lib/api";
import { PageHeader } from "@/components/shared/page-header";
import { StatusBadge } from "@/components/shared/status-badge";
import { PriorityBadge } from "@/components/shared/priority-badge";
import { TicketAssignDialog } from "@/components/tickets/ticket-assign-dialog";
import { formatDate, formatDateTime } from "@/lib/utils";
import { TICKET_TYPE_LABELS } from "@/lib/constants";
import { canAssignTickets, isInternalUser } from "@/lib/permissions";
import { useAuth } from "@/lib/auth";
import { AttachmentList } from "@/components/tickets/attachment-list";
import { TICKET_SOURCE_LABELS } from "@/lib/constants";
import type { TicketDetail, TicketComment, TicketWorklog } from "@/types";

export default function TicketDetailPage({ params }: { params: Promise<{ ticketNumber: string }> }) {
  const { ticketNumber } = use(params);
  const { user } = useAuth();
  const [assignOpen, setAssignOpen] = useState(false);

  const { data: ticket } = useQuery({
    queryKey: ["ticket", ticketNumber],
    queryFn: async () => {
      const res = await api.get(`/tickets/${ticketNumber}`);
      return res.data.data as TicketDetail;
    },
  });

  const { data: comments } = useQuery({
    queryKey: ["ticket-comments", ticket?.id],
    queryFn: async () => {
      const res = await api.get(`/tickets/${ticket!.id}/comments`);
      return res.data.data as TicketComment[];
    },
    enabled: !!ticket?.id,
  });

  const { data: worklogs } = useQuery({
    queryKey: ["ticket-worklogs", ticket?.id],
    queryFn: async () => {
      const res = await api.get(`/tickets/${ticket!.id}/worklogs`);
      return res.data.data as TicketWorklog[];
    },
    enabled: !!ticket?.id,
  });

  if (!ticket) {
    return <div className="flex justify-center py-12"><div className="h-5 w-5 animate-spin rounded-full border-2 border-dp-primary border-t-transparent" /></div>;
  }

  const showAssignButton = canAssignTickets(user?.role_slug);
  const isManager = canAssignTickets(user?.role_slug);

  return (
    <div>
      <PageHeader title={ticket.title} description={`${ticket.ticket_number} · ${ticket.project_name}`} />

      <div className="grid grid-cols-1 gap-6 lg:grid-cols-3">
        {/* Main content */}
        <div className="lg:col-span-2 space-y-5">
          {/* Description */}
          {ticket.description && (
            <div className="rounded-lg border border-[var(--dp-hairline)] bg-[var(--dp-surface-1)] p-5">
              <h3 className="mb-2 text-sm font-medium text-[var(--dp-ink)]">Description</h3>
              <p className="whitespace-pre-wrap text-sm text-[var(--dp-ink-muted)]">{ticket.description}</p>
            </div>
          )}

          {/* Attachments */}
          <div className="rounded-lg border border-[var(--dp-hairline)] bg-[var(--dp-surface-1)] p-5">
            <AttachmentList
              ticketId={ticket.id}
              canUpload={true}
              canDelete={isManager}
            />
          </div>

          {/* Comments */}
          <div className="rounded-lg border border-[var(--dp-hairline)] bg-[var(--dp-surface-1)] p-5">
            <h3 className="mb-3 text-sm font-medium text-[var(--dp-ink)]">Comments ({comments?.length || 0})</h3>
            <div className="space-y-3">
              {comments?.map((c) => (
                <div key={c.id} className="rounded-md border border-[var(--dp-hairline)] bg-[var(--dp-surface-2)] p-3">
                  <div className="mb-1 flex items-center gap-2 text-xs">
                    <span className="font-medium text-[var(--dp-ink)]">{c.user_name}</span>
                    <span className="text-[var(--dp-ink-tertiary)]">{formatDateTime(c.created_at)}</span>
                    {c.visibility === "internal" && <span className="rounded-sm bg-dp-tint-yellow px-1.5 py-0.5 text-[10px] font-semibold text-dp-brand-orange">Internal</span>}
                  </div>
                  <p className="text-sm text-[var(--dp-ink-muted)]">{c.comment}</p>
                </div>
              ))}
              {!comments?.length && <p className="text-sm text-[var(--dp-ink-subtle)]">No comments yet</p>}
            </div>
          </div>

          {/* Worklogs */}
          <div className="rounded-lg border border-[var(--dp-hairline)] bg-[var(--dp-surface-1)] p-5">
            <h3 className="mb-3 text-sm font-medium text-[var(--dp-ink)]">Worklogs ({worklogs?.length || 0})</h3>
            <div className="space-y-2">
              {worklogs?.map((w) => (
                <div key={w.id} className="flex items-center justify-between rounded-md border border-[var(--dp-hairline)] bg-[var(--dp-surface-2)] px-3 py-2 text-sm">
                  <div>
                    <span className="text-[var(--dp-ink)]">{w.developer_name}</span>
                    <span className="ml-2 text-[var(--dp-ink-tertiary)]">{w.work_date}</span>
                  </div>
                  <span className="font-mono text-xs text-[var(--dp-ink-muted)]">{Math.floor(w.duration_minutes / 60)}h {w.duration_minutes % 60}m</span>
                </div>
              ))}
              {!worklogs?.length && <p className="text-sm text-[var(--dp-ink-subtle)]">No worklogs recorded</p>}
            </div>
          </div>
        </div>

        {/* Sidebar */}
        <div className="space-y-4">
          <div className="rounded-lg border border-[var(--dp-hairline)] bg-[var(--dp-surface-1)] p-5">
            <dl className="space-y-3 text-sm">
              <div><dt className="text-[var(--dp-ink-subtle)]">Status</dt><dd className="mt-0.5"><StatusBadge status={ticket.status} /></dd></div>
              <div><dt className="text-[var(--dp-ink-subtle)]">Priority</dt><dd className="mt-0.5"><PriorityBadge priority={ticket.priority} /></dd></div>
              <div><dt className="text-[var(--dp-ink-subtle)]">Type</dt><dd className="mt-0.5 text-[var(--dp-ink)]">{TICKET_TYPE_LABELS[ticket.type]}</dd></div>
              <div>
                <dt className="text-[var(--dp-ink-subtle)]">Source</dt>
                <dd className="mt-0.5">
                  {ticket.source === "public" ? (
                    <span className="inline-flex items-center rounded-full bg-dp-tint-sky px-2.5 py-0.5 text-xs font-semibold text-dp-link-blue">
                      Public
                    </span>
                  ) : (
                    <span className="text-[var(--dp-ink)]">{TICKET_SOURCE_LABELS[ticket.source] ?? "Internal"}</span>
                  )}
                </dd>
              </div>
              <div><dt className="text-[var(--dp-ink-subtle)]">Created by</dt><dd className="mt-0.5 text-[var(--dp-ink)]">{ticket.creator_name}</dd></div>
              <div><dt className="text-[var(--dp-ink-subtle)]">Due date</dt><dd className="mt-0.5 text-[var(--dp-ink)]">{formatDate(ticket.due_date)}</dd></div>
              <div><dt className="text-[var(--dp-ink-subtle)]">Created</dt><dd className="mt-0.5 text-[var(--dp-ink)]">{formatDate(ticket.created_at)}</dd></div>
            </dl>
          </div>

          {/* Guest Reporter — internal roles only, public tickets only */}
          {isInternalUser(user?.role_slug) && ticket.source === "public" && ticket.guest_reporter && (
            <div className="rounded-lg border border-dp-tint-sky bg-dp-tint-sky/40 p-5">
              <h3 className="mb-3 text-sm font-medium text-[var(--dp-ink)]">Guest Reporter</h3>
              <dl className="space-y-2 text-sm">
                {ticket.guest_reporter.name && (
                  <div><dt className="text-[var(--dp-ink-subtle)]">Name</dt><dd className="text-[var(--dp-ink)]">{ticket.guest_reporter.name}</dd></div>
                )}
                {ticket.guest_reporter.email && (
                  <div><dt className="text-[var(--dp-ink-subtle)]">Email</dt><dd className="text-[var(--dp-ink)]">{ticket.guest_reporter.email}</dd></div>
                )}
                {ticket.guest_reporter.phone && (
                  <div><dt className="text-[var(--dp-ink-subtle)]">Phone</dt><dd className="text-[var(--dp-ink)]">{ticket.guest_reporter.phone}</dd></div>
                )}
              </dl>
            </div>
          )}

          <div className="rounded-lg border border-[var(--dp-hairline)] bg-[var(--dp-surface-1)] p-5">
            <div className="mb-3 flex items-center justify-between">
              <h3 className="text-sm font-medium text-[var(--dp-ink)]">Assignees ({ticket.assignees?.length || 0})</h3>
              {showAssignButton && (
                <button
                  type="button"
                  onClick={() => setAssignOpen(true)}
                  className="rounded-md border border-[var(--dp-hairline)] px-2.5 py-1 text-xs font-medium text-[var(--dp-ink-muted)] hover:border-[var(--dp-primary)] hover:text-[var(--dp-primary)]"
                >
                  Manage
                </button>
              )}
            </div>
            {ticket.assignees?.length ? (
              <ul className="space-y-2">
                {ticket.assignees.map((a) => (
                  <li key={a.id} className="flex items-center gap-2 text-sm">
                    {a.avatar_url ? <img src={a.avatar_url} alt="" className="h-5 w-5 rounded-full" /> : <div className="flex h-5 w-5 items-center justify-center rounded-full bg-[var(--dp-surface-3)] text-[10px] text-[var(--dp-ink-subtle)]">{a.name[0]}</div>}
                    <span className="text-[var(--dp-ink)]">{a.name}</span>
                    {a.developer_id === ticket.primary_assignee_id && (
                      <span className="rounded bg-[var(--dp-primary)]/10 px-1.5 py-0.5 text-[10px] font-medium text-[var(--dp-primary)]">Primary</span>
                    )}
                  </li>
                ))}
              </ul>
            ) : (
              <p className="text-sm text-[var(--dp-ink-subtle)]">Unassigned</p>
            )}
          </div>
        </div>
      </div>

      {assignOpen && (
        <TicketAssignDialog
          ticket={ticket}
          open={assignOpen}
          onClose={() => setAssignOpen(false)}
        />
      )}
    </div>
  );
}
