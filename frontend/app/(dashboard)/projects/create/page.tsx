"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import api from "@/lib/api";
import { PageHeader } from "@/components/shared/page-header";
import { PROJECT_STATUSES, PROJECT_STATUS_LABELS, TICKET_PRIORITIES, TICKET_PRIORITY_LABELS } from "@/lib/constants";

export default function CreateProjectPage() {
  const router = useRouter();
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");
  const [publicEnabled, setPublicEnabled] = useState(false);

  async function handleSubmit(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();
    setLoading(true);
    setError("");
    const form = new FormData(e.currentTarget);
    try {
      const res = await api.post("/projects", {
        name: form.get("name"),
        description: form.get("description") || undefined,
        client_name: form.get("client_name") || undefined,
        status: form.get("status"),
        priority: form.get("priority"),
        start_date: form.get("start_date") || undefined,
        deadline: form.get("deadline") || undefined,
      });
      if (publicEnabled) {
        const id = res.data.data?.id;
        if (id) {
          await api.put(`/projects/${id}`, {
            public_ticket_enabled: true,
            public_ticket_title: form.get("public_ticket_title") || undefined,
            public_ticket_description: form.get("public_ticket_description") || undefined,
            public_ticket_success_message: form.get("public_ticket_success_message") || undefined,
          });
        }
      }
      router.push("/projects");
    } catch (err: unknown) {
      const msg = (err as { response?: { data?: { message?: string } } })?.response?.data?.message;
      setError(msg || "Failed to create project");
    } finally {
      setLoading(false);
    }
  }

  const inputCls =
    "w-full rounded-md border border-[var(--dp-hairline)] bg-[var(--dp-surface-2)] px-3 py-2 text-sm text-[var(--dp-ink)] placeholder:text-[var(--dp-ink-tertiary)] focus:border-[var(--dp-primary)] focus:outline-none";

  return (
    <div className="mx-auto max-w-2xl">
      <PageHeader title="Create Project" />
      {error && <p className="mb-4 text-sm text-dp-error">{error}</p>}
      <form
        onSubmit={handleSubmit}
        className="space-y-4 rounded-lg border border-[var(--dp-hairline)] bg-[var(--dp-surface-1)] p-4 sm:p-6"
      >
        <div>
          <label className="mb-1 block text-xs font-medium text-[var(--dp-ink-subtle)]">Name *</label>
          <input name="name" required className={inputCls} placeholder="Project name" />
        </div>
        <div>
          <label className="mb-1 block text-xs font-medium text-[var(--dp-ink-subtle)]">Description</label>
          <textarea name="description" rows={3} className={inputCls} placeholder="Brief description" />
        </div>
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <div>
            <label className="mb-1 block text-xs font-medium text-[var(--dp-ink-subtle)]">Status *</label>
            <select name="status" required className={inputCls}>
              {PROJECT_STATUSES.map((s) => (
                <option key={s} value={s}>{PROJECT_STATUS_LABELS[s]}</option>
              ))}
            </select>
          </div>
          <div>
            <label className="mb-1 block text-xs font-medium text-[var(--dp-ink-subtle)]">Priority *</label>
            <select name="priority" required className={inputCls} defaultValue="medium">
              {TICKET_PRIORITIES.map((p) => (
                <option key={p} value={p}>{TICKET_PRIORITY_LABELS[p]}</option>
              ))}
            </select>
          </div>
        </div>
        <div>
          <label className="mb-1 block text-xs font-medium text-[var(--dp-ink-subtle)]">Client Name</label>
          <input name="client_name" className={inputCls} placeholder="Client or company name" />
        </div>
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <div>
            <label className="mb-1 block text-xs font-medium text-[var(--dp-ink-subtle)]">Start Date</label>
            <input name="start_date" type="date" className={inputCls} />
          </div>
          <div>
            <label className="mb-1 block text-xs font-medium text-[var(--dp-ink-subtle)]">Deadline</label>
            <input name="deadline" type="date" className={inputCls} />
          </div>
        </div>

        {/* Public Ticket Submission */}
        <div className="rounded-lg border border-[var(--dp-hairline)] p-4 space-y-3">
          <div className="flex items-start justify-between gap-3">
            <div>
              <p className="text-sm font-medium text-[var(--dp-ink)]">Public Ticket Submission</p>
              <p className="text-xs text-[var(--dp-ink-subtle)]">Allow guests to submit tickets without logging in</p>
            </div>
            <button
              type="button"
              onClick={() => setPublicEnabled((v) => !v)}
              className={`relative inline-flex h-5 w-9 shrink-0 items-center rounded-full transition-colors ${
                publicEnabled ? "bg-[var(--dp-primary)]" : "bg-[var(--dp-surface-3)]"
              }`}
            >
              <span
                className={`inline-block h-3.5 w-3.5 transform rounded-full bg-white transition-transform ${
                  publicEnabled ? "translate-x-5" : "translate-x-1"
                }`}
              />
            </button>
          </div>
          {publicEnabled && (
            <div className="space-y-3 pt-1">
              <div>
                <label className="mb-1 block text-xs font-medium text-[var(--dp-ink-subtle)]">Form Title</label>
                <input name="public_ticket_title" className={inputCls} placeholder="e.g. Report an issue" />
              </div>
              <div>
                <label className="mb-1 block text-xs font-medium text-[var(--dp-ink-subtle)]">Form Description</label>
                <textarea
                  name="public_ticket_description"
                  rows={2}
                  className={inputCls}
                  placeholder="Instructions shown to the guest above the form"
                />
              </div>
              <div>
                <label className="mb-1 block text-xs font-medium text-[var(--dp-ink-subtle)]">Success Message</label>
                <input
                  name="public_ticket_success_message"
                  className={inputCls}
                  placeholder="e.g. Thank you! We'll be in touch soon."
                />
              </div>
            </div>
          )}
        </div>

        <div className="flex flex-col-reverse gap-2 pt-2 sm:flex-row sm:justify-end">
          <button
            type="button"
            onClick={() => router.back()}
            className="w-full rounded-md px-4 py-2 text-sm text-[var(--dp-ink-subtle)] hover:text-[var(--dp-ink)] sm:w-auto"
          >
            Cancel
          </button>
          <button
            type="submit"
            disabled={loading}
            className="w-full rounded-md bg-[var(--dp-primary)] px-4 py-2 text-sm font-medium text-white hover:bg-[var(--dp-primary-hover)] disabled:opacity-50 sm:w-auto"
          >
            {loading ? "Creating..." : "Create Project"}
          </button>
        </div>
      </form>
    </div>
  );
}
