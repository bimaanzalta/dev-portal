"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { useQuery } from "@tanstack/react-query";
import api from "@/lib/api";
import { PageHeader } from "@/components/shared/page-header";
import type { Project } from "@/types";

// TODO: Replace this placeholder UI with final design from DESIGN.md.
// Only Super Admin, Lead Developer, and Project Manager can create Client/Reporter accounts.

const ALLOWED_ROLES = [
  { value: "client", label: "Client" },
  { value: "reporter", label: "Reporter" },
];

export default function CreateUserPage() {
  const router = useRouter();
  const [form, setForm] = useState({
    name: "",
    email: "",
    username: "",
    password: "",
    role_slug: "client",
  });
  const [selectedProjectIDs, setSelectedProjectIDs] = useState<number[]>([]);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);

  const isClient = form.role_slug === "client";

  const { data: projects = [] } = useQuery({
    queryKey: ["projects-list"],
    queryFn: async () => {
      const res = await api.get("/projects");
      return res.data.data as Project[];
    },
    enabled: isClient,
  });

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError("");
    setLoading(true);
    try {
      const body: Record<string, unknown> = { ...form };
      if (isClient && selectedProjectIDs.length > 0) {
        body.project_ids = selectedProjectIDs;
      }
      const res = await api.post("/users", body);
      if (res.data.success) {
        router.push("/settings/users");
      }
    } catch (err: unknown) {
      setError(
        (err as { response?: { data?: { message?: string } } })?.response?.data?.message ||
          "Failed to create user"
      );
    } finally {
      setLoading(false);
    }
  };

  const field = (key: keyof typeof form) => ({
    value: form[key],
    onChange: (e: React.ChangeEvent<HTMLInputElement | HTMLSelectElement>) =>
      setForm((f) => ({ ...f, [key]: e.target.value })),
  });

  const toggleProject = (id: number) =>
    setSelectedProjectIDs((prev) =>
      prev.includes(id) ? prev.filter((x) => x !== id) : [...prev, id]
    );

  const inputClass =
    "w-full rounded-md border border-[var(--dp-hairline)] bg-[var(--dp-surface-2)] px-3 py-2 text-sm text-[var(--dp-ink)] placeholder-[var(--dp-ink-subtle)] focus:outline-none focus:ring-2 focus:ring-[var(--dp-primary)]";

  return (
    <div className="space-y-6">
      <PageHeader title="Create User" description="Create a Client or Reporter account with username/password login" />

      <form onSubmit={handleSubmit} className="max-w-md space-y-4">
        <div>
          <label className="mb-1 block text-sm font-medium text-[var(--dp-ink)]">Full Name</label>
          <input type="text" {...field("name")} required placeholder="Jane Smith" className={inputClass} />
        </div>

        <div>
          <label className="mb-1 block text-sm font-medium text-[var(--dp-ink)]">Email</label>
          <input type="email" {...field("email")} required placeholder="jane@example.com" className={inputClass} />
        </div>

        <div>
          <label className="mb-1 block text-sm font-medium text-[var(--dp-ink)]">Username</label>
          <input type="text" {...field("username")} required placeholder="janesmith" className={inputClass} />
        </div>

        <div>
          <label className="mb-1 block text-sm font-medium text-[var(--dp-ink)]">Password</label>
          <input type="password" {...field("password")} required placeholder="Min. 8 characters" className={inputClass} />
        </div>

        <div>
          <label className="mb-1 block text-sm font-medium text-[var(--dp-ink)]">Role</label>
          <select
            {...field("role_slug")}
            onChange={(e) => {
              field("role_slug").onChange(e);
              setSelectedProjectIDs([]);
            }}
            className={inputClass}
          >
            {ALLOWED_ROLES.map((r) => (
              <option key={r.value} value={r.value}>{r.label}</option>
            ))}
          </select>
        </div>

        {isClient && (
          <div>
            <label className="mb-1 block text-sm font-medium text-[var(--dp-ink)]">
              Project Access <span className="text-[var(--dp-ink-subtle)]">(optional)</span>
            </label>
            {projects.length === 0 ? (
              <p className="text-sm text-[var(--dp-ink-subtle)]">No active projects found.</p>
            ) : (
              <ul className="max-h-48 space-y-1 overflow-y-auto rounded-md border border-[var(--dp-hairline)] bg-[var(--dp-surface-2)] p-2">
                {projects.map((p) => (
                  <li key={p.id}>
                    <label className="flex cursor-pointer items-center gap-2 rounded px-2 py-1 hover:bg-[var(--dp-surface-3)]">
                      <input
                        type="checkbox"
                        checked={selectedProjectIDs.includes(p.id)}
                        onChange={() => toggleProject(p.id)}
                        className="h-4 w-4 rounded border-[var(--dp-hairline)] accent-[var(--dp-primary)]"
                      />
                      <span className="text-sm text-[var(--dp-ink)]">{p.name}</span>
                      <span className="ml-auto text-xs text-[var(--dp-ink-subtle)] capitalize">{p.status}</span>
                    </label>
                  </li>
                ))}
              </ul>
            )}
          </div>
        )}

        {error && <p className="text-sm text-dp-error">{error}</p>}

        <div className="flex flex-col-reverse gap-2 sm:flex-row">
          <button
            type="button"
            onClick={() => router.back()}
            className="w-full rounded-md border border-[var(--dp-hairline)] px-4 py-2 text-sm font-medium text-[var(--dp-ink)] hover:bg-[var(--dp-surface-2)] sm:w-auto"
          >
            Cancel
          </button>
          <button
            type="submit"
            disabled={loading}
            className="w-full rounded-md bg-[var(--dp-primary)] px-4 py-2 text-sm font-medium text-white hover:bg-[var(--dp-primary-hover)] disabled:opacity-50 sm:w-auto"
          >
            {loading ? "Creating…" : "Create User"}
          </button>
        </div>
      </form>
    </div>
  );
}
