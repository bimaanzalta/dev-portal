"use client";

import { FileText, Download, Trash2 } from "lucide-react";
import api from "@/lib/api";
import type { TicketAttachment } from "@/types";

interface Props {
  attachment: TicketAttachment;
  canDelete?: boolean;
  onDeleted?: () => void;
}

function formatBytes(bytes: number) {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}

export function AttachmentItem({ attachment, canDelete, onDeleted }: Props) {
  async function handleDownload() {
    try {
      const res = await api.get(`/attachments/${attachment.id}/download`, {
        responseType: "blob",
      });
      const url = URL.createObjectURL(res.data);
      const a = document.createElement("a");
      a.href = url;
      a.download = attachment.original_name;
      a.click();
      URL.revokeObjectURL(url);
    } catch {
      alert("Failed to download file");
    }
  }

  async function handleDelete() {
    if (!confirm(`Delete "${attachment.original_name}"?`)) return;
    try {
      await api.delete(`/tickets/${attachment.ticket_id}/attachments/${attachment.id}`);
      onDeleted?.();
    } catch {
      alert("Failed to delete attachment");
    }
  }

  return (
    <div className="flex items-center justify-between rounded-md border border-[var(--dp-hairline)] bg-[var(--dp-surface-2)] px-3 py-2">
      <div className="flex items-center gap-2 min-w-0">
        <FileText className="h-4 w-4 shrink-0 text-[var(--dp-ink-muted)]" />
        <div className="min-w-0">
          <p className="truncate text-sm font-medium text-[var(--dp-ink)]">{attachment.original_name}</p>
          <p className="text-xs text-[var(--dp-ink-tertiary)]">
            {formatBytes(attachment.file_size)} · {attachment.uploader_name} ·{" "}
            {new Date(attachment.created_at).toLocaleDateString()}
          </p>
        </div>
      </div>
      <div className="ml-3 flex shrink-0 items-center gap-1">
        <button
          onClick={handleDownload}
          className="rounded p-1 text-[var(--dp-ink-tertiary)] hover:bg-[var(--dp-surface-1)] hover:text-[var(--dp-primary)]"
          title="Download"
        >
          <Download className="h-3.5 w-3.5" />
        </button>
        {canDelete && (
          <button
            onClick={handleDelete}
            className="rounded p-1 text-[var(--dp-ink-tertiary)] hover:bg-[var(--dp-surface-1)] hover:text-dp-error"
            title="Delete"
          >
            <Trash2 className="h-3.5 w-3.5" />
          </button>
        )}
      </div>
    </div>
  );
}
