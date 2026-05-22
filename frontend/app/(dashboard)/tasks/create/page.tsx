"use client";

// TODO: Replace this placeholder UI with final design from DESIGN.md.
import { useState } from "react";
import { useRouter } from "next/navigation";
import { PageHeader } from "@/components/shared/page-header";
import { TaskForm } from "@/components/tasks/task-form";
import { useCreateTask } from "@/features/tasks/hooks";
import type { CreateTaskInput } from "@/features/tasks/schemas";

export default function CreateTaskPage() {
  const router = useRouter();
  const [error, setError] = useState("");
  const mutation = useCreateTask();

  const handleSubmit = (data: CreateTaskInput) => {
    setError("");
    mutation.mutate(data, {
      onSuccess: (task) => router.push(`/tasks/${task.id}`),
      onError: (err: unknown) => {
        setError(
          (err as { response?: { data?: { message?: string } } })?.response?.data?.message ||
            "Failed to create task"
        );
      },
    });
  };

  return (
    <div className="space-y-6">
      <PageHeader
        title="New Task"
        description="Create a new developer task"
        action={
          <button
            onClick={() => router.back()}
            className="rounded-md border border-[var(--dp-hairline)] px-3 py-1.5 text-sm text-[var(--dp-ink-subtle)] hover:bg-[var(--dp-surface-2)]"
          >
            ← Back
          </button>
        }
      />
      <div className="max-w-2xl">
        <div className="rounded-lg border border-[var(--dp-hairline)] bg-[var(--dp-surface-1)] p-6">
          <TaskForm
            onSubmit={handleSubmit}
            isLoading={mutation.isPending}
            error={error}
            submitLabel="Create Task"
          />
        </div>
      </div>
    </div>
  );
}
