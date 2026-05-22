"use client";

import { useAuth } from "@/lib/auth";
import { PortalShell } from "@/components/layout/portal-shell";

export default function ReporterLayout({ children }: { children: React.ReactNode }) {
  const { user, isLoading } = useAuth();

  if (isLoading) {
    return (
      <div className="flex min-h-screen items-center justify-center bg-[var(--dp-canvas)]">
        <div className="h-6 w-6 animate-spin rounded-full border-2 border-[var(--dp-primary)] border-t-transparent" />
      </div>
    );
  }

  if (!user || user.status !== "active" || user.role_slug !== "reporter") {
    return null;
  }

  return <PortalShell portalType="reporter">{children}</PortalShell>;
}
