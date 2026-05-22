"use client";

import { Sidebar } from "./sidebar";
import { Topbar } from "./topbar";

// TODO: Replace this placeholder layout with final design from DESIGN.md
export function AppShell({ children }: { children: React.ReactNode }) {
  return (
    <div className="min-h-screen bg-background">
      <Sidebar />
      <div className="ml-60">
        <Topbar />
        <main className="p-6">{children}</main>
      </div>
    </div>
  );
}
