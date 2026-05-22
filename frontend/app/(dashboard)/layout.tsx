"use client";

import { useAuth } from "@/lib/auth";
import { AppShell } from "@/components/layout/app-shell";

export default function DashboardLayout({ children }: { children: React.ReactNode }) {
  const { user, isLoading } = useAuth();

  if (isLoading) {
    return (
      <div className="flex min-h-screen items-center justify-center bg-[var(--dp-canvas)]">
        <div className="h-6 w-6 animate-spin rounded-full border-2 border-[var(--dp-primary)] border-t-transparent" />
      </div>
    );
  }

  if (!user || user.status !== "active") {
    return null;
  }

  return <AppShell>{children}</AppShell>;
}
