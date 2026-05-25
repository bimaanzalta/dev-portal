"use client";

// TODO: Replace this placeholder UI with final design from DESIGN.md.
import { useState, useRef, useEffect } from "react";
import { useRouter } from "next/navigation";
import { MoreHorizontal, Pencil, Trash2, Eye } from "lucide-react";
import { useDeleteTask } from "@/features/tasks/hooks";
import { canAssignTickets } from "@/lib/permissions";
import type { Task } from "@/features/tasks/types";
import type { RoleSlug } from "@/lib/constants";

interface Props {
  task: Task;
  userRole?: RoleSlug;
  onDeleted?: () => void;
}

export function TaskActionMenu({ task, userRole, onDeleted }: Props) {
  const router = useRouter();
  const [open, setOpen] = useState(false);
  const ref = useRef<HTMLDivElement>(null);
  const deleteMutation = useDeleteTask();
  const isManager = canAssignTickets(userRole); // reuse manager check

  useEffect(() => {
    const handler = (e: MouseEvent) => {
      if (ref.current && !ref.current.contains(e.target as Node)) setOpen(false);
    };
    document.addEventListener("mousedown", handler);
    return () => document.removeEventListener("mousedown", handler);
  }, []);

  const handleDelete = () => {
    if (!confirm(`Delete "${task.title}"? This cannot be undone.`)) return;
    deleteMutation.mutate(task.id, {
      onSuccess: () => {
        setOpen(false);
        onDeleted?.();
      },
    });
  };

  return (
    <div ref={ref} className="relative">
      <button
        onClick={() => setOpen((v) => !v)}
        className="flex h-7 w-7 items-center justify-center rounded-md text-[var(--dp-ink-subtle)] hover:bg-[var(--dp-surface-2)] hover:text-[var(--dp-ink)]"
      >
        <MoreHorizontal className="h-4 w-4" />
      </button>

      {open && (
        <div className="absolute right-0 z-20 mt-1 w-44 rounded-lg border border-[var(--dp-hairline)] bg-[var(--dp-surface-1)] py-1 shadow-lg">
          <button
            onClick={() => { setOpen(false); router.push(`/tasks/${task.id}`); }}
            className="flex w-full items-center gap-2 px-3 py-1.5 text-sm text-[var(--dp-ink)] hover:bg-[var(--dp-surface-2)]"
          >
            <Eye className="h-3.5 w-3.5" /> View
          </button>
          {isManager && (
            <button
              onClick={() => { setOpen(false); router.push(`/tasks/${task.id}?edit=1`); }}
              className="flex w-full items-center gap-2 px-3 py-1.5 text-sm text-[var(--dp-ink)] hover:bg-[var(--dp-surface-2)]"
            >
              <Pencil className="h-3.5 w-3.5" /> Edit
            </button>
          )}
          {isManager && (
            <button
              onClick={handleDelete}
              disabled={deleteMutation.isPending}
              className="flex w-full items-center gap-2 px-3 py-1.5 text-sm text-dp-error hover:bg-dp-tint-rose disabled:opacity-50"
            >
              <Trash2 className="h-3.5 w-3.5" /> Delete
            </button>
          )}
        </div>
      )}
    </div>
  );
}
