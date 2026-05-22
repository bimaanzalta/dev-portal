"use client";

import { use, useState } from "react";
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import api from "@/lib/api";
import { PageHeader } from "@/components/shared/page-header";
import { PriorityBadge } from "@/components/shared/priority-badge";
import { PROJECT_STATUS_LABELS } from "@/lib/constants";
import { formatDate } from "@/lib/utils";
import { useAuth } from "@/lib/auth";
import { canManageProjects } from "@/lib/permissions";
import type { ProjectDetail } from "@/types";

export default function ProjectDetailPage({ params }: { params: Promise<{ slug: string }> }) {
  const { slug } = use(params);
  const { user } = useAuth();
  const queryClient = useQueryClient();
  const [copiedUrl, setCopiedUrl] = useState(false);
  const [editingPublic, setEditingPublic] = useState(false);
  const [publicForm, setPublicForm] = useState({
    public_ticket_title: "",
    public_ticket_description: "",
    public_ticket_success_message: "",
  });

  const { data: project } = useQuery({
    queryKey: ["project", slug],
    queryFn: async () => {
      const res = await api.get(`/projects/${slug}`);
      return res.data.data as ProjectDetail;
    },
  });

  const projectId = project?.id;
  const updatePublic = useMutation({
    mutationFn: (payload: Record<string, unknown>) => api.put(`/projects/${projectId}`, payload),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["project", slug] });
      setEditingPublic(false);
    },
  });

  if (!project) {
    return <div className="flex justify-center py-12"><div className="h-5 w-5 animate-spin rounded-full border-2 border-[var(--dp-primary)] border-t-transparent" /></div>;
  }

  const canManage = canManageProjects(user?.role_slug);
  const publicUrl = typeof window !== "undefined" ? `${window.location.origin}/${project.slug}` : `/${project.slug}`;

  function handleCopyUrl() {
    navigator.clipboard.writeText(publicUrl).then(() => {
      setCopiedUrl(true);
      setTimeout(() => setCopiedUrl(false), 2000);
    });
  }

  function handleTogglePublic() {
    updatePublic.mutate({ public_ticket_enabled: !project!.public_ticket_enabled });
  }

  function handleSavePublicSettings(e: React.FormEvent) {
    e.preventDefault();
    updatePublic.mutate({
      public_ticket_title: publicForm.public_ticket_title || undefined,
      public_ticket_description: publicForm.public_ticket_description || undefined,
      public_ticket_success_message: publicForm.public_ticket_success_message || undefined,
    });
  }

  function startEditingPublic() {
    setPublicForm({
      public_ticket_title: project!.public_ticket_title ?? "",
      public_ticket_description: project!.public_ticket_description ?? "",
      public_ticket_success_message: project!.public_ticket_success_message ?? "",
    });
    setEditingPublic(true);
  }

  const inputCls = "w-full rounded-md border border-[var(--dp-hairline)] bg-[var(--dp-surface-2)] px-3 py-2 text-sm text-[var(--dp-ink)] placeholder:text-[var(--dp-ink-tertiary)] focus:border-[var(--dp-primary)] focus:outline-none";

  return (
    <div>
      <PageHeader title={project.name} description={project.description || undefined} />

      <div className="grid grid-cols-1 gap-6 lg:grid-cols-3">
        <div className="lg:col-span-2 space-y-4">
          <div className="rounded-lg border border-[var(--dp-hairline)] bg-[var(--dp-surface-1)] p-5">
            <h3 className="mb-3 text-sm font-medium text-[var(--dp-ink)]">Details</h3>
            <dl className="grid grid-cols-2 gap-3 text-sm">
              <div><dt className="text-[var(--dp-ink-subtle)]">Status</dt><dd className="mt-0.5 text-[var(--dp-ink)]">{PROJECT_STATUS_LABELS[project.status]}</dd></div>
              <div><dt className="text-[var(--dp-ink-subtle)]">Priority</dt><dd className="mt-0.5"><PriorityBadge priority={project.priority} /></dd></div>
              <div><dt className="text-[var(--dp-ink-subtle)]">Client</dt><dd className="mt-0.5 text-[var(--dp-ink)]">{project.client_name || "-"}</dd></div>
              <div><dt className="text-[var(--dp-ink-subtle)]">Created by</dt><dd className="mt-0.5 text-[var(--dp-ink)]">{project.creator_name}</dd></div>
              <div><dt className="text-[var(--dp-ink-subtle)]">Start Date</dt><dd className="mt-0.5 text-[var(--dp-ink)]">{formatDate(project.start_date)}</dd></div>
              <div><dt className="text-[var(--dp-ink-subtle)]">Deadline</dt><dd className="mt-0.5 text-[var(--dp-ink)]">{formatDate(project.deadline)}</dd></div>
            </dl>
          </div>

          {/* Public Ticket Submission Settings */}
          {canManage && (
            <div className="rounded-lg border border-[var(--dp-hairline)] bg-[var(--dp-surface-1)] p-5">
              <div className="flex items-center justify-between mb-3">
                <div>
                  <h3 className="text-sm font-medium text-[var(--dp-ink)]">Public Ticket Submission</h3>
                  <p className="text-xs text-[var(--dp-ink-subtle)]">Allow guests to submit tickets without logging in</p>
                </div>
                <button
                  onClick={handleTogglePublic}
                  disabled={updatePublic.isPending}
                  className={`relative inline-flex h-5 w-9 items-center rounded-full transition-colors disabled:opacity-50 ${
                    project.public_ticket_enabled ? "bg-[var(--dp-primary)]" : "bg-[var(--dp-surface-3)]"
                  }`}
                >
                  <span className={`inline-block h-3.5 w-3.5 transform rounded-full bg-white transition-transform ${project.public_ticket_enabled ? "translate-x-5" : "translate-x-1"}`} />
                </button>
              </div>

              {project.public_ticket_enabled && (
                <div className="space-y-3">
                  {/* Public URL */}
                  <div className="flex items-center gap-2">
                    <code className="flex-1 truncate rounded bg-[var(--dp-surface-2)] px-3 py-1.5 text-xs text-[var(--dp-ink-subtle)]">
                      {publicUrl}
                    </code>
                    <button
                      onClick={handleCopyUrl}
                      className="shrink-0 rounded-md border border-[var(--dp-hairline)] px-3 py-1.5 text-xs text-[var(--dp-ink-subtle)] hover:text-[var(--dp-ink)]"
                    >
                      {copiedUrl ? "Copied!" : "Copy URL"}
                    </button>
                  </div>

                  {/* Current settings */}
                  {!editingPublic ? (
                    <div className="space-y-1.5 text-sm">
                      {project.public_ticket_title && (
                        <p className="text-[var(--dp-ink-subtle)]">Title: <span className="text-[var(--dp-ink)]">{project.public_ticket_title}</span></p>
                      )}
                      {project.public_ticket_description && (
                        <p className="text-[var(--dp-ink-subtle)]">Description: <span className="text-[var(--dp-ink)]">{project.public_ticket_description}</span></p>
                      )}
                      {project.public_ticket_success_message && (
                        <p className="text-[var(--dp-ink-subtle)]">Success: <span className="text-[var(--dp-ink)]">{project.public_ticket_success_message}</span></p>
                      )}
                      <button onClick={startEditingPublic} className="mt-1 text-xs text-[var(--dp-primary)] hover:underline">
                        Edit settings
                      </button>
                    </div>
                  ) : (
                    <form onSubmit={handleSavePublicSettings} className="space-y-3 pt-1">
                      <div>
                        <label className="mb-1 block text-xs font-medium text-[var(--dp-ink-subtle)]">Form Title</label>
                        <input value={publicForm.public_ticket_title} onChange={(e) => setPublicForm((p) => ({ ...p, public_ticket_title: e.target.value }))} className={inputCls} placeholder="e.g. Report an issue" />
                      </div>
                      <div>
                        <label className="mb-1 block text-xs font-medium text-[var(--dp-ink-subtle)]">Form Description</label>
                        <textarea value={publicForm.public_ticket_description} onChange={(e) => setPublicForm((p) => ({ ...p, public_ticket_description: e.target.value }))} rows={2} className={inputCls} placeholder="Instructions shown above the form" />
                      </div>
                      <div>
                        <label className="mb-1 block text-xs font-medium text-[var(--dp-ink-subtle)]">Success Message</label>
                        <input value={publicForm.public_ticket_success_message} onChange={(e) => setPublicForm((p) => ({ ...p, public_ticket_success_message: e.target.value }))} className={inputCls} placeholder="e.g. Thank you! We'll be in touch soon." />
                      </div>
                      <div className="flex gap-2">
                        <button type="submit" disabled={updatePublic.isPending} className="rounded-md bg-[var(--dp-primary)] px-3 py-1.5 text-xs font-medium text-white hover:bg-[var(--dp-primary-hover)] disabled:opacity-50">
                          {updatePublic.isPending ? "Saving..." : "Save"}
                        </button>
                        <button type="button" onClick={() => setEditingPublic(false)} className="rounded-md px-3 py-1.5 text-xs text-[var(--dp-ink-subtle)] hover:text-[var(--dp-ink)]">Cancel</button>
                      </div>
                    </form>
                  )}
                </div>
              )}
            </div>
          )}
        </div>

        <div className="rounded-lg border border-[var(--dp-hairline)] bg-[var(--dp-surface-1)] p-5">
          <h3 className="mb-3 text-sm font-medium text-[var(--dp-ink)]">Team ({project.developers?.length || 0})</h3>
          {project.developers?.length ? (
            <ul className="space-y-2">
              {project.developers.map((dev) => (
                <li key={dev.id} className="flex items-center gap-2">
                  {dev.avatar_url ? (
                    <img src={dev.avatar_url} alt="" className="h-6 w-6 rounded-full" />
                  ) : (
                    <div className="flex h-6 w-6 items-center justify-center rounded-full bg-[var(--dp-surface-3)] text-xs text-[var(--dp-ink-subtle)]">
                      {dev.name[0]}
                    </div>
                  )}
                  <div>
                    <p className="text-sm text-[var(--dp-ink)]">{dev.name}</p>
                    <p className="text-xs text-[var(--dp-ink-tertiary)]">{dev.role_in_project}</p>
                  </div>
                </li>
              ))}
            </ul>
          ) : (
            <p className="text-sm text-[var(--dp-ink-subtle)]">No developers assigned</p>
          )}
        </div>
      </div>
    </div>
  );
}
