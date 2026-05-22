"use client";

// TODO: Replace this placeholder UI with final design from DESIGN.md.
import { useQuery } from "@tanstack/react-query";
import api from "@/lib/api";
import { PageHeader } from "@/components/shared/page-header";
import { StatCard } from "@/components/shared/stat-card";
import { useTaskSummary } from "@/features/tasks/hooks";
import { useAuth } from "@/lib/auth";
import { canViewWorkload } from "@/lib/permissions";
import type { DashboardData } from "@/types";
import {
  FolderKanban,
  Ticket,
  AlertTriangle,
  Clock,
  UserX,
  Flame,
  Ban,
  CalendarClock,
  ClipboardList,
  CheckCircle2,
} from "lucide-react";

export default function DashboardPage() {
  const { user } = useAuth();
  const canViewTasks = canViewWorkload(user?.role_slug);

  const { data } = useQuery({
    queryKey: ["dashboard"],
    queryFn: async () => {
      const res = await api.get("/reports/dashboard");
      return res.data.data as DashboardData;
    },
  });

  const { data: taskSummary } = useTaskSummary();

  return (
    <div>
      <PageHeader title="Dashboard" description="Overview of projects, tickets, and tasks" />

      {/* Ticket stats */}
      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <StatCard label="Develop Projects" value={data?.develop_projects ?? 0} icon={<FolderKanban className="h-4 w-4" />} />
        <StatCard label="Maintain Projects" value={data?.maintain_projects ?? 0} icon={<FolderKanban className="h-4 w-4" />} />
        <StatCard label="Active Tickets" value={data?.active_tickets ?? 0} icon={<Ticket className="h-4 w-4" />} />
        <StatCard label="New Tickets" value={data?.new_tickets ?? 0} icon={<Clock className="h-4 w-4" />} />
        <StatCard label="Unassigned" value={data?.unassigned_tickets ?? 0} icon={<UserX className="h-4 w-4" />} variant="warning" />
        <StatCard label="Urgent" value={data?.urgent_tickets ?? 0} icon={<Flame className="h-4 w-4" />} variant="error" />
        <StatCard label="Blocked" value={data?.blocked_tickets ?? 0} icon={<Ban className="h-4 w-4" />} variant="error" />
        <StatCard label="Overdue" value={data?.overdue_tickets ?? 0} icon={<CalendarClock className="h-4 w-4" />} variant="warning" />
      </div>

      {/* TODO: Replace placeholder charts with final design from DESIGN.md */}
      <div className="mt-8 grid grid-cols-1 gap-4 lg:grid-cols-2">
        <div className="rounded-lg border border-[var(--dp-hairline)] bg-[var(--dp-surface-1)] p-5">
          <h3 className="mb-3 text-sm font-medium text-[var(--dp-ink)]">Tickets by Status</h3>
          <div className="space-y-2">
            {data?.tickets_by_status &&
              Object.entries(data.tickets_by_status).map(([status, count]) => (
                <div key={status} className="flex items-center justify-between text-sm">
                  <span className="capitalize text-[var(--dp-ink-muted)]">{status.replace(/_/g, " ")}</span>
                  <span className="font-medium text-[var(--dp-ink)]">{count}</span>
                </div>
              ))}
          </div>
        </div>
        <div className="rounded-lg border border-[var(--dp-hairline)] bg-[var(--dp-surface-1)] p-5">
          <h3 className="mb-3 text-sm font-medium text-[var(--dp-ink)]">Tickets by Priority</h3>
          <div className="space-y-2">
            {data?.tickets_by_priority &&
              Object.entries(data.tickets_by_priority).map(([priority, count]) => (
                <div key={priority} className="flex items-center justify-between text-sm">
                  <span className="capitalize text-[var(--dp-ink-muted)]">{priority}</span>
                  <span className="font-medium text-[var(--dp-ink)]">{count}</span>
                </div>
              ))}
          </div>
        </div>
      </div>

      {/* Task summary (managers only) */}
      {canViewTasks && (
        <div className="mt-8">
          <h2 className="mb-4 text-sm font-semibold uppercase tracking-wider text-[var(--dp-ink-tertiary)]">
            Developer Tasks
          </h2>
          <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
            <StatCard
              label="Total Tasks"
              value={taskSummary?.total_tasks ?? 0}
              icon={<ClipboardList className="h-4 w-4" />}
            />
            <StatCard
              label="Open Tasks"
              value={taskSummary?.open_tasks ?? 0}
              icon={<Ticket className="h-4 w-4" />}
            />
            <StatCard
              label="Completed This Week"
              value={taskSummary?.completed_this_week ?? 0}
              icon={<CheckCircle2 className="h-4 w-4" />}
              variant="success"
            />
            <StatCard
              label="Overdue Tasks"
              value={taskSummary?.overdue_tasks ?? 0}
              icon={<AlertTriangle className="h-4 w-4" />}
              variant="error"
            />
          </div>

          <div className="mt-4 grid grid-cols-1 gap-4 lg:grid-cols-3">
            <div className="rounded-lg border border-[var(--dp-hairline)] bg-[var(--dp-surface-1)] p-5">
              <h3 className="mb-3 text-sm font-medium text-[var(--dp-ink)]">Tasks by Status</h3>
              <div className="space-y-2">
                {taskSummary?.tasks_by_status &&
                  Object.entries(taskSummary.tasks_by_status).map(([st, count]) => (
                    <div key={st} className="flex items-center justify-between text-sm">
                      <span className="capitalize text-[var(--dp-ink-muted)]">{st.replace(/_/g, " ")}</span>
                      <span className="font-medium text-[var(--dp-ink)]">{count}</span>
                    </div>
                  ))}
              </div>
            </div>
            <div className="rounded-lg border border-[var(--dp-hairline)] bg-[var(--dp-surface-1)] p-5">
              <h3 className="mb-3 text-sm font-medium text-[var(--dp-ink)]">Tasks by Priority</h3>
              <div className="space-y-2">
                {taskSummary?.tasks_by_priority &&
                  Object.entries(taskSummary.tasks_by_priority).map(([p, count]) => (
                    <div key={p} className="flex items-center justify-between text-sm">
                      <span className="font-mono text-[var(--dp-ink-muted)]">{p.toUpperCase()}</span>
                      <span className="font-medium text-[var(--dp-ink)]">{count}</span>
                    </div>
                  ))}
              </div>
            </div>
            <div className="rounded-lg border border-[var(--dp-hairline)] bg-[var(--dp-surface-1)] p-5">
              <h3 className="mb-3 text-sm font-medium text-[var(--dp-ink)]">Tasks per Developer</h3>
              <div className="space-y-2">
                {taskSummary?.tasks_per_developer?.map((row) => (
                  <div key={row.owner_id ?? "unassigned"} className="flex items-center justify-between text-sm">
                    <span className="text-[var(--dp-ink-muted)]">{row.owner_name}</span>
                    <span className="font-medium text-[var(--dp-ink)]">{row.count}</span>
                  </div>
                ))}
              </div>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
