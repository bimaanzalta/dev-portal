"use client";

import { useState } from "react";
import Link from "next/link";
import { useQuery } from "@tanstack/react-query";
import api from "@/lib/api";
import { PageHeader } from "@/components/shared/page-header";
import { PriorityBadge } from "@/components/shared/priority-badge";
import { EmptyState } from "@/components/shared/empty-state";
import { useAuth } from "@/lib/auth";
import { canManageProjects } from "@/lib/permissions";
import { PROJECT_STATUS_LABELS, type ProjectStatus } from "@/lib/constants";
import type { Project } from "@/types";
import { Plus, FolderKanban } from "lucide-react";

export default function ProjectsPage() {
  const { user } = useAuth();
  const [statusFilter, setStatusFilter] = useState("");

  const { data: projects } = useQuery({
    queryKey: ["projects", statusFilter],
    queryFn: async () => {
      const params = statusFilter ? `?status=${statusFilter}` : "";
      const res = await api.get(`/projects${params}`);
      return res.data.data as Project[];
    },
  });

  return (
    <div>
      <PageHeader
        title="Projects"
        description="Manage active development and maintenance projects"
        action={
          canManageProjects(user?.role_slug) ? (
            <Link
              href="/projects/create"
              className="inline-flex items-center gap-1.5 rounded-md bg-[var(--dp-primary)] px-3 py-2 text-sm font-medium text-white hover:bg-[var(--dp-primary-hover)]"
            >
              <Plus className="h-3.5 w-3.5" /> New Project
            </Link>
          ) : undefined
        }
      />

      {/* Status filter — wraps on mobile */}
      <div className="mb-4 flex flex-wrap gap-2">
        <button
          onClick={() => setStatusFilter("")}
          className={`rounded-full px-3 py-1.5 text-xs font-medium transition-colors ${!statusFilter ? "bg-[var(--dp-primary)] text-white" : "bg-[var(--dp-surface-2)] text-[var(--dp-ink-subtle)] hover:text-[var(--dp-ink)]"}`}
        >
          All
        </button>
        {(["develop", "maintain", "on_hold", "completed", "archived"] as ProjectStatus[]).map((s) => (
          <button
            key={s}
            onClick={() => setStatusFilter(s)}
            className={`rounded-full px-3 py-1.5 text-xs font-medium transition-colors ${statusFilter === s ? "bg-[var(--dp-primary)] text-white" : "bg-[var(--dp-surface-2)] text-[var(--dp-ink-subtle)] hover:text-[var(--dp-ink)]"}`}
          >
            {PROJECT_STATUS_LABELS[s]}
          </button>
        ))}
      </div>

      {!projects?.length ? (
        <EmptyState title="No projects found" icon={<FolderKanban className="h-8 w-8" />} />
      ) : (
        <>
          {/* Mobile card list */}
          <div className="block sm:hidden space-y-2">
            {projects.map((project) => (
              <div
                key={project.id}
                className="rounded-lg border border-[var(--dp-hairline)] bg-[var(--dp-surface-1)] p-4"
              >
                <div className="flex items-start justify-between gap-2">
                  <div className="min-w-0">
                    <Link
                      href={`/projects/${project.slug}`}
                      className="font-medium text-[var(--dp-ink)] hover:text-[var(--dp-primary)]"
                    >
                      {project.name}
                    </Link>
                    {project.client_name && (
                      <p className="mt-0.5 text-xs text-[var(--dp-ink-tertiary)]">{project.client_name}</p>
                    )}
                  </div>
                  <PriorityBadge priority={project.priority} />
                </div>
                <div className="mt-2">
                  <span className="rounded-full bg-[var(--dp-surface-2)] px-2 py-0.5 text-xs text-[var(--dp-ink-muted)]">
                    {PROJECT_STATUS_LABELS[project.status]}
                  </span>
                </div>
              </div>
            ))}
          </div>

          {/* Desktop table */}
          <div className="hidden sm:block overflow-hidden rounded-lg border border-[var(--dp-hairline)]">
            <div className="overflow-x-auto">
              <table className="w-full text-sm">
                <thead className="bg-[var(--dp-surface-1)]">
                  <tr className="border-b border-[var(--dp-hairline)]">
                    <th className="px-4 py-3 text-left text-xs font-medium text-[var(--dp-ink-subtle)]">Name</th>
                    <th className="px-4 py-3 text-left text-xs font-medium text-[var(--dp-ink-subtle)]">Status</th>
                    <th className="px-4 py-3 text-left text-xs font-medium text-[var(--dp-ink-subtle)]">Priority</th>
                    <th className="px-4 py-3 text-left text-xs font-medium text-[var(--dp-ink-subtle)]">Client</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-[var(--dp-hairline)]">
                  {projects.map((project) => (
                    <tr key={project.id} className="bg-[var(--dp-surface-1)] hover:bg-[var(--dp-surface-2)] transition-colors">
                      <td className="px-4 py-3">
                        <Link href={`/projects/${project.slug}`} className="font-medium text-[var(--dp-ink)] hover:text-[var(--dp-primary)]">
                          {project.name}
                        </Link>
                      </td>
                      <td className="px-4 py-3">
                        <span className="rounded-full bg-[var(--dp-surface-2)] px-2 py-0.5 text-xs text-[var(--dp-ink-muted)]">
                          {PROJECT_STATUS_LABELS[project.status]}
                        </span>
                      </td>
                      <td className="px-4 py-3"><PriorityBadge priority={project.priority} /></td>
                      <td className="px-4 py-3 text-[var(--dp-ink-subtle)]">{project.client_name || "-"}</td>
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
