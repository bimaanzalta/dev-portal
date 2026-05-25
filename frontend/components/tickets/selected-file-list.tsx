"use client";

import { X, FileText } from "lucide-react";

interface Props {
  files: File[];
  onRemove: (index: number) => void;
}

function formatBytes(bytes: number) {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}

export function SelectedFileList({ files, onRemove }: Props) {
  if (files.length === 0) return null;

  return (
    <ul className="mt-2 space-y-1">
      {files.map((f, i) => (
        <li
          key={i}
          className="flex items-center justify-between rounded-md border border-[var(--dp-hairline)] bg-[var(--dp-surface-2)] px-3 py-1.5 text-sm"
        >
          <div className="flex items-center gap-2 min-w-0">
            <FileText className="h-3.5 w-3.5 shrink-0 text-[var(--dp-ink-muted)]" />
            <span className="truncate text-[var(--dp-ink)]">{f.name}</span>
            <span className="shrink-0 text-xs text-[var(--dp-ink-tertiary)]">{formatBytes(f.size)}</span>
          </div>
          <button
            type="button"
            onClick={() => onRemove(i)}
            className="ml-2 shrink-0 text-[var(--dp-ink-tertiary)] hover:text-dp-error"
            aria-label={`Remove ${f.name}`}
          >
            <X className="h-3.5 w-3.5" />
          </button>
        </li>
      ))}
    </ul>
  );
}
