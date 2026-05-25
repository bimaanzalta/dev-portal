"use client";

// TODO: Replace this placeholder UI with final design from DESIGN.md.
import { useRef, useState } from "react";
import { useRouter } from "next/navigation";
import { PageHeader } from "@/components/shared/page-header";
import { TaskForm } from "@/components/tasks/task-form";
import { useCreateTask } from "@/features/tasks/hooks";
import type { CreateTaskInput } from "@/features/tasks/schemas";

function formatBytes(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}

export default function CreateTaskPage() {
  const router = useRouter();
  const fileRef = useRef<HTMLInputElement>(null);
  const [error, setError] = useState("");
  const [pendingFiles, setPendingFiles] = useState<File[]>([]);
  const [isDragging, setIsDragging] = useState(false);
  const mutation = useCreateTask();

  const addFiles = (files: FileList | File[]) => {
    const incoming = Array.from(files);
    setPendingFiles((prev) => {
      const existingNames = new Set(prev.map((f) => f.name));
      return [...prev, ...incoming.filter((f) => !existingNames.has(f.name))];
    });
    if (fileRef.current) fileRef.current.value = "";
  };

  const removeFile = (name: string) =>
    setPendingFiles((prev) => prev.filter((f) => f.name !== name));

  const handleSubmit = (data: CreateTaskInput) => {
    setError("");
    mutation.mutate({ data, files: pendingFiles }, {
      onSuccess: (task) => {
        router.push(`/tasks/${task.id}`);
      },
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
        <div className="rounded-lg border border-[var(--dp-hairline)] bg-[var(--dp-surface-1)] p-4 sm:p-6">
          <TaskForm
            onSubmit={handleSubmit}
            isLoading={mutation.isPending}
            error={error}
            submitLabel="Create Task"
          >
            {/* Attachment picker */}
            <div>
              <h3 className="mb-2 text-sm font-medium text-[var(--dp-ink)]">
                Attachments
                {pendingFiles.length > 0 && (
                  <span className="ml-1 text-[var(--dp-ink-subtle)]">({pendingFiles.length} queued)</span>
                )}
              </h3>

              <div
                role="button"
                tabIndex={0}
                onClick={() => fileRef.current?.click()}
                onKeyDown={(e) => e.key === "Enter" && fileRef.current?.click()}
                onDragOver={(e) => { e.preventDefault(); setIsDragging(true); }}
                onDragLeave={() => setIsDragging(false)}
                onDrop={(e) => { e.preventDefault(); setIsDragging(false); addFiles(e.dataTransfer.files); }}
                className={[
                  "flex cursor-pointer flex-col items-center justify-center gap-1.5 rounded-lg border-2 border-dashed px-4 py-5 text-center transition-colors",
                  isDragging
                    ? "border-[var(--dp-primary)] bg-[var(--dp-primary)]/5"
                    : "border-[var(--dp-hairline)] hover:border-[var(--dp-primary)] hover:bg-[var(--dp-surface-2)]",
                ].join(" ")}
              >
                <svg className="h-5 w-5 text-[var(--dp-ink-tertiary)]" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={1.5}>
                  <path strokeLinecap="round" strokeLinejoin="round" d="M3 16.5v2.25A2.25 2.25 0 005.25 21h13.5A2.25 2.25 0 0021 18.75V16.5m-13.5-9L12 3m0 0l4.5 4.5M12 3v13.5" />
                </svg>
                <p className="text-xs text-[var(--dp-ink-subtle)]">
                  <span className="font-medium text-[var(--dp-primary)]">Click to select files</span> or drag and drop
                </p>
              </div>
              <input
                ref={fileRef}
                type="file"
                multiple
                className="hidden"
                onChange={(e) => e.target.files && addFiles(e.target.files)}
              />

              {pendingFiles.length > 0 && (
                <ul className="mt-2 space-y-1.5">
                  {pendingFiles.map((f) => (
                    <li
                      key={f.name}
                      className="flex items-center justify-between gap-3 rounded-md border border-[var(--dp-hairline)] bg-[var(--dp-surface-2)] px-3 py-2"
                    >
                      <div className="min-w-0">
                        <p className="truncate text-sm text-[var(--dp-ink)]">{f.name}</p>
                        <p className="text-xs text-[var(--dp-ink-tertiary)]">{formatBytes(f.size)}</p>
                      </div>
                      <button
                        type="button"
                        onClick={() => removeFile(f.name)}
                        className="shrink-0 text-xs text-[var(--dp-ink-subtle)] hover:text-dp-error"
                      >
                        Remove
                      </button>
                    </li>
                  ))}
                </ul>
              )}
            </div>
          </TaskForm>
        </div>
      </div>
    </div>
  );
}
