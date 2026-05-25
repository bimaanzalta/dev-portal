"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { GitBranch, LogIn } from "lucide-react";
import api from "@/lib/api";

const API_URL = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080/api";

// TODO: Replace this placeholder style with final design from DESIGN.md.

export default function LoginPage() {
  const router = useRouter();
  const [identifier, setIdentifier] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);

  const handlePasswordLogin = async (e: React.FormEvent) => {
    e.preventDefault();
    setError("");
    setLoading(true);
    try {
      const res = await api.post("/auth/login", { identifier, password });
      if (res.data.success) {
        const { role_slug } = res.data.data as { role_slug: string; status: string };
        if (role_slug === "client") {
          router.replace("/client/dashboard");
        } else if (role_slug === "reporter") {
          router.replace("/reporter/dashboard");
        } else {
          router.replace("/dashboard");
        }
      }
    } catch (err: unknown) {
      const message =
        (err as { response?: { data?: { message?: string } } })?.response?.data?.message ||
        "Invalid credentials";
      setError(message);
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="flex min-h-screen items-center justify-center bg-[var(--dp-canvas)]">
      <div className="w-full max-w-sm space-y-4 rounded-lg border border-[var(--dp-hairline)] bg-[var(--dp-surface-1)] p-6 sm:p-8">
        {/* Logo */}
        <div className="flex flex-col items-center">
          <div className="mb-3 flex h-10 w-10 items-center justify-center rounded-lg bg-[var(--dp-primary)]">
            <span className="text-sm font-bold text-white">DP</span>
          </div>
          <h1 className="text-lg font-semibold text-[var(--dp-ink)]">Dev Portal</h1>
          <p className="mt-1 text-sm text-[var(--dp-ink-subtle)]">Sign in to continue</p>
        </div>

        {/* Internal users — GitHub OAuth */}
        <div>
          <p className="mb-2 text-xs font-medium uppercase tracking-wide text-[var(--dp-ink-subtle)]">
            Internal Users
          </p>
          <a
            href={`${API_URL}/auth/github/login`}
            className="flex w-full items-center justify-center gap-2 rounded-md bg-[var(--dp-primary)] px-4 py-2.5 text-sm font-medium text-white transition-colors hover:bg-[var(--dp-primary-hover)]"
          >
            <GitBranch className="h-4 w-4" />
            Sign in with GitHub
          </a>
        </div>

        <div className="relative">
          <div className="absolute inset-0 flex items-center">
            <div className="w-full border-t border-[var(--dp-hairline)]" />
          </div>
          <div className="relative flex justify-center text-xs text-[var(--dp-ink-subtle)]">
            <span className="bg-[var(--dp-surface-1)] px-2">or</span>
          </div>
        </div>

        {/* Client / Reporter — username+password */}
        <div>
          <p className="mb-2 text-xs font-medium uppercase tracking-wide text-[var(--dp-ink-subtle)]">
            Client / Reporter
          </p>
          <form onSubmit={handlePasswordLogin} className="space-y-3">
            <input
              type="text"
              placeholder="Email or username"
              value={identifier}
              onChange={(e) => setIdentifier(e.target.value)}
              required
              className="w-full rounded-md border border-[var(--dp-hairline)] bg-[var(--dp-surface-2)] px-3 py-2 text-sm text-[var(--dp-ink)] placeholder-[var(--dp-ink-subtle)] focus:outline-none focus:ring-2 focus:ring-[var(--dp-primary)]"
            />
            <input
              type="password"
              placeholder="Password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              required
              className="w-full rounded-md border border-[var(--dp-hairline)] bg-[var(--dp-surface-2)] px-3 py-2 text-sm text-[var(--dp-ink)] placeholder-[var(--dp-ink-subtle)] focus:outline-none focus:ring-2 focus:ring-[var(--dp-primary)]"
            />
            {error && <p className="text-xs text-red-400">{error}</p>}
            <button
              type="submit"
              disabled={loading}
              className="flex w-full items-center justify-center gap-2 rounded-md border border-[var(--dp-hairline)] bg-[var(--dp-surface-2)] px-4 py-2.5 text-sm font-medium text-[var(--dp-ink)] transition-colors hover:bg-[var(--dp-surface-3)] disabled:opacity-50"
            >
              <LogIn className="h-4 w-4" />
              {loading ? "Signing in…" : "Sign in"}
            </button>
          </form>
        </div>
      </div>
    </div>
  );
}
