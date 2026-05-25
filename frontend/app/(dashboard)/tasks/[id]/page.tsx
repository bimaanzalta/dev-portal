"use client";

// TODO: Replace this placeholder UI with final design from DESIGN.md.
import { use, useState } from "react";
import { useRouter, useSearchParams } from "next/navigation";
import { PageHeader } from "@/components/shared/page-header";
import { TaskDetailCard } from "@/components/tasks/task-detail-card";
import { TaskForm } from "@/components/tasks/task-form";
import { useTask, useUpdateTask } from "@/features/tasks/hooks";
import { useAuth } from "@/lib/auth";
import { canAssignTickets } from "@/lib/permissions";
import type { CreateTaskInput } from "@/features/tasks/schemas";

export default function TaskDetailPage({ params }: { params: Promise<{ id: string }> }) {
  const { id } = use(params);
  const taskId = parseInt(id, 10);
  const router = useRouter();
  const searchParams = useSearchParams();
  const { user } = useAuth();
  const [editError, setEditError] = useState("");

  const isEditMode = searchParams.get("edit") === "1";
  const canManage = canAssignTickets(user?.role_slug);

  const { data: task, isLoading, refetch } = useTask(taskId);
  const updateMutation = useUpdateTask(taskId);

  const handleUpdate = (data: CreateTaskInput) => {
    setEditError("");
    updateMutation.mutate(data, {
      onSuccess: () => router.push(`/tasks/${taskId}`),
      onError: (err: unknown) => {
        setEditError(
          (err as { response?: { data?: { message?: string } } })?.response?.data?.message ||
            "Failed to update task"
        );
      },
    });
  };

  if (isLoading) {
    return (
      <div className="flex justify-center py-12">
        <div className="h-5 w-5 animate-spin rounded-full border-2 border-[var(--dp-primary)] border-t-transparent" />
      </div>
    );
  }

  if (!task) {
    return (
      <div className="py-12 text-center">
        <p className="text-sm text-[var(--dp-ink-subtle)]">Task not found.</p>
      </div>
    );
  }

  return (
    <div className="space-y-5">
      <PageHeader
        title={isEditMode ? "Edit Task" : task.title}
        description={isEditMode ? `Editing task #${task.id}` : `Task #${task.id}`}
        action={
          <div className="flex gap-2">
            {canManage && !isEditMode && (
              <button
                onClick={() => router.push(`/tasks/${taskId}?edit=1`)}
                className="rounded-md border border-[var(--dp-hairline)] px-3 py-1.5 text-sm text-[var(--dp-ink-subtle)] hover:bg-[var(--dp-surface-2)]"
              >
                Edit
              </button>
            )}
            <button
              onClick={() => isEditMode ? router.push(`/tasks/${taskId}`) : router.push("/tasks")}
              className="rounded-md border border-[var(--dp-hairline)] px-3 py-1.5 text-sm text-[var(--dp-ink-subtle)] hover:bg-[var(--dp-surface-2)]"
            >
              {isEditMode ? "Cancel" : "← Back"}
            </button>
          </div>
        }
      />

      {isEditMode ? (
        <div className="max-w-2xl">
          <div className="rounded-lg border border-[var(--dp-hairline)] bg-[var(--dp-surface-1)] p-4 sm:p-6">
            <TaskForm
              defaultValues={{
                title: task.title,
                description: task.description,
                priority: task.priority,
                status: task.status,
                project_id: task.project_id,
                owner_id: task.owner_id,
                start_date: task.start_date,
                end_date: task.end_date,
                notes: task.notes ?? undefined,
                discord_thread_url: task.discord_thread_url ?? undefined,
                source: task.source ?? undefined,
              }}
              onSubmit={handleUpdate}
              isLoading={updateMutation.isPending}
              error={editError}
              submitLabel="Save Changes"
            />
          </div>
        </div>
      ) : (
        <TaskDetailCard
          task={task}
          canManage={canManage}
          onStatusChange={refetch}
        />
      )}
    </div>
  );
}
