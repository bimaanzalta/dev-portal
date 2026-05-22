"use client";

import { useAuth } from "@/lib/auth";
import { PortalShell } from "@/components/layout/portal-shell";

export default function ClientLayout({ children }: { children: React.ReactNode }) {
  const { user, isLoading } = useAuth();

  if (isLoading) {
    return (
      <div className="flex min-h-screen items-center justify-center bg-[var(--dp-canvas)]">
        <div className="h-6 w-6 animate-spin rounded-full border-2 border-[var(--dp-primary)] border-t-transparent" />
      </div>
    );
  }

  if (!user || user.status !== "active" || user.role_slug !== "client") {
    return null;
  }

  return <PortalShell portalType="client">{children}</PortalShell>;
}
