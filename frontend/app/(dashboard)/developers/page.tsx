"use client";

import { useQuery } from "@tanstack/react-query";
import api from "@/lib/api";
import { PageHeader } from "@/components/shared/page-header";
import type { DeveloperWorkload } from "@/types";

export default function DevelopersPage() {
  const { data: developers } = useQuery({
    queryKey: ["developer-workload"],
    queryFn: async () => {
      const res = await api.get("/reports/developer-workload");
      return res.data.data as DeveloperWorkload[];
    },
  });

  return (
    <div>
      <PageHeader title="Developers" description="Developer workload overview" />
      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
        {developers?.map((dev) => (
          <div key={dev.developer_id} className="rounded-lg border border-[var(--dp-hairline)] bg-[var(--dp-surface-1)] p-4">
            <div className="mb-3 flex items-center gap-2">
              {dev.avatar_url ? (
                <img src={dev.avatar_url} alt="" className="h-8 w-8 rounded-full" />
              ) : (
                <div className="flex h-8 w-8 items-center justify-center rounded-full bg-[var(--dp-surface-3)] text-xs text-[var(--dp-ink-subtle)]">{dev.name[0]}</div>
              )}
              <span className="text-sm font-medium text-[var(--dp-ink)]">{dev.name}</span>
            </div>
            <div className="grid grid-cols-2 gap-2 text-xs">
              <div className="rounded bg-[var(--dp-surface-2)] p-2">
                <p className="text-[var(--dp-ink-tertiary)]">Active</p>
                <p className="mt-0.5 text-lg font-semibold text-[var(--dp-ink)]">{dev.active_tickets}</p>
              </div>
              <div className="rounded bg-[var(--dp-surface-2)] p-2">
                <p className="text-[var(--dp-ink-tertiary)]">In Progress</p>
                <p className="mt-0.5 text-lg font-semibold text-[var(--dp-ink)]">{dev.in_progress_count}</p>
              </div>
              <div className="rounded bg-[var(--dp-surface-2)] p-2">
                <p className="text-[var(--dp-ink-tertiary)]">Blocked</p>
                <p className="mt-0.5 text-lg font-semibold text-dp-error">{dev.blocked_count}</p>
              </div>
              <div className="rounded bg-[var(--dp-surface-2)] p-2">
                <p className="text-[var(--dp-ink-tertiary)]">Done (week)</p>
                <p className="mt-0.5 text-lg font-semibold text-dp-success">{dev.completed_this_week}</p>
              </div>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}
