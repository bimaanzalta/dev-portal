"use client";

import { useQuery } from "@tanstack/react-query";
import api from "@/lib/api";
import { PageHeader } from "@/components/shared/page-header";
import { formatMinutes } from "@/lib/utils";
import type { DeveloperPerformance } from "@/types";

export default function PerformancePage() {
  const { data: devPerf } = useQuery({
    queryKey: ["developer-performance"],
    queryFn: async () => {
      const res = await api.get("/reports/developer-performance");
      return res.data.data as DeveloperPerformance[];
    },
  });

  return (
    <div>
      <PageHeader title="Performance Report" description="Developer performance metrics (last 30 days)" />
      <div className="overflow-hidden rounded-lg border border-[var(--dp-hairline)]">
        <table className="w-full text-sm">
          <thead className="bg-[var(--dp-surface-1)]">
            <tr className="border-b border-[var(--dp-hairline)]">
              <th className="px-4 py-3 text-left text-xs font-medium text-[var(--dp-ink-subtle)]">Developer</th>
              <th className="px-4 py-3 text-center text-xs font-medium text-[var(--dp-ink-subtle)]">Assigned</th>
              <th className="px-4 py-3 text-center text-xs font-medium text-[var(--dp-ink-subtle)]">Completed</th>
              <th className="px-4 py-3 text-center text-xs font-medium text-[var(--dp-ink-subtle)]">Active</th>
              <th className="px-4 py-3 text-center text-xs font-medium text-[var(--dp-ink-subtle)]">Blocked</th>
              <th className="px-4 py-3 text-center text-xs font-medium text-[var(--dp-ink-subtle)]">Overdue</th>
              <th className="px-4 py-3 text-center text-xs font-medium text-[var(--dp-ink-subtle)]">Work Time</th>
              <th className="px-4 py-3 text-center text-xs font-medium text-[var(--dp-ink-subtle)]">Reopened</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-[var(--dp-hairline)]">
            {devPerf?.map((d) => (
              <tr key={d.developer_id} className="bg-[var(--dp-surface-1)]">
                <td className="px-4 py-3 font-medium text-[var(--dp-ink)]">{d.name}</td>
                <td className="px-4 py-3 text-center text-[var(--dp-ink-muted)]">{d.assigned_tickets}</td>
                <td className="px-4 py-3 text-center text-green-400">{d.completed_tickets}</td>
                <td className="px-4 py-3 text-center text-[var(--dp-ink-muted)]">{d.active_tickets}</td>
                <td className="px-4 py-3 text-center text-red-400">{d.blocked_tickets}</td>
                <td className="px-4 py-3 text-center text-orange-400">{d.overdue_tickets}</td>
                <td className="px-4 py-3 text-center font-mono text-xs text-[var(--dp-ink-muted)]">{formatMinutes(d.total_work_minutes)}</td>
                <td className="px-4 py-3 text-center text-[var(--dp-ink-subtle)]">{d.reopened_count}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
