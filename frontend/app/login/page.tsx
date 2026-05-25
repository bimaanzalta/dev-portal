"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { GitBranch, LogIn } from "lucide-react";
import api from "@/lib/api";

const API_URL = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080/api";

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
    <div className="flex min-h-screen">
      {/* Left panel — brand-navy hero */}
      <div className="hidden lg:flex lg:w-1/2 flex-col items-center justify-center bg-dp-sidebar-bg px-12 text-center">
        <div className="mb-6 flex h-14 w-14 items-center justify-center rounded-xl bg-dp-primary">
          <span className="text-lg font-bold text-white">DP</span>
        </div>
        <h1 className="text-3xl font-semibold tracking-tight text-white">Dev Portal</h1>
        <p className="mt-3 max-w-xs text-base text-dp-sidebar-muted leading-relaxed">
          Internal workspace for project ticketing, maintenance tracking, and engineering governance.
        </p>
        <div className="mt-10 flex flex-col gap-3 text-left w-full max-w-xs">
          {["Project ticketing & maintenance", "Multi-developer assignment", "Discord notifications", "Performance reports"].map((f) => (
            <div key={f} className="flex items-center gap-2.5 text-sm text-dp-sidebar-muted">
              <div className="h-1.5 w-1.5 rounded-full bg-dp-primary shrink-0" />
              {f}
            </div>
          ))}
        </div>
      </div>

      {/* Right panel — login card */}
      <div className="flex flex-1 items-center justify-center bg-dp-surface-1 px-6 py-12">
        <div className="w-full max-w-sm">
          {/* Mobile logo */}
          <div className="mb-8 flex flex-col items-center lg:hidden">
            <div className="mb-3 flex h-11 w-11 items-center justify-center rounded-xl bg-dp-primary">
              <span className="text-sm font-bold text-white">DP</span>
            </div>
            <h1 className="text-xl font-semibold text-dp-ink">Dev Portal</h1>
          </div>

          <div className="rounded-xl border border-dp-hairline bg-dp-canvas p-8 shadow-sm">
            <h2 className="mb-1 text-lg font-semibold text-dp-ink">Sign in</h2>
            <p className="mb-6 text-sm text-dp-ink-subtle">Welcome back. Sign in to continue.</p>

            {/* GitHub OAuth */}
            <div className="mb-5">
              <p className="mb-2.5 text-xs font-semibold uppercase tracking-wider text-dp-ink-tertiary">
                Internal Users
              </p>
              <a
                href={`${API_URL}/auth/github/login`}
                className="flex w-full items-center justify-center gap-2 rounded-lg bg-dp-primary px-4 py-2.5 text-sm font-medium text-white transition-colors hover:bg-dp-primary-hover"
              >
                <GitBranch className="h-4 w-4" />
                Sign in with GitHub
              </a>
            </div>

            <div className="relative mb-5">
              <div className="absolute inset-0 flex items-center">
                <div className="w-full border-t border-dp-hairline" />
              </div>
              <div className="relative flex justify-center">
                <span className="bg-dp-canvas px-2.5 text-xs text-dp-ink-tertiary">or</span>
              </div>
            </div>

            {/* Password login */}
            <div>
              <p className="mb-2.5 text-xs font-semibold uppercase tracking-wider text-dp-ink-tertiary">
                Client / Reporter
              </p>
              <form onSubmit={handlePasswordLogin} className="space-y-3">
                <input
                  type="text"
                  placeholder="Email or username"
                  value={identifier}
                  onChange={(e) => setIdentifier(e.target.value)}
                  required
                  className="h-11 w-full rounded-lg border border-dp-hairline-strong bg-dp-canvas px-3 py-2 text-sm text-dp-ink placeholder:text-dp-ink-tertiary focus:border-dp-primary focus:outline-none focus:ring-2 focus:ring-dp-primary/20"
                />
                <input
                  type="password"
                  placeholder="Password"
                  value={password}
                  onChange={(e) => setPassword(e.target.value)}
                  required
                  className="h-11 w-full rounded-lg border border-dp-hairline-strong bg-dp-canvas px-3 py-2 text-sm text-dp-ink placeholder:text-dp-ink-tertiary focus:border-dp-primary focus:outline-none focus:ring-2 focus:ring-dp-primary/20"
                />
                {error && <p className="text-xs text-dp-error">{error}</p>}
                <button
                  type="submit"
                  disabled={loading}
                  className="flex h-11 w-full items-center justify-center gap-2 rounded-lg border border-dp-hairline-strong bg-dp-surface-1 px-4 text-sm font-medium text-dp-ink transition-colors hover:bg-dp-surface-2 disabled:opacity-50"
                >
                  <LogIn className="h-4 w-4" />
                  {loading ? "Signing in…" : "Sign in"}
                </button>
              </form>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}
