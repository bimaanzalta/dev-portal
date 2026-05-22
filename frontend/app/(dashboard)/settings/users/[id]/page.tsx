"use client";

import { use, useState, useEffect } from "react";
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { useRouter } from "next/navigation";
import api from "@/lib/api";
import { PageHeader } from "@/components/shared/page-header";
import { useAuth } from "@/lib/auth";
import { canManageSettings, canManageClientProjectAccess } from "@/lib/permissions";
import type { User, Project, ProjectSummary } from "@/types";

// TODO: Replace this placeholder UI with final design from DESIGN.md.

export default function UserDetailPage({ params }: { params: Promise<{ id: string }> }) {
  const { id } = use(params);
  const router = useRouter();
  const qc = useQueryClient();
  const { user: me } = useAuth();
  const [newPassword, setNewPassword] = useState("");
  const [passwordMsg, setPasswordMsg] = useState("");
  const [statusMsg, setStatusMsg] = useState("");

  const { data: user } = useQuery<User>({
    queryKey: ["user", id],
    queryFn: async () => {
      const res = await api.get(`/users/${id}`);
      return res.data.data;
    },
  });

  const isClientUser = user?.role_slug === "client";
  const canManage = canManageSettings(me?.role_slug);
  const canManageProjects = canManageClientProjectAccess(me?.role_slug);

  // Project access state (only for client users)
  const [projectSelecting, setProjectSelecting] = useState(false);
  const [selectedProjectIDs, setSelectedProjectIDs] = useState<number[]>([]);
  const [projectMsg, setProjectMsg] = useState("");

  const { data: userProjects = [] } = useQuery<ProjectSummary[]>({
    queryKey: ["user-projects", id],
    queryFn: async () => {
      const res = await api.get(`/users/${id}/projects`);
      return res.data.data;
    },
    enabled: isClientUser,
  });

  const { data: allProjects = [] } = useQuery<Project[]>({
    queryKey: ["projects-list"],
    queryFn: async () => {
      const res = await api.get("/projects");
      return res.data.data;
    },
    enabled: isClientUser && projectSelecting,
  });

  useEffect(() => {
    if (projectSelecting) {
      setSelectedProjectIDs(userProjects.map((p) => p.id));
    }
  }, [projectSelecting, userProjects]);

  const syncProjects = useMutation({
    mutationFn: async () => {
      await api.put(`/users/${id}/projects`, { project_ids: selectedProjectIDs });
    },
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["user-projects", id] });
      setProjectSelecting(false);
      setProjectMsg("Project access updated.");
      setTimeout(() => setProjectMsg(""), 3000);
    },
    onError: (err: unknown) => {
      setProjectMsg(
        (err as { response?: { data?: { message?: string } } })?.response?.data?.message ||
          "Failed to update project access"
      );
    },
  });

  const setPassword = useMutation({
    mutationFn: async () => {
      await api.put(`/users/${id}/password`, { password: newPassword });
    },
    onSuccess: () => {
      setNewPassword("");
      setPasswordMsg("Password updated.");
      setTimeout(() => setPasswordMsg(""), 3000);
    },
    onError: (err: unknown) => {
      setPasswordMsg(
        (err as { response?: { data?: { message?: string } } })?.response?.data?.message ||
          "Failed to update password"
      );
    },
  });

  const changeStatus = useMutation({
    mutationFn: async (action: "suspend" | "activate") => {
      await api.post(`/users/${id}/${action}`);
    },
    onSuccess: () => {
      setStatusMsg("Status updated.");
      qc.invalidateQueries({ queryKey: ["user", id] });
      qc.invalidateQueries({ queryKey: ["users"] });
      setTimeout(() => setStatusMsg(""), 3000);
    },
    onError: (err: unknown) => {
      setStatusMsg(
        (err as { response?: { data?: { message?: string } } })?.response?.data?.message ||
          "Failed to update status"
      );
    },
  });

  if (!user) {
    return (
      <div className="flex justify-center py-12">
        <div className="h-5 w-5 animate-spin rounded-full border-2 border-[var(--dp-primary)] border-t-transparent" />
      </div>
    );
  }

  return (
    <div className="space-y-6">
      <PageHeader
        title={user.name}
        description={`${user.email}${user.role_name ? ` · ${user.role_name}` : ""}`}
        action={
          <button
            onClick={() => router.back()}
            className="rounded-md border border-[var(--dp-hairline)] px-3 py-1.5 text-sm text-[var(--dp-ink-subtle)] hover:bg-[var(--dp-surface-2)]"
          >
            ← Back
          </button>
        }
      />

      <div className="grid gap-6 lg:grid-cols-2">
        {/* User info */}
        <div className="rounded-lg border border-[var(--dp-hairline)] bg-[var(--dp-surface-1)] p-5">
          <h3 className="mb-3 text-sm font-medium text-[var(--dp-ink)]">Account Info</h3>
          <dl className="space-y-2 text-sm">
            <div className="flex justify-between">
              <dt className="text-[var(--dp-ink-subtle)]">Name</dt>
              <dd className="text-[var(--dp-ink)]">{user.name}</dd>
            </div>
            <div className="flex justify-between">
              <dt className="text-[var(--dp-ink-subtle)]">Email</dt>
              <dd className="text-[var(--dp-ink)]">{user.email}</dd>
            </div>
            <div className="flex justify-between">
              <dt className="text-[var(--dp-ink-subtle)]">Username</dt>
              <dd className="text-[var(--dp-ink)]">{user.github_username || "—"}</dd>
            </div>
            <div className="flex justify-between">
              <dt className="text-[var(--dp-ink-subtle)]">Role</dt>
              <dd className="text-[var(--dp-ink)]">{user.role_name || "—"}</dd>
            </div>
            <div className="flex justify-between">
              <dt className="text-[var(--dp-ink-subtle)]">Status</dt>
              <dd>
                <span
                  className={`rounded-full px-2 py-0.5 text-xs ${
                    user.status === "active"
                      ? "bg-green-500/10 text-green-400"
                      : "bg-[var(--dp-surface-2)] text-[var(--dp-ink-subtle)]"
                  }`}
                >
                  {user.status}
                </span>
              </dd>
            </div>
          </dl>

          {/* Status actions */}
          {canManage && (
            <div className="mt-4 flex gap-2">
              {user.status === "active" && (
                <button
                  onClick={() => changeStatus.mutate("suspend")}
                  disabled={changeStatus.isPending}
                  className="rounded-md border border-[var(--dp-hairline)] px-3 py-1.5 text-sm text-amber-400 hover:bg-[var(--dp-surface-2)] disabled:opacity-50"
                >
                  Suspend
                </button>
              )}
              {(user.status === "suspended" || user.status === "rejected") && (
                <button
                  onClick={() => changeStatus.mutate("activate")}
                  disabled={changeStatus.isPending}
                  className="rounded-md bg-[var(--dp-primary)] px-3 py-1.5 text-sm font-medium text-white hover:bg-[var(--dp-primary-hover)] disabled:opacity-50"
                >
                  Activate
                </button>
              )}
            </div>
          )}
          {statusMsg && <p className="mt-2 text-xs text-[var(--dp-ink-subtle)]">{statusMsg}</p>}
        </div>

        {/* Reset password — only for password-login accounts */}
        {canManage && (
          <div className="rounded-lg border border-[var(--dp-hairline)] bg-[var(--dp-surface-1)] p-5">
            <h3 className="mb-3 text-sm font-medium text-[var(--dp-ink)]">Set Password</h3>
            <p className="mb-3 text-xs text-[var(--dp-ink-subtle)]">
              Set a new password for this user. Only applies to Client / Reporter accounts.
            </p>
            <div className="space-y-3">
              <input
                type="password"
                value={newPassword}
                onChange={(e) => setNewPassword(e.target.value)}
                placeholder="New password (min. 8 chars)"
                className="w-full rounded-md border border-[var(--dp-hairline)] bg-[var(--dp-surface-2)] px-3 py-2 text-sm text-[var(--dp-ink)] placeholder-[var(--dp-ink-subtle)] focus:outline-none focus:ring-2 focus:ring-[var(--dp-primary)]"
              />
              {passwordMsg && (
                <p className="text-xs text-[var(--dp-ink-subtle)]">{passwordMsg}</p>
              )}
              <button
                onClick={() => {
                  setPasswordMsg("");
                  setPassword.mutate();
                }}
                disabled={newPassword.length < 8 || setPassword.isPending}
                className="rounded-md bg-[var(--dp-primary)] px-3 py-1.5 text-sm font-medium text-white hover:bg-[var(--dp-primary-hover)] disabled:opacity-50"
              >
                {setPassword.isPending ? "Saving…" : "Set Password"}
              </button>
            </div>
          </div>
        )}

        {/* Project access — only shown for client users */}
        {isClientUser && (
          <div className="rounded-lg border border-[var(--dp-hairline)] bg-[var(--dp-surface-1)] p-5 lg:col-span-2">
            <div className="mb-3 flex items-center justify-between">
              <h3 className="text-sm font-medium text-[var(--dp-ink)]">Project Access</h3>
              {canManageProjects && !projectSelecting && (
                <button
                  onClick={() => setProjectSelecting(true)}
                  className="rounded-md border border-[var(--dp-hairline)] px-2.5 py-1 text-xs font-medium text-[var(--dp-ink-muted)] hover:border-[var(--dp-primary)] hover:text-[var(--dp-primary)]"
                >
                  Edit Access
                </button>
              )}
            </div>

            {!projectSelecting ? (
              <>
                {userProjects.length === 0 ? (
                  <p className="text-sm text-[var(--dp-ink-subtle)]">No projects assigned.</p>
                ) : (
                  <ul className="space-y-1">
                    {userProjects.map((p) => (
                      <li key={p.id} className="flex items-center gap-2 rounded-md px-2 py-1.5 text-sm">
                        <span className="h-1.5 w-1.5 rounded-full bg-[var(--dp-primary)]" />
                        <span className="text-[var(--dp-ink)]">{p.name}</span>
                      </li>
                    ))}
                  </ul>
                )}
              </>
            ) : (
              <div className="space-y-3">
                <ul className="max-h-48 space-y-1 overflow-y-auto rounded-md border border-[var(--dp-hairline)] bg-[var(--dp-surface-2)] p-2">
                  {allProjects.map((p) => (
                    <li key={p.id}>
                      <label className="flex cursor-pointer items-center gap-2 rounded px-2 py-1 hover:bg-[var(--dp-surface-3)]">
                        <input
                          type="checkbox"
                          checked={selectedProjectIDs.includes(p.id)}
                          onChange={() =>
                            setSelectedProjectIDs((prev) =>
                              prev.includes(p.id) ? prev.filter((x) => x !== p.id) : [...prev, p.id]
                            )
                          }
                          className="h-4 w-4 rounded border-[var(--dp-hairline)] accent-[var(--dp-primary)]"
                        />
                        <span className="text-sm text-[var(--dp-ink)]">{p.name}</span>
                        <span className="ml-auto text-xs text-[var(--dp-ink-subtle)] capitalize">{p.status}</span>
                      </label>
                    </li>
                  ))}
                </ul>

                {projectMsg && <p className="text-xs text-[var(--dp-ink-subtle)]">{projectMsg}</p>}

                <div className="flex gap-2">
                  <button
                    onClick={() => syncProjects.mutate()}
                    disabled={syncProjects.isPending}
                    className="rounded-md bg-[var(--dp-primary)] px-3 py-1.5 text-sm font-medium text-white hover:bg-[var(--dp-primary-hover)] disabled:opacity-50"
                  >
                    {syncProjects.isPending ? "Saving…" : "Save"}
                  </button>
                  <button
                    onClick={() => {
                      setProjectSelecting(false);
                      setProjectMsg("");
                    }}
                    className="rounded-md border border-[var(--dp-hairline)] px-3 py-1.5 text-sm text-[var(--dp-ink)] hover:bg-[var(--dp-surface-2)]"
                  >
                    Cancel
                  </button>
                </div>
              </div>
            )}
          </div>
        )}
      </div>
    </div>
  );
}
