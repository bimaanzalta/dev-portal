"use client";

// TODO: Replace this placeholder UI with final design from DESIGN.md.
import { TASK_STATUSES, TASK_PRIORITIES } from "@/features/tasks/schemas";
import type { TaskFilters } from "@/features/tasks/api";

const STATUS_LABELS: Record<string, string> = {
  todo: "To Do", in_progress: "In Progress", blocked: "Blocked",
  review: "Review", completed: "Completed", cancelled: "Cancelled",
};
const PRIORITY_LABELS: Record<string, string> = {
  p0: "P0 – Critical", p1: "P1 – High", p2: "P2 – Medium", p3: "P3 – Low",
};

interface Props {
  filters: TaskFilters & { search?: string };
  onChange: (filters: TaskFilters & { search?: string }) => void;
  showProjectFilter?: boolean;
}

const selectClass =
  "rounded-md border border-[var(--dp-hairline)] bg-[var(--dp-surface-2)] px-3 py-1.5 text-sm text-[var(--dp-ink)] focus:outline-none focus:ring-1 focus:ring-[var(--dp-primary)] w-full sm:w-auto";

export function TaskFilters({ filters, onChange, showProjectFilter: _ }: Props) {
  const set = (key: keyof typeof filters, value: string) =>
    onChange({ ...filters, [key]: value || undefined });

  const hasFilters = !!(filters.status || filters.priority || filters.search);

  return (
    <div className="flex flex-col gap-2 sm:flex-row sm:flex-wrap sm:items-center">
      <input
        type="search"
        placeholder="Search tasks…"
        value={filters.search ?? ""}
        onChange={(e) => set("search", e.target.value)}
        className="w-full rounded-md border border-[var(--dp-hairline)] bg-[var(--dp-surface-2)] px-3 py-1.5 text-sm text-[var(--dp-ink)] placeholder-[var(--dp-ink-subtle)] focus:outline-none focus:ring-1 focus:ring-[var(--dp-primary)] sm:w-auto sm:min-w-[180px]"
      />

      <select
        value={filters.status ?? ""}
        onChange={(e) => set("status", e.target.value)}
        className={selectClass}
      >
        <option value="">All Statuses</option>
        {TASK_STATUSES.map((s) => (
          <option key={s} value={s}>{STATUS_LABELS[s]}</option>
        ))}
      </select>

      <select
        value={filters.priority ?? ""}
        onChange={(e) => set("priority", e.target.value)}
        className={selectClass}
      >
        <option value="">All Priorities</option>
        {TASK_PRIORITIES.map((p) => (
          <option key={p} value={p}>{PRIORITY_LABELS[p]}</option>
        ))}
      </select>

      {hasFilters && (
        <button
          onClick={() => onChange({})}
          className="rounded-md border border-[var(--dp-hairline)] px-3 py-1.5 text-sm text-[var(--dp-ink-subtle)] hover:bg-[var(--dp-surface-2)] hover:text-[var(--dp-ink)] w-full sm:w-auto"
        >
          Clear
        </button>
      )}
    </div>
  );
}
