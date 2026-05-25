"use client";

import { useState, useEffect } from "react";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { cn } from "@/lib/utils";
import { useAuth } from "@/lib/auth";
import { LayoutDashboard, FolderKanban, Ticket, PlusCircle, LogOut, Menu } from "lucide-react";

interface NavItem {
  label: string;
  href: string;
  icon: React.ElementType;
}

interface SidebarContentProps {
  nav: NavItem[];
  portalType: string;
  user?: { name: string; role_name?: string; avatar_url?: string } | null;
  onLogout: () => void;
  pathname: string;
  base: string;
  onNavClick?: () => void;
}

function PortalSidebarContent({
  nav,
  portalType,
  user,
  onLogout,
  pathname,
  onNavClick,
  base,
}: SidebarContentProps) {
  const initials = user?.name
    ? user.name.split(" ").map((n) => n[0]).join("").slice(0, 2).toUpperCase()
    : "?";

  return (
    <div className="flex h-full w-60 flex-col border-r border-dp-sidebar-border bg-dp-sidebar-bg">
      {/* Brand header */}
      <div className="flex h-14 items-center border-b border-dp-sidebar-border px-4">
        <Link href={`${base}/dashboard`} className="flex items-center gap-3" onClick={onNavClick}>
          <div className="flex h-7 w-7 items-center justify-center rounded-lg bg-dp-primary">
            <span className="text-[11px] font-bold text-white">DP</span>
          </div>
          <div className="min-w-0">
            <p className="truncate text-[13px] font-semibold leading-tight text-white">Dev Portal</p>
            <p className="truncate text-[10px] font-medium uppercase tracking-widest text-dp-sidebar-muted/60 capitalize">
              {portalType}
            </p>
          </div>
        </Link>
      </div>

      {/* Navigation */}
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
                  "group relative flex items-center gap-2.5 rounded-md px-2.5 py-[7px] text-[13px] font-medium transition-colors duration-150",
                  isActive
                    ? "bg-white/10 text-white"
                    : "text-dp-sidebar-muted hover:bg-white/[0.06] hover:text-white"
                )}
              >
                {isActive && (
                  <span className="absolute left-0 top-1/2 h-4 w-0.5 -translate-y-1/2 rounded-r-full bg-dp-primary" />
                )}
                <item.icon
                  className={cn(
                    "h-[15px] w-[15px] shrink-0 transition-opacity",
                    isActive ? "opacity-100" : "opacity-60 group-hover:opacity-90"
                  )}
                />
                <span className="leading-snug">{item.label}</span>
              </Link>
            );
          })}
        </div>
      </nav>

      {/* User section */}
      <div className="shrink-0 border-t border-dp-sidebar-border">
        <div className="flex items-center gap-2.5 px-3 py-3">
          {user?.avatar_url ? (
            <img
              src={user.avatar_url}
              alt={user.name}
              className="h-7 w-7 shrink-0 rounded-full ring-1 ring-white/10"
            />
          ) : (
            <div className="flex h-7 w-7 shrink-0 items-center justify-center rounded-full bg-dp-primary/80 text-[10px] font-bold text-white">
              {initials}
            </div>
          )}
          <div className="min-w-0 flex-1">
            <p className="truncate text-[12px] font-semibold leading-tight text-white">{user?.name}</p>
            <p className="truncate text-[10px] capitalize text-dp-sidebar-muted/60">{portalType}</p>
          </div>
          <button
            onClick={onLogout}
            title="Sign out"
            className="shrink-0 rounded-md p-1.5 text-dp-sidebar-muted/50 transition-colors hover:bg-white/10 hover:text-white"
          >
            <LogOut className="h-3.5 w-3.5" />
          </button>
        </div>
      </div>
    </div>
  );
}

interface PortalShellProps {
  children: React.ReactNode;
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
    user,
    onLogout: logout,
    pathname,
    base,
  };

  return (
    <div className="min-h-screen bg-dp-canvas">
      {/* Desktop sidebar */}
      <aside className="fixed inset-y-0 left-0 z-40 hidden lg:block">
        <PortalSidebarContent {...sidebarProps} />
      </aside>

      {/* Mobile overlay */}
      {sidebarOpen && (
        <div
          className="fixed inset-0 z-40 bg-dp-sidebar-bg/60 backdrop-blur-sm lg:hidden"
          onClick={() => setSidebarOpen(false)}
          aria-hidden="true"
        />
      )}

      {/* Mobile sidebar drawer */}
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
        <header className="sticky top-0 z-30 flex h-14 items-center gap-3 border-b border-dp-hairline bg-dp-canvas px-4 lg:hidden">
          <button
            onClick={() => setSidebarOpen((v) => !v)}
            className="rounded-md p-1.5 text-dp-ink-subtle transition-colors hover:bg-dp-surface-1 hover:text-dp-ink"
            aria-label="Toggle navigation"
          >
            <Menu className="h-5 w-5" />
          </button>
          <div className="flex items-center gap-2.5">
            <div className="flex h-6 w-6 items-center justify-center rounded-lg bg-dp-primary">
              <span className="text-[10px] font-bold text-white">DP</span>
            </div>
            <span className="text-sm font-semibold text-dp-ink">Dev Portal</span>
          </div>
        </header>

        <main className="p-4 sm:p-6">{children}</main>
      </div>
    </div>
  );
}
