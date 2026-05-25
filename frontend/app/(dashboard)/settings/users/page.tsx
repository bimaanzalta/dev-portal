"use client";

import Link from "next/link";
import { useQuery } from "@tanstack/react-query";
import api from "@/lib/api";
import { PageHeader } from "@/components/shared/page-header";
import type { User } from "@/types";

export default function UsersSettingsPage() {
  const { data: users } = useQuery({
    queryKey: ["users"],
    queryFn: async () => {
      const res = await api.get("/users");
      return res.data.data as User[];
    },
  });

  return (
    <div>
      <PageHeader
        title="User Management"
        action={
          <div className="flex flex-wrap gap-2">
            <Link
              href="/settings/users/create"
              className="inline-flex items-center gap-1.5 rounded-md bg-[var(--dp-primary)] px-3 py-2 text-sm font-medium text-white hover:bg-[var(--dp-primary-hover)]"
            >
              + New User
            </Link>
            <Link
              href="/settings/users/pending"
              className="rounded-md bg-[var(--dp-surface-2)] px-3 py-2 text-sm text-[var(--dp-ink-muted)] hover:text-[var(--dp-ink)]"
            >
              Pending Approvals
            </Link>
          </div>
        }
      />

      {/* Mobile card list */}
      <div className="block sm:hidden space-y-2">
        {users?.map((u) => (
          <div
            key={u.id}
            className="rounded-lg border border-[var(--dp-hairline)] bg-[var(--dp-surface-1)] p-4"
          >
            <div className="flex items-start justify-between gap-2">
              <div className="min-w-0">
                <Link
                  href={`/settings/users/${u.id}`}
                  className="font-medium text-[var(--dp-ink)] hover:text-[var(--dp-primary)]"
                >
                  {u.name}
                </Link>
                <p className="mt-0.5 text-xs text-[var(--dp-ink-subtle)] truncate">{u.email}</p>
                <p className="mt-0.5 text-xs text-[var(--dp-ink-muted)]">{u.role_name || "-"}</p>
              </div>
              <span
                className={`shrink-0 rounded-full px-2 py-0.5 text-xs ${
                  u.status === "active"
                    ? "bg-dp-tint-mint text-dp-brand-green"
                    : "bg-[var(--dp-surface-2)] text-[var(--dp-ink-subtle)]"
                }`}
              >
                {u.status}
              </span>
            </div>
          </div>
        ))}
      </div>

      {/* Desktop table */}
      <div className="hidden sm:block overflow-hidden rounded-lg border border-[var(--dp-hairline)]">
        <div className="overflow-x-auto">
          <table className="w-full text-sm">
            <thead className="bg-[var(--dp-surface-1)]">
              <tr className="border-b border-[var(--dp-hairline)]">
                <th className="px-4 py-3 text-left text-xs font-medium text-[var(--dp-ink-subtle)]">Name</th>
                <th className="px-4 py-3 text-left text-xs font-medium text-[var(--dp-ink-subtle)]">Email</th>
                <th className="px-4 py-3 text-left text-xs font-medium text-[var(--dp-ink-subtle)]">Role</th>
                <th className="px-4 py-3 text-left text-xs font-medium text-[var(--dp-ink-subtle)]">Status</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-[var(--dp-hairline)]">
              {users?.map((u) => (
                <tr key={u.id} className="bg-[var(--dp-surface-1)] hover:bg-[var(--dp-surface-2)]">
                  <td className="px-4 py-3">
                    <Link
                      href={`/settings/users/${u.id}`}
                      className="font-medium text-[var(--dp-ink)] hover:text-[var(--dp-primary)]"
                    >
                      {u.name}
                    </Link>
                  </td>
                  <td className="px-4 py-3 text-[var(--dp-ink-subtle)]">{u.email}</td>
                  <td className="px-4 py-3 text-[var(--dp-ink-muted)]">{u.role_name || "-"}</td>
                  <td className="px-4 py-3">
                    <span
                      className={`rounded-full px-2 py-0.5 text-xs ${
                        u.status === "active"
                          ? "bg-dp-tint-mint text-dp-brand-green"
                          : "bg-[var(--dp-surface-2)] text-[var(--dp-ink-subtle)]"
                      }`}
                    >
                      {u.status}
                    </span>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>
    </div>
  );
}
