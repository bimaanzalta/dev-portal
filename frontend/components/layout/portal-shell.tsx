"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { cn } from "@/lib/utils";
import { useAuth } from "@/lib/auth";
import { LayoutDashboard, FolderKanban, Ticket, PlusCircle, LogOut } from "lucide-react";

// TODO: Replace this placeholder layout with final design from DESIGN.md

interface PortalShellProps {
  children: React.ReactNode;
  /** "client" or "reporter" */
  portalType: "client" | "reporter";
}

export function PortalShell({ children, portalType }: PortalShellProps) {
  const pathname = usePathname();
  const { user, logout } = useAuth();
  const base = `/${portalType}`;

  const nav = [
    { label: "Dashboard", href: `${base}/dashboard`, icon: LayoutDashboard },
    { label: "Projects", href: `${base}/projects`, icon: FolderKanban },
    { label: "Tickets", href: `${base}/tickets`, icon: Ticket },
    { label: "Create Ticket", href: `${base}/tickets/create`, icon: PlusCircle },
  ];

  return (
    <div className="min-h-screen bg-[var(--dp-canvas)]">
      {/* Sidebar */}
      <aside className="fixed left-0 top-0 z-40 flex h-screen w-60 flex-col border-r border-[var(--dp-hairline)] bg-[var(--dp-surface-1)]">
        <div className="flex h-14 items-center border-b border-[var(--dp-hairline)] px-4">
          <Link href={`${base}/dashboard`} className="flex items-center gap-2">
            <div className="flex h-7 w-7 items-center justify-center rounded-md bg-[var(--dp-primary)]">
              <span className="text-xs font-bold text-white">DP</span>
            </div>
            <span className="text-sm font-semibold text-[var(--dp-ink)]">
              Dev Portal
            </span>
          </Link>
        </div>

        <nav className="flex-1 overflow-y-auto px-2 py-3">
          <div className="space-y-0.5">
            {nav.map((item) => {
              const isActive = pathname === item.href || pathname.startsWith(item.href + "/");
              return (
                <Link
                  key={item.href}
                  href={item.href}
                  className={cn(
                    "flex items-center gap-2.5 rounded-md px-2.5 py-1.5 text-sm transition-colors",
                    isActive
                      ? "bg-[var(--dp-surface-2)] text-[var(--dp-ink)]"
                      : "text-[var(--dp-ink-subtle)] hover:bg-[var(--dp-surface-2)] hover:text-[var(--dp-ink)]"
                  )}
                >
                  <item.icon className="h-4 w-4 shrink-0" />
                  <span>{item.label}</span>
                </Link>
              );
            })}
          </div>
        </nav>

        {/* User footer */}
        <div className="border-t border-[var(--dp-hairline)] p-3">
          <div className="flex items-center justify-between gap-2">
            <div className="min-w-0">
              <p className="truncate text-sm font-medium text-[var(--dp-ink)]">{user?.name}</p>
              <p className="truncate text-xs capitalize text-[var(--dp-ink-subtle)]">{portalType}</p>
            </div>
            <button
              onClick={logout}
              title="Sign out"
              className="shrink-0 rounded-md p-1.5 text-[var(--dp-ink-subtle)] hover:bg-[var(--dp-surface-2)] hover:text-[var(--dp-ink)]"
            >
              <LogOut className="h-4 w-4" />
            </button>
          </div>
        </div>
      </aside>

      {/* Main content */}
      <div className="ml-60">
        <main className="p-6">{children}</main>
      </div>
    </div>
  );
}
