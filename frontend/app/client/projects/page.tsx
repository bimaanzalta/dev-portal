"use client";

import { useQuery } from "@tanstack/react-query";
import Link from "next/link";
import api from "@/lib/api";
import { PageHeader } from "@/components/shared/page-header";
import { EmptyState } from "@/components/shared/empty-state";
import { ProjectStatusBadge } from "@/components/shared/project-status-badge";
import type { Project } from "@/types";
import { FolderKanban } from "lucide-react";

// TODO: Replace this placeholder UI with final design from DESIGN.md.

export default function ClientProjectsPage() {
  const { data: projects, isLoading } = useQuery<Project[]>({
    queryKey: ["client-projects"],
    queryFn: async () => {
      const res = await api.get("/projects/my");
      return res.data.data ?? [];
    },
  });

  return (
    <div className="space-y-6">
      <PageHeader title="My Projects" description="Projects you are assigned to" />

      {isLoading && (
        <div className="flex justify-center py-12">
          <div className="h-6 w-6 animate-spin rounded-full border-2 border-[var(--dp-primary)] border-t-transparent" />
        </div>
      )}

      {!isLoading && (!projects || projects.length === 0) && (
        <EmptyState
          icon={<FolderKanban className="h-8 w-8" />}
          title="No projects yet"
          description="You have not been assigned to any projects."
        />
      )}

      {projects && projects.length > 0 && (
        <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {projects.map((p) => (
            <div
              key={p.id}
              className="rounded-lg border border-[var(--dp-hairline)] bg-[var(--dp-surface-1)] p-4 space-y-2"
            >
              <div className="flex items-start justify-between gap-2">
                <h3 className="font-medium text-[var(--dp-ink)]">{p.name}</h3>
                <ProjectStatusBadge status={p.status} />
              </div>
              {p.description && (
                <p className="text-sm text-[var(--dp-ink-subtle)] line-clamp-2">{p.description}</p>
              )}
              <Link
                href={`/client/tickets?project_id=${p.id}`}
                className="inline-block text-xs text-[var(--dp-primary)] hover:underline"
              >
                View tickets →
              </Link>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
