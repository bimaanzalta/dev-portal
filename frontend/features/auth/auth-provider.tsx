"use client";

import { useState, useEffect, useCallback, type ReactNode } from "react";
import { useRouter, usePathname } from "next/navigation";
import api from "@/lib/api";
import { AuthContext } from "@/lib/auth";
import type { MeResponse } from "@/types";

// Paths that require an active session. Everything else (e.g. public /{slug} forms) is open.
const PROTECTED_PATH_PREFIXES = [
  "/dashboard",
  "/projects",
  "/tickets",
  "/my-tickets",
  "/my-tasks",
  "/tasks",
  "/developers",
  "/reports",
  "/settings",
  "/client",
  "/reporter",
];

function getDashboardPath(user: MeResponse): string {
  const slug = user.role_slug;
  if (slug === "client") return "/client/dashboard";
  if (slug === "reporter") return "/reporter/dashboard";
  return "/dashboard";
}

function isAllowedPath(pathname: string, user: MeResponse): boolean {
  const slug = user.role_slug;
  if (slug === "client") return pathname.startsWith("/client");
  if (slug === "reporter") return pathname.startsWith("/reporter");
  // Internal roles: allowed on /dashboard and its sub-paths, not /client or /reporter
  return !pathname.startsWith("/client") && !pathname.startsWith("/reporter");
}

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<MeResponse | null>(null);
  const [isLoading, setIsLoading] = useState(true);
  const router = useRouter();
  const pathname = usePathname();

  useEffect(() => {
    const fetchUser = async () => {
      try {
        const res = await api.get("/auth/me");
        if (res.data.success) {
          const userData = res.data.data as MeResponse;
          setUser(userData);

          // Status-based redirects
          if (userData.status === "pending_approval" && !pathname.includes("/auth/waiting-approval")) {
            router.replace("/auth/waiting-approval");
            return;
          }
          if (userData.status === "rejected" && !pathname.includes("/auth/rejected")) {
            router.replace("/auth/rejected");
            return;
          }
          if (userData.status === "suspended" && !pathname.includes("/auth/suspended")) {
            router.replace("/auth/suspended");
            return;
          }

          // Active user: enforce role-aware path restrictions
          if (userData.status === "active" && !isAllowedPath(pathname, userData)) {
            router.replace(getDashboardPath(userData));
          }
        }
      } catch (err: unknown) {
        // Only redirect to /login when the session is genuinely gone (401).
        // Other errors (network blip, 500) should not log the user out.
        const status = (err as { response?: { status?: number } })?.response?.status;
        if (status === 401 && PROTECTED_PATH_PREFIXES.some((p) => pathname.startsWith(p))) {
          router.replace("/login");
        }
      } finally {
        setIsLoading(false);
      }
    };

    fetchUser();
  }, [pathname, router]);

  const logout = useCallback(async () => {
    try {
      await api.post("/auth/logout");
    } finally {
      setUser(null);
      router.replace("/login");
    }
  }, [router]);

  return (
    <AuthContext value={{ user, isLoading, logout }}>
      {children}
    </AuthContext>
  );
}
