import type { ReactNode } from "react";

// Minimal layout — no AppShell, no sidebar, no auth
export default function PublicLayout({ children }: { children: ReactNode }) {
  return <>{children}</>;
}
