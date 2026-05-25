"use client";

// TODO: Replace this placeholder UI with final design from DESIGN.md.
import { useRef, useState } from "react";
import { useTaskAttachments, useUploadTaskAttachment, useDeleteTaskAttachment } from "@/features/tasks/hooks";
import { taskAttachmentDownloadUrl } from "@/features/tasks/api";

function formatBytes(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}

interface Props {
  taskId: number;
  canDelete?: boolean;
  currentUserId?: number;
}

export function TaskAttachmentPanel({ taskId, canDelete, currentUserId }: Props) {
  const fileRef = useRef<HTMLInputElement>(null);
  const [isDragging, setIsDragging] = useState(false);
  const [uploadErrors, setUploadErrors] = useState<string[]>([]);
  const [uploadingCount, setUploadingCount] = useState(0);
  const [deletingId, setDeletingId] = useState<number | null>(null);

  const { data: attachments = [], isLoading } = useTaskAttachments(taskId);
  const uploadMutation = useUploadTaskAttachment(taskId);
  const deleteMutation = useDeleteTaskAttachment(taskId);

  const uploadFiles = (files: FileList | File[]) => {
    const list = Array.from(files);
    if (list.length === 0) return;
    setUploadErrors([]);
    setUploadingCount((n) => n + list.length);

    list.forEach((file) => {
      uploadMutation.mutate(file, {
        onError: (err: unknown) => {
          const msg =
            (err as { response?: { data?: { message?: string } } })?.response?.data?.message ||
            `Failed to upload "${file.name}"`;
          setUploadErrors((prev) => [...prev, msg]);
        },
        onSettled: () => setUploadingCount((n) => Math.max(0, n - 1)),
      });
    });

    if (fileRef.current) fileRef.current.value = "";
  };

  const handleFileChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    if (e.target.files) uploadFiles(e.target.files);
  };

  const handleDrop = (e: React.DragEvent) => {
    e.preventDefault();
    setIsDragging(false);
    if (e.dataTransfer.files) uploadFiles(e.dataTransfer.files);
  };

  const handleDelete = (attachmentId: number) => {
    setDeletingId(attachmentId);
    deleteMutation.mutate(attachmentId, {
      onSettled: () => setDeletingId(null),
    });
  };

  const isUploading = uploadingCount > 0;

  return (
    <div className="rounded-lg border border-[var(--dp-hairline)] bg-[var(--dp-surface-1)] p-5">
      <h3 className="mb-3 text-sm font-medium text-[var(--dp-ink)]">
        Attachments{attachments.length > 0 && (
          <span className="ml-1 text-[var(--dp-ink-subtle)]">({attachments.length})</span>
        )}
      </h3>

      {/* Drop zone */}
      <div
        role="button"
        tabIndex={0}
        onClick={() => fileRef.current?.click()}
        onKeyDown={(e) => e.key === "Enter" && fileRef.current?.click()}
        onDragOver={(e) => { e.preventDefault(); setIsDragging(true); }}
        onDragLeave={() => setIsDragging(false)}
        onDrop={handleDrop}
        className={[
          "mb-4 flex cursor-pointer flex-col items-center justify-center gap-1.5 rounded-lg border-2 border-dashed px-4 py-6 text-center transition-colors",
          isDragging
            ? "border-[var(--dp-primary)] bg-[var(--dp-primary)]/5"
            : "border-[var(--dp-hairline)] hover:border-[var(--dp-primary)] hover:bg-[var(--dp-surface-2)]",
        ].join(" ")}
      >
        {isUploading ? (
          <>
            <div className="h-5 w-5 animate-spin rounded-full border-2 border-[var(--dp-primary)] border-t-transparent" />
            <p className="text-xs text-[var(--dp-ink-subtle)]">
              Uploading {uploadingCount} file{uploadingCount > 1 ? "s" : ""}…
            </p>
          </>
        ) : (
          <>
            <svg className="h-6 w-6 text-[var(--dp-ink-tertiary)]" fill="none" viewBox="0 0 24 24" stroke="currentColor" strokeWidth={1.5}>
              <path strokeLinecap="round" strokeLinejoin="round" d="M3 16.5v2.25A2.25 2.25 0 005.25 21h13.5A2.25 2.25 0 0021 18.75V16.5m-13.5-9L12 3m0 0l4.5 4.5M12 3v13.5" />
            </svg>
            <p className="text-xs text-[var(--dp-ink-subtle)]">
              <span className="font-medium text-[var(--dp-primary)]">Click to upload</span> or drag and drop
            </p>
            <p className="text-xs text-[var(--dp-ink-tertiary)]">Any file type supported</p>
          </>
        )}
      </div>
      <input
        ref={fileRef}
        type="file"
        multiple
        className="hidden"
        onChange={handleFileChange}
      />

      {uploadErrors.length > 0 && (
        <ul className="mb-3 space-y-1">
          {uploadErrors.map((msg, i) => (
            <li key={i} className="text-xs text-dp-error">{msg}</li>
          ))}
        </ul>
      )}

      {/* File list */}
      {isLoading ? (
        <p className="text-xs text-[var(--dp-ink-subtle)]">Loading…</p>
      ) : attachments.length === 0 ? (
        <p className="text-xs text-[var(--dp-ink-tertiary)]">No attachments yet.</p>
      ) : (
        <ul className="space-y-1.5">
          {attachments.map((a) => {
            const canDel = canDelete || a.uploader_id === currentUserId;
            return (
              <li
                key={a.id}
                className="flex items-center justify-between gap-3 rounded-md border border-[var(--dp-hairline)] bg-[var(--dp-surface-2)] px-3 py-2"
              >
                <div className="min-w-0 flex-1">
                  <a
                    href={taskAttachmentDownloadUrl(taskId, a.id)}
                    className="block truncate text-sm text-[var(--dp-primary)] hover:underline"
                    title={a.original_name}
                  >
                    {a.original_name}
                  </a>
                  <p className="mt-0.5 text-xs text-[var(--dp-ink-tertiary)]">
                    {formatBytes(a.file_size)} &middot; {a.uploader_name} &middot; {a.created_at.slice(0, 10)}
                  </p>
                </div>
                {canDel && (
                  <button
                    type="button"
                    onClick={() => handleDelete(a.id)}
                    disabled={deletingId === a.id}
                    className="shrink-0 text-xs text-[var(--dp-ink-subtle)] hover:text-dp-error disabled:opacity-50"
                  >
                    {deletingId === a.id ? "…" : "Delete"}
                  </button>
                )}
              </li>
            );
          })}
        </ul>
      )}
    </div>
  );
}
