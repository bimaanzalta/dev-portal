"use client";

// TODO: Replace this placeholder UI with final design from DESIGN.md.
import Link from "next/link";
import { AlertCircle } from "lucide-react";
import { TaskStatusBadge } from "./task-status-badge";
import { TaskPriorityBadge } from "./task-priority-badge";
import { TaskActionMenu } from "./task-action-menu";
import type { Task } from "@/features/tasks/types";
import type { RoleSlug } from "@/lib/constants";

interface Props {
  tasks: Task[];
  userRole?: RoleSlug;
  isLoading?: boolean;
  onDeleted?: () => void;
}

function formatDate(s?: string) {
  if (!s) return "—";
  return new Date(s).toLocaleDateString("en-CA");
}

export function TaskTable({ tasks, userRole, isLoading, onDeleted }: Props) {
  if (isLoading) {
    return (
      <div className="flex justify-center py-12">
        <div className="h-5 w-5 animate-spin rounded-full border-2 border-[var(--dp-primary)] border-t-transparent" />
      </div>
    );
  }

  if (tasks.length === 0) {
    return (
      <div className="rounded-lg border border-[var(--dp-hairline)] bg-[var(--dp-surface-1)] py-12 text-center">
        <p className="text-sm text-[var(--dp-ink-subtle)]">No tasks found.</p>
      </div>
    );
  }

  return (
    <>
      {/* Mobile card list */}
      <div className="block sm:hidden space-y-2">
        {tasks.map((task) => (
          <div
            key={task.id}
            className="rounded-lg border border-[var(--dp-hairline)] bg-[var(--dp-surface-1)] p-4"
          >
            <div className="flex items-start justify-between gap-2">
              <div className="flex-1 min-w-0">
                <div className="flex items-start gap-1.5 mb-2">
                  {task.is_overdue && (
                    <span title="Overdue" className="mt-0.5 shrink-0">
                      <AlertCircle className="h-3.5 w-3.5 text-dp-error" />
                    </span>
                  )}
                  <Link
                    href={`/tasks/${task.id}`}
                    className="font-medium text-[var(--dp-ink)] hover:text-[var(--dp-primary)] leading-snug"
                  >
                    {task.title}
                  </Link>
                </div>
                <div className="flex flex-wrap gap-1.5">
                  <TaskPriorityBadge priority={task.priority} size="sm" />
                  <TaskStatusBadge status={task.status} size="sm" />
                </div>
              </div>
              <TaskActionMenu task={task} userRole={userRole} onDeleted={onDeleted} />
            </div>
            <div className="mt-2 grid grid-cols-2 gap-x-4 gap-y-1 text-xs text-[var(--dp-ink-muted)]">
              {task.owner_name && (
                <div>
                  <span className="text-[var(--dp-ink-tertiary)]">Owner: </span>
                  {task.owner_name}
                </div>
              )}
              {task.project_name && (
                <div>
                  <span className="text-[var(--dp-ink-tertiary)]">Project: </span>
                  {task.project_name}
                </div>
              )}
              {task.end_date && (
                <div>
                  <span className="text-[var(--dp-ink-tertiary)]">Due: </span>
                  <span className={task.is_overdue ? "text-dp-error font-medium" : ""}>
                    {formatDate(task.end_date)}
                  </span>
                </div>
              )}
            </div>
          </div>
        ))}
      </div>

      {/* Desktop table */}
      <div className="hidden sm:block overflow-x-auto rounded-lg border border-[var(--dp-hairline)]">
        <table className="w-full min-w-[800px] text-sm">
          <thead>
            <tr className="border-b border-[var(--dp-hairline)] bg-[var(--dp-surface-2)]">
              {["Task", "Priority", "Owner", "Project", "Status", "Start", "Due", "Completed", ""].map((h) => (
                <th
                  key={h}
                  className="px-3 py-2.5 text-left text-xs font-medium uppercase tracking-wider text-[var(--dp-ink-tertiary)]"
                >
                  {h}
                </th>
              ))}
            </tr>
          </thead>
          <tbody className="divide-y divide-[var(--dp-hairline)] bg-[var(--dp-surface-1)]">
            {tasks.map((task) => (
              <tr key={task.id} className="hover:bg-[var(--dp-surface-2)] transition-colors">
                <td className="max-w-xs px-3 py-2.5">
                  <div className="flex items-center gap-1.5">
                    {task.is_overdue && (
                      <span title="Overdue">
                        <AlertCircle className="h-3.5 w-3.5 shrink-0 text-dp-error" />
                      </span>
                    )}
                    <Link
                      href={`/tasks/${task.id}`}
                      className="line-clamp-2 font-medium text-[var(--dp-ink)] hover:text-[var(--dp-primary)]"
                    >
                      {task.title}
                    </Link>
                  </div>
                </td>
                <td className="px-3 py-2.5">
                  <TaskPriorityBadge priority={task.priority} size="sm" />
                </td>
                <td className="px-3 py-2.5 text-[var(--dp-ink-muted)]">
                  {task.owner_name ?? <span className="text-[var(--dp-ink-subtle)]">Unassigned</span>}
                </td>
                <td className="px-3 py-2.5 text-[var(--dp-ink-muted)]">
                  {task.project_name ?? "—"}
                </td>
                <td className="px-3 py-2.5">
                  <TaskStatusBadge status={task.status} size="sm" />
                </td>
                <td className="px-3 py-2.5 font-mono text-xs text-[var(--dp-ink-muted)]">
                  {formatDate(task.start_date)}
                </td>
                <td className="px-3 py-2.5 font-mono text-xs text-[var(--dp-ink-muted)]">
                  <span className={task.is_overdue ? "text-dp-error font-medium" : ""}>
                    {formatDate(task.end_date)}
                  </span>
                </td>
                <td className="px-3 py-2.5 font-mono text-xs text-[var(--dp-ink-muted)]">
                  {formatDate(task.completed_date)}
                </td>
                <td className="px-3 py-2.5">
                  <TaskActionMenu task={task} userRole={userRole} onDeleted={onDeleted} />
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </>
  );
}
