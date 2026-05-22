"use client";

// TODO: Replace this placeholder UI with final design from DESIGN.md.
import { useState, useMemo } from "react";
import { PageHeader } from "@/components/shared/page-header";
import { TaskTable } from "@/components/tasks/task-table";
import { TaskFilters } from "@/components/tasks/task-filters";
import { StatCard } from "@/components/shared/stat-card";
import { useMyTasks, useMyTaskSummary } from "@/features/tasks/hooks";
import { useAuth } from "@/lib/auth";
import { CheckCircle2, ListTodo, AlertTriangle, Ban } from "lucide-react";
import type { TaskFilters as Filters } from "@/features/tasks/api";

export default function MyTasksPage() {
  const { user } = useAuth();
  const [filters, setFilters] = useState<Filters & { search?: string }>({});

  const { data: tasks = [], isLoading, refetch } = useMyTasks({
    status: filters.status,
    priority: filters.priority,
  });

  const { data: summary } = useMyTaskSummary();

  const filtered = useMemo(() => {
    const q = filters.search?.toLowerCase() ?? "";
    if (!q) return tasks;
    return tasks.filter(
      (t) =>
        t.title.toLowerCase().includes(q) ||
        t.project_name?.toLowerCase().includes(q)
    );
  }, [tasks, filters.search]);

  return (
    <div className="space-y-5">
      <PageHeader
        title="My Tasks"
        description={`Tasks assigned to ${user?.name ?? "you"}`}
      />

      {/* Summary stats */}
      <div className="grid grid-cols-2 gap-3 sm:grid-cols-4">
        <StatCard
          label="Open Tasks"
          value={summary?.open_tasks ?? 0}
          icon={<ListTodo className="h-4 w-4" />}
        />
        <StatCard
          label="Overdue"
          value={summary?.overdue_tasks ?? 0}
          icon={<AlertTriangle className="h-4 w-4" />}
          variant="error"
        />
        <StatCard
          label="Completed This Week"
          value={summary?.completed_this_week ?? 0}
          icon={<CheckCircle2 className="h-4 w-4" />}
          variant="success"
        />
        <StatCard
          label="Blocked"
          value={summary?.blocked_tasks ?? 0}
          icon={<Ban className="h-4 w-4" />}
          variant="warning"
        />
      </div>

      <TaskFilters filters={filters} onChange={setFilters} />

      <TaskTable
        tasks={filtered}
        userRole={user?.role_slug}
        isLoading={isLoading}
        onDeleted={refetch}
      />
    </div>
  );
}
