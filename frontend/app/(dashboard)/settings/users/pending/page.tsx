"use client";

import { useState } from "react";
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import api from "@/lib/api";
import { PageHeader } from "@/components/shared/page-header";
import { EmptyState } from "@/components/shared/empty-state";
import type { User } from "@/types";
import { UserCheck } from "lucide-react";

export default function PendingUsersPage() {
  const queryClient = useQueryClient();
  const [selectedRole, setSelectedRole] = useState<Record<number, string>>({});

  const { data: users } = useQuery({
    queryKey: ["pending-users"],
    queryFn: async () => {
      const res = await api.get("/users/pending");
      return res.data.data as User[];
    },
  });

  const approveMutation = useMutation({
    mutationFn: async ({ userId, roleId }: { userId: number; roleId: number }) => {
      await api.post(`/users/${userId}/approve`, { role_id: roleId });
    },
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["pending-users"] }),
  });

  const rejectMutation = useMutation({
    mutationFn: async (userId: number) => {
      await api.post(`/users/${userId}/reject`);
    },
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["pending-users"] }),
  });

  const roles = [
    { id: 2, name: "Lead Developer" },
    { id: 3, name: "Project Manager" },
    { id: 4, name: "Reporter" },
    { id: 5, name: "Client" },
    { id: 6, name: "Developer" },
  ];

  return (
    <div>
      <PageHeader title="Pending Approvals" description="Review and approve new user registrations" />
      {!users?.length ? (
        <EmptyState
          title="No pending users"
          description="All users have been reviewed"
          icon={<UserCheck className="h-8 w-8" />}
        />
      ) : (
        <div className="space-y-3">
          {users.map((u) => (
            <div
              key={u.id}
              className="flex flex-col gap-3 rounded-lg border border-[var(--dp-hairline)] bg-[var(--dp-surface-1)] p-4 sm:flex-row sm:items-center sm:justify-between"
            >
              {/* User info */}
              <div className="flex items-center gap-3">
                {u.avatar_url ? (
                  <img src={u.avatar_url} alt="" className="h-8 w-8 shrink-0 rounded-full" />
                ) : (
                  <div className="flex h-8 w-8 shrink-0 items-center justify-center rounded-full bg-[var(--dp-surface-3)] text-xs text-[var(--dp-ink-subtle)]">
                    {u.name[0]}
                  </div>
                )}
                <div className="min-w-0">
                  <p className="text-sm font-medium text-[var(--dp-ink)]">{u.name}</p>
                  <p className="truncate text-xs text-[var(--dp-ink-subtle)]">
                    {u.email}{u.github_username ? ` · @${u.github_username}` : ""}
                  </p>
                </div>
              </div>

              {/* Actions */}
              <div className="flex flex-wrap items-center gap-2">
                <select
                  value={selectedRole[u.id] || ""}
                  onChange={(e) => setSelectedRole((prev) => ({ ...prev, [u.id]: e.target.value }))}
                  className="flex-1 rounded-md border border-[var(--dp-hairline)] bg-[var(--dp-surface-2)] px-2 py-1.5 text-xs text-[var(--dp-ink-muted)] sm:flex-none"
                >
                  <option value="">Select role</option>
                  {roles.map((r) => (
                    <option key={r.id} value={r.id}>{r.name}</option>
                  ))}
                </select>
                <button
                  onClick={() =>
                    selectedRole[u.id] &&
                    approveMutation.mutate({ userId: u.id, roleId: Number(selectedRole[u.id]) })
                  }
                  disabled={!selectedRole[u.id]}
                  className="rounded-md bg-green-600 px-3 py-1.5 text-xs font-medium text-white hover:bg-green-500 disabled:opacity-40"
                >
                  Approve
                </button>
                <button
                  onClick={() => rejectMutation.mutate(u.id)}
                  className="rounded-md bg-dp-tint-rose px-3 py-1.5 text-xs font-medium text-dp-error hover:opacity-80"
                >
                  Reject
                </button>
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
