"use client";

import { useRef } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { Paperclip, Upload } from "lucide-react";
import api from "@/lib/api";
import { AttachmentItem } from "./attachment-item";
import type { TicketAttachment } from "@/types";

interface Props {
  ticketId: number;
  canUpload?: boolean;
  canDelete?: boolean;
}

export function AttachmentList({ ticketId, canUpload, canDelete }: Props) {
  const qc = useQueryClient();
  const inputRef = useRef<HTMLInputElement>(null);

  const { data: attachments = [], isLoading } = useQuery<TicketAttachment[]>({
    queryKey: ["attachments", ticketId],
    queryFn: async () => {
      const res = await api.get(`/tickets/${ticketId}/attachments`);
      return res.data.data ?? [];
    },
  });

  async function handleUpload(files: FileList | null) {
    if (!files || files.length === 0) return;
    const file = files[0];
    const formData = new FormData();
    formData.append("file", file);
    try {
      await api.post(`/tickets/${ticketId}/attachments`, formData, {
        headers: { "Content-Type": "multipart/form-data" },
      });
      qc.invalidateQueries({ queryKey: ["attachments", ticketId] });
    } catch (err: unknown) {
      const msg = (err as { response?: { data?: { message?: string } } })?.response?.data?.message;
      alert(msg || "Failed to upload file");
    }
  }

  return (
    <div>
      <div className="mb-2 flex items-center justify-between">
        <h3 className="flex items-center gap-1.5 text-sm font-medium text-[var(--dp-ink)]">
          <Paperclip className="h-3.5 w-3.5" />
          Attachments {attachments.length > 0 && <span className="text-[var(--dp-ink-tertiary)]">({attachments.length})</span>}
        </h3>
        {canUpload && (
          <>
            <button
              onClick={() => inputRef.current?.click()}
              className="flex items-center gap-1 rounded-md border border-[var(--dp-hairline)] px-2 py-1 text-xs text-[var(--dp-ink-muted)] hover:text-[var(--dp-ink)] hover:border-[var(--dp-primary)]"
            >
              <Upload className="h-3 w-3" />
              Upload
            </button>
            <input
              ref={inputRef}
              type="file"
              className="hidden"
              onChange={(e) => handleUpload(e.target.files)}
            />
          </>
        )}
      </div>

      {isLoading && (
        <div className="flex justify-center py-4">
          <div className="h-4 w-4 animate-spin rounded-full border-2 border-[var(--dp-primary)] border-t-transparent" />
        </div>
      )}

      {!isLoading && attachments.length === 0 && (
        <p className="text-xs text-[var(--dp-ink-tertiary)]">No attachments yet.</p>
      )}

      <div className="space-y-1.5">
        {attachments.map((att) => (
          <AttachmentItem
            key={att.id}
            attachment={att}
            canDelete={canDelete}
            onDeleted={() => qc.invalidateQueries({ queryKey: ["attachments", ticketId] })}
          />
        ))}
      </div>
    </div>
  );
}
