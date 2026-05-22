"use client";

// TODO: Replace this placeholder UI with final design from DESIGN.md.
import { useState, useMemo } from "react";
import Link from "next/link";
import { Plus } from "lucide-react";
import { PageHeader } from "@/components/shared/page-header";
import { TaskTable } from "@/components/tasks/task-table";
import { TaskFilters } from "@/components/tasks/task-filters";
import { useTasks } from "@/features/tasks/hooks";
import { useAuth } from "@/lib/auth";
import { canAssignTickets } from "@/lib/permissions";
import type { TaskFilters as Filters } from "@/features/tasks/api";

export default function TasksPage() {
  const { user } = useAuth();
  const [filters, setFilters] = useState<Filters & { search?: string }>({});
  const canManage = canAssignTickets(user?.role_slug);

  const { data: tasks = [], isLoading, refetch } = useTasks({
    status: filters.status,
    priority: filters.priority,
    project_id: filters.project_id,
  });

  // Client-side search filter (title / owner / project)
  const filtered = useMemo(() => {
    const q = filters.search?.toLowerCase() ?? "";
    if (!q) return tasks;
    return tasks.filter(
      (t) =>
        t.title.toLowerCase().includes(q) ||
        t.owner_name?.toLowerCase().includes(q) ||
        t.project_name?.toLowerCase().includes(q)
    );
  }, [tasks, filters.search]);

  return (
    <div className="space-y-5">
      <PageHeader
        title="Developer Tasks"
        description="Track and manage internal developer tasks"
        action={
          canManage ? (
            <Link
              href="/tasks/create"
              className="flex items-center gap-1.5 rounded-md bg-[var(--dp-primary)] px-3 py-1.5 text-sm font-medium text-white hover:bg-[var(--dp-primary-hover)]"
            >
              <Plus className="h-4 w-4" /> New Task
            </Link>
          ) : null
        }
      />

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
