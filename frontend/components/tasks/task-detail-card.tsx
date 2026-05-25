"use client";

// TODO: Replace this placeholder UI with final design from DESIGN.md.
import { TaskStatusBadge } from "./task-status-badge";
import { TaskPriorityBadge } from "./task-priority-badge";
import { TaskQuickStatusActions } from "./task-quick-status-actions";
import { TaskAttachmentPanel } from "./task-attachment-panel";
import { useAuth } from "@/lib/auth";
import type { Task } from "@/features/tasks/types";

interface Props {
  task: Task;
  canManage?: boolean;
  onStatusChange?: () => void;
}

function Row({ label, value }: { label: string; value: React.ReactNode }) {
  return (
    <div className="flex items-start justify-between py-2 border-b border-[var(--dp-hairline)] last:border-0">
      <dt className="shrink-0 text-sm text-[var(--dp-ink-subtle)] w-36">{label}</dt>
      <dd className="text-right text-sm text-[var(--dp-ink)]">{value ?? "—"}</dd>
    </div>
  );
}

export function TaskDetailCard({ task, canManage, onStatusChange }: Props) {
  const { user } = useAuth();
  return (
    <div className="space-y-5">
      {/* Header */}
      <div className="rounded-lg border border-[var(--dp-hairline)] bg-[var(--dp-surface-1)] p-5">
        <div className="mb-3 flex items-start justify-between gap-3">
          <h2 className="text-base font-semibold text-[var(--dp-ink)] leading-snug">{task.title}</h2>
          {task.is_overdue && (
            <span className="shrink-0 rounded-full bg-dp-tint-rose px-2 py-0.5 text-xs font-medium text-dp-error">
              Overdue
            </span>
          )}
        </div>
        <div className="flex flex-wrap gap-2">
          <TaskStatusBadge status={task.status} />
          <TaskPriorityBadge priority={task.priority} />
        </div>
      </div>

      {/* Quick actions */}
      <div className="rounded-lg border border-[var(--dp-hairline)] bg-[var(--dp-surface-1)] p-5">
        <h3 className="mb-3 text-sm font-medium text-[var(--dp-ink)]">Quick Actions</h3>
        <TaskQuickStatusActions task={task} onSuccess={onStatusChange} />
      </div>

      {/* Details */}
      <div className="rounded-lg border border-[var(--dp-hairline)] bg-[var(--dp-surface-1)] p-5">
        <h3 className="mb-2 text-sm font-medium text-[var(--dp-ink)]">Details</h3>
        <dl>
          <Row label="Owner" value={task.owner_name ?? "Unassigned"} />
          <Row label="Project" value={task.project_name} />
          <Row label="Created by" value={task.creator_name} />
          <Row label="Start Date" value={task.start_date} />
          <Row label="End Date" value={
            task.end_date ? (
              <span className={task.is_overdue ? "text-dp-error font-medium" : ""}>{task.end_date}</span>
            ) : null
          } />
          <Row label="Completed" value={task.completed_date} />
          <Row label="Source" value={task.source} />
          <Row label="Created" value={task.created_at?.slice(0, 10)} />
          <Row label="Updated" value={task.updated_at?.slice(0, 10)} />
        </dl>
      </div>

      {/* Description */}
      {task.description && (
        <div className="rounded-lg border border-[var(--dp-hairline)] bg-[var(--dp-surface-1)] p-5">
          <h3 className="mb-2 text-sm font-medium text-[var(--dp-ink)]">Description</h3>
          <p className="whitespace-pre-wrap text-sm text-[var(--dp-ink-muted)]">{task.description}</p>
        </div>
      )}

      {/* Notes */}
      {task.notes && (
        <div className="rounded-lg border border-[var(--dp-hairline)] bg-[var(--dp-surface-1)] p-5">
          <h3 className="mb-2 text-sm font-medium text-[var(--dp-ink)]">Notes</h3>
          <p className="whitespace-pre-wrap text-sm text-[var(--dp-ink-muted)]">{task.notes}</p>
        </div>
      )}

      {/* Discord */}
      {task.discord_thread_url && (
        <div className="rounded-lg border border-[var(--dp-hairline)] bg-[var(--dp-surface-1)] p-5">
          <h3 className="mb-2 text-sm font-medium text-[var(--dp-ink)]">Discord Thread</h3>
          <a
            href={task.discord_thread_url}
            target="_blank"
            rel="noopener noreferrer"
            className="break-all text-sm text-[var(--dp-primary)] hover:underline"
          >
            {task.discord_thread_url}
          </a>
        </div>
      )}

      {/* Attachments */}
      <TaskAttachmentPanel
        taskId={task.id}
        canDelete={canManage}
        currentUserId={user?.id}
      />
    </div>
  );
}
