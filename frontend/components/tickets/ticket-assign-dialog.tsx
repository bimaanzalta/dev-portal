"use client";

// TODO: Replace this placeholder UI with final design from DESIGN.md.

import { useState, useEffect } from "react";
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import api from "@/lib/api";
import type { Developer, TicketDetail } from "@/types";

interface Props {
  ticket: TicketDetail;
  open: boolean;
  onClose: () => void;
}

export function TicketAssignDialog({ ticket, open, onClose }: Props) {
  const queryClient = useQueryClient();

  const { data: developers = [] } = useQuery({
    queryKey: ["developers"],
    queryFn: async () => {
      const res = await api.get("/users/developers");
      return res.data.data as Developer[];
    },
    enabled: open,
  });

  // Pre-populate with current assignees.
  const [selectedIDs, setSelectedIDs] = useState<number[]>([]);
  const [primaryID, setPrimaryID] = useState<number | null>(null);
  const [error, setError] = useState("");

  useEffect(() => {
    if (open) {
      setSelectedIDs(ticket.assignees.map((a) => a.developer_id));
      setPrimaryID(ticket.primary_assignee_id ?? null);
      setError("");
    }
  }, [open, ticket]);

  const mutation = useMutation({
    mutationFn: async () => {
      const body: { developer_ids: number[]; primary_assignee_id?: number } = {
        developer_ids: selectedIDs,
      };
      if (primaryID !== null) body.primary_assignee_id = primaryID;
      const res = await api.post(`/tickets/${ticket.id}/assign`, body);
      return res.data.data as TicketDetail;
    },
    onSuccess: (updated) => {
      queryClient.setQueryData(["ticket", ticket.ticket_number], updated);
      onClose();
    },
    onError: (err: unknown) => {
      setError(
        (err as { response?: { data?: { message?: string } } })?.response?.data?.message ||
          "Failed to update assignees"
      );
    },
  });

  if (!open) return null;

  const toggle = (id: number) => {
    setSelectedIDs((prev) => {
      const next = prev.includes(id) ? prev.filter((x) => x !== id) : [...prev, id];
      // If primary is being removed, clear it.
      if (primaryID === id && !prev.includes(id) === false) setPrimaryID(null);
      return next;
    });
  };

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-4">
      <div className="w-full max-w-sm rounded-xl border border-[var(--dp-hairline)] bg-[var(--dp-surface-1)] p-4 shadow-xl sm:p-6">
        <h2 className="mb-1 text-base font-semibold text-[var(--dp-ink)]">Manage Assignees</h2>
        <p className="mb-4 text-sm text-[var(--dp-ink-muted)]">{ticket.ticket_number} · {ticket.title}</p>

        {developers.length === 0 && (
          <p className="py-4 text-center text-sm text-[var(--dp-ink-subtle)]">Loading developers…</p>
        )}

        <ul className="mb-4 max-h-64 space-y-1 overflow-y-auto">
          {developers.map((dev) => {
            const checked = selectedIDs.includes(dev.id);
            const isPrimary = primaryID === dev.id;
            return (
              <li
                key={dev.id}
                className="flex items-center justify-between rounded-md px-2 py-1.5 hover:bg-[var(--dp-surface-2)]"
              >
                <label className="flex flex-1 cursor-pointer items-center gap-3">
                  <input
                    type="checkbox"
                    checked={checked}
                    onChange={() => toggle(dev.id)}
                    className="h-4 w-4 rounded border-[var(--dp-hairline)] accent-[var(--dp-primary)]"
                  />
                  <span className="text-sm text-[var(--dp-ink)]">{dev.name}</span>
                  <span className="text-xs text-[var(--dp-ink-subtle)]">{dev.role_name}</span>
                </label>
                {checked && (
                  <button
                    type="button"
                    onClick={() => setPrimaryID(isPrimary ? null : dev.id)}
                    className={`ml-2 rounded px-2 py-0.5 text-xs font-medium transition-colors ${
                      isPrimary
                        ? "bg-[var(--dp-primary)] text-white"
                        : "border border-[var(--dp-hairline)] text-[var(--dp-ink-muted)] hover:border-[var(--dp-primary)] hover:text-[var(--dp-primary)]"
                    }`}
                  >
                    {isPrimary ? "Primary" : "Set Primary"}
                  </button>
                )}
              </li>
            );
          })}
        </ul>

        {error && <p className="mb-3 text-sm text-dp-error">{error}</p>}

        <div className="flex justify-end gap-2">
          <button
            type="button"
            onClick={onClose}
            className="rounded-md border border-[var(--dp-hairline)] px-4 py-2 text-sm text-[var(--dp-ink)] hover:bg-[var(--dp-surface-2)]"
          >
            Cancel
          </button>
          <button
            type="button"
            disabled={mutation.isPending}
            onClick={() => mutation.mutate()}
            className="rounded-md bg-[var(--dp-primary)] px-4 py-2 text-sm font-medium text-white hover:bg-[var(--dp-primary-hover)] disabled:opacity-50"
          >
            {mutation.isPending ? "Saving…" : "Save"}
          </button>
        </div>
      </div>
    </div>
  );
}
