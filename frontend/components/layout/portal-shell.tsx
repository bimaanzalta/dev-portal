"use client";

import { useState, useEffect } from "react";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { cn } from "@/lib/utils";
import { useAuth } from "@/lib/auth";
import { LayoutDashboard, FolderKanban, Ticket, PlusCircle, LogOut, Menu } from "lucide-react";

// TODO: Replace this placeholder layout with final design from DESIGN.md

interface NavItem {
  label: string;
  href: string;
  icon: React.ElementType;
}

interface SidebarContentProps {
  nav: NavItem[];
  portalType: string;
  userName?: string;
  onLogout: () => void;
  pathname: string;
  base: string;
  onNavClick?: () => void;
}

function PortalSidebarContent({
  nav,
  portalType,
  userName,
  onLogout,
  pathname,
  base,
  onNavClick,
}: SidebarContentProps) {
  return (
    <div className="flex h-full w-60 flex-col border-r border-[var(--dp-hairline)] bg-[var(--dp-surface-1)]">
      <div className="flex h-14 items-center border-b border-[var(--dp-hairline)] px-4">
        <Link href={`${base}/dashboard`} className="flex items-center gap-2" onClick={onNavClick}>
          <div className="flex h-7 w-7 items-center justify-center rounded-md bg-[var(--dp-primary)]">
            <span className="text-xs font-bold text-white">DP</span>
          </div>
          <span className="text-sm font-semibold text-[var(--dp-ink)]">Dev Portal</span>
        </Link>
      </div>

      <nav className="flex-1 overflow-y-auto px-2 py-3">
        <div className="space-y-0.5">
          {nav.map((item) => {
            const isActive =
              pathname === item.href || pathname.startsWith(item.href + "/");
            return (
              <Link
                key={item.href}
                href={item.href}
                onClick={onNavClick}
                className={cn(
                  "flex items-center gap-2.5 rounded-md px-2.5 py-2 text-sm transition-colors",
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

      <div className="border-t border-[var(--dp-hairline)] p-3">
        <div className="flex items-center justify-between gap-2">
          <div className="min-w-0">
            <p className="truncate text-sm font-medium text-[var(--dp-ink)]">{userName}</p>
            <p className="truncate text-xs capitalize text-[var(--dp-ink-subtle)]">{portalType}</p>
          </div>
          <button
            onClick={onLogout}
            title="Sign out"
            className="shrink-0 rounded-md p-1.5 text-[var(--dp-ink-subtle)] hover:bg-[var(--dp-surface-2)] hover:text-[var(--dp-ink)]"
          >
            <LogOut className="h-4 w-4" />
          </button>
        </div>
      </div>
    </div>
  );
}

interface PortalShellProps {
  children: React.ReactNode;
  /** "client" or "reporter" */
  portalType: "client" | "reporter";
}

export function PortalShell({ children, portalType }: PortalShellProps) {
  const pathname = usePathname();
  const { user, logout } = useAuth();
  const base = `/${portalType}`;
  const [sidebarOpen, setSidebarOpen] = useState(false);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") setSidebarOpen(false);
    };
    document.addEventListener("keydown", onKey);
    return () => document.removeEventListener("keydown", onKey);
  }, []);

  const nav: NavItem[] = [
    { label: "Dashboard", href: `${base}/dashboard`, icon: LayoutDashboard },
    { label: "Projects", href: `${base}/projects`, icon: FolderKanban },
    { label: "Tickets", href: `${base}/tickets`, icon: Ticket },
    { label: "Create Ticket", href: `${base}/tickets/create`, icon: PlusCircle },
  ];

  const sidebarProps: SidebarContentProps = {
    nav,
    portalType,
    userName: user?.name,
    onLogout: logout,
    pathname,
    base,
  };

  return (
    <div className="min-h-screen bg-[var(--dp-canvas)]">
      {/* Desktop persistent sidebar */}
      <aside className="fixed inset-y-0 left-0 z-40 hidden lg:block">
        <PortalSidebarContent {...sidebarProps} />
      </aside>

      {/* Mobile/tablet overlay */}
      {sidebarOpen && (
        <div
          className="fixed inset-0 z-40 bg-black/60 lg:hidden"
          onClick={() => setSidebarOpen(false)}
          aria-hidden="true"
        />
      )}

      {/* Mobile/tablet sidebar drawer */}
      <div
        className={cn(
          "fixed inset-y-0 left-0 z-50 transition-transform duration-200 ease-in-out lg:hidden",
          sidebarOpen ? "translate-x-0" : "-translate-x-full"
        )}
        aria-hidden={!sidebarOpen}
      >
        <PortalSidebarContent
          {...sidebarProps}
          onNavClick={() => setSidebarOpen(false)}
        />
      </div>

      {/* Main content */}
      <div className="lg:ml-60">
        {/* Mobile topbar */}
        <header className="sticky top-0 z-30 flex h-14 items-center border-b border-[var(--dp-hairline)] bg-[var(--dp-surface-1)]/80 px-4 backdrop-blur-sm lg:hidden">
          <button
            onClick={() => setSidebarOpen((v) => !v)}
            className="rounded-md p-2 text-[var(--dp-ink-subtle)] hover:bg-[var(--dp-surface-2)] hover:text-[var(--dp-ink)] transition-colors"
            aria-label="Toggle navigation"
          >
            <Menu className="h-5 w-5" />
          </button>
          <div className="ml-3 flex items-center gap-2">
            <div className="flex h-6 w-6 items-center justify-center rounded-md bg-[var(--dp-primary)]">
              <span className="text-[10px] font-bold text-white">DP</span>
            </div>
            <span className="text-sm font-semibold text-[var(--dp-ink)]">Dev Portal</span>
          </div>
        </header>

        <main className="p-4 sm:p-6">{children}</main>
      </div>
    </div>
  );
}
