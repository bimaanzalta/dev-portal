"use client";

import { useRef } from "react";
import { Paperclip } from "lucide-react";

const ALLOWED_EXTENSIONS = [
  ".jpg", ".jpeg", ".png", ".webp",
  ".pdf", ".txt", ".log",
  ".doc", ".docx", ".xls", ".xlsx", ".csv",
];
const MAX_SIZE_MB = 10;
const MAX_FILES = 5;

interface Props {
  files: File[];
  onChange: (files: File[]) => void;
  disabled?: boolean;
}

export function FileUploadField({ files, onChange, disabled }: Props) {
  const inputRef = useRef<HTMLInputElement>(null);

  function handleFiles(incoming: FileList | null) {
    if (!incoming) return;
    const next = [...files];
    const errors: string[] = [];

    Array.from(incoming).forEach((f) => {
      if (next.length >= MAX_FILES) {
        errors.push(`Maximum ${MAX_FILES} files allowed`);
        return;
      }
      const ext = f.name.slice(f.name.lastIndexOf(".")).toLowerCase();
      if (!ALLOWED_EXTENSIONS.includes(ext)) {
        errors.push(`"${f.name}" is not an allowed file type`);
        return;
      }
      if (f.size > MAX_SIZE_MB * 1024 * 1024) {
        errors.push(`"${f.name}" exceeds the ${MAX_SIZE_MB}MB limit`);
        return;
      }
      next.push(f);
    });

    if (errors.length) {
      // Surface first error inline — parent can show a toast if preferred.
      alert(errors[0]);
    }
    onChange(next);
  }

  function handleDrop(e: React.DragEvent) {
    e.preventDefault();
    handleFiles(e.dataTransfer.files);
  }

  return (
    <div>
      <label className="mb-1 block text-xs font-medium text-[var(--dp-ink-subtle)]">
        Attachments (max {MAX_FILES} files, {MAX_SIZE_MB}MB each)
      </label>
      <div
        onDragOver={(e) => e.preventDefault()}
        onDrop={handleDrop}
        onClick={() => !disabled && inputRef.current?.click()}
        className={`flex cursor-pointer flex-col items-center justify-center gap-2 rounded-lg border border-dashed border-[var(--dp-hairline)] bg-[var(--dp-surface-2)] px-4 py-6 text-sm text-[var(--dp-ink-subtle)] transition-colors hover:border-[var(--dp-primary)] hover:text-[var(--dp-primary)] ${disabled ? "opacity-50 pointer-events-none" : ""}`}
      >
        <Paperclip className="h-5 w-5" />
        <span>Click or drag files here</span>
        <span className="text-xs text-[var(--dp-ink-tertiary)]">
          {ALLOWED_EXTENSIONS.join(", ")}
        </span>
      </div>
      <input
        ref={inputRef}
        type="file"
        multiple
        accept={ALLOWED_EXTENSIONS.join(",")}
        className="hidden"
        disabled={disabled}
        onChange={(e) => handleFiles(e.target.files)}
      />
    </div>
  );
}
