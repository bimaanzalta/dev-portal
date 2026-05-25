"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { cn } from "@/lib/utils";
import { useAuth } from "@/lib/auth";
import { canManageSettings, canViewWorkload, isInternalUser } from "@/lib/permissions";
import {
  LayoutDashboard,
  FolderKanban,
  Ticket,
  ListTodo,
  Users,
  BarChart3,
  Settings,
  FileText,
  Server,
  Rocket,
  Code2,
  BookOpen,
  GraduationCap,
  AlertTriangle,
  ClipboardList,
  CheckSquare,
  ChevronLeft,
  ChevronRight,
  LogOut,
  X,
} from "lucide-react";

interface NavItem {
  label: string;
  href: string;
  icon: React.ElementType;
}

interface NavSection {
  label?: string;
  items: NavItem[];
}

interface SidebarProps {
  onNavClick?: () => void;
  collapsed?: boolean;
  onToggleCollapse?: () => void;
}

export function Sidebar({ onNavClick, collapsed = false, onToggleCollapse }: SidebarProps) {
  const pathname = usePathname();
  const { user, logout } = useAuth();
  const roleSlug = user?.role_slug;

  const sections: NavSection[] = [
    {
      items: [
        { label: "Dashboard", href: "/dashboard", icon: LayoutDashboard },
        { label: "Projects", href: "/projects", icon: FolderKanban },
        { label: "Tickets", href: "/tickets", icon: Ticket },
        { label: "My Tickets", href: "/my-tickets", icon: ListTodo },
      ],
    },
    ...(isInternalUser(roleSlug)
      ? [
          {
            label: "Tasks",
            items: [
              { label: "All Tasks", href: "/tasks", icon: ClipboardList },
              { label: "My Tasks", href: "/my-tasks", icon: CheckSquare },
            ],
          },
        ]
      : []),
    ...((canViewWorkload(roleSlug) || canManageSettings(roleSlug))
      ? [
          {
            label: "Management",
            items: [
              ...(canViewWorkload(roleSlug)
                ? [
                    { label: "Developers", href: "/developers", icon: Users },
                    { label: "Reports", href: "/reports/performance", icon: BarChart3 },
                  ]
                : []),
              ...(canManageSettings(roleSlug)
                ? [{ label: "Settings", href: "/settings/users", icon: Settings }]
                : []),
            ],
          },
        ]
      : []),
  ];

  const futureNav: NavItem[] = [
    { label: "Documentation", href: "/docs", icon: FileText },
    { label: "Service Catalog", href: "/service-catalog", icon: Server },
    { label: "Deployments", href: "/deployments", icon: Rocket },
    { label: "API Docs", href: "/api-docs", icon: Code2 },
    { label: "Playbooks", href: "/playbooks", icon: BookOpen },
    { label: "Onboarding", href: "/onboarding", icon: GraduationCap },
    { label: "Incidents", href: "/incidents", icon: AlertTriangle },
  ];

  const initials = user?.name
    ? user.name
        .split(" ")
        .map((n) => n[0])
        .join("")
        .slice(0, 2)
        .toUpperCase()
    : "?";

  return (
    <aside
      className={cn(
        "fixed left-0 top-0 z-40 flex h-screen flex-col transition-[width] duration-200 ease-in-out",
        "border-r border-dp-sidebar-border bg-dp-sidebar-bg",
        collapsed ? "w-16" : "w-60"
      )}
    >
      {/* ── Brand header ── */}
      <div
        className={cn(
          "flex h-14 shrink-0 items-center border-b border-dp-sidebar-border",
          collapsed ? "justify-center px-2" : "px-4"
        )}
      >
        <Link
          href="/dashboard"
          onClick={onNavClick}
          title="Dev Portal"
          className={cn(
            "flex min-w-0 items-center",
            collapsed ? "justify-center" : "flex-1 gap-3 overflow-hidden"
          )}
        >
          <div className="flex h-7 w-7 shrink-0 items-center justify-center rounded-lg bg-dp-primary">
            <span className="text-[11px] font-bold leading-none text-white">DP</span>
          </div>
          {!collapsed && (
            <div className="min-w-0">
              <p className="truncate text-[13px] font-semibold leading-tight text-white">
                Dev Portal
              </p>
              <p className="truncate text-[10px] font-medium uppercase tracking-widest text-dp-sidebar-muted/60">
                Engineering
              </p>
            </div>
          )}
        </Link>

        {/* Mobile close button */}
        {onNavClick && !onToggleCollapse && (
          <button
            onClick={onNavClick}
            className="ml-auto shrink-0 rounded-md p-1.5 text-dp-sidebar-muted transition-colors hover:bg-white/10 hover:text-white"
            aria-label="Close navigation"
          >
            <X className="h-4 w-4" />
          </button>
        )}
      </div>

      {/* ── Navigation ── */}
      <nav className="flex-1 overflow-y-auto py-3 px-2">
        <div className="space-y-5">
          {sections.map((section, si) => (
            <div key={si}>
              {section.label && !collapsed && (
                <p className="mb-1.5 px-2.5 text-[10px] font-semibold uppercase tracking-widest text-dp-sidebar-muted/40 select-none">
                  {section.label}
                </p>
              )}
              <div className="space-y-0.5">
                {section.items.map((item) => {
                  const isActive =
                    pathname === item.href ||
                    (item.href !== "/dashboard" && pathname.startsWith(item.href + "/"));
                  return (
                    <Link
                      key={item.href}
                      href={item.href}
                      onClick={onNavClick}
                      title={collapsed ? item.label : undefined}
                      className={cn(
                        "group relative flex items-center rounded-md transition-colors duration-150",
                        collapsed ? "justify-center px-2.5 py-2" : "gap-2.5 px-2.5 py-[7px]",
                        isActive
                          ? "bg-white/10 text-white"
                          : "text-dp-sidebar-muted hover:bg-white/[0.06] hover:text-white"
                      )}
                    >
                      {/* Left accent bar on active */}
                      {isActive && !collapsed && (
                        <span className="absolute left-0 top-1/2 h-4 w-0.5 -translate-y-1/2 rounded-r-full bg-dp-primary" />
                      )}
                      <item.icon
                        className={cn(
                          "h-[15px] w-[15px] shrink-0 transition-opacity",
                          isActive ? "opacity-100" : "opacity-60 group-hover:opacity-90"
                        )}
                      />
                      {!collapsed && (
                        <span className="text-[13px] font-medium leading-snug">{item.label}</span>
                      )}
                    </Link>
                  );
                })}
              </div>
            </div>
          ))}
        </div>

        {/* Future modules */}
        {!collapsed && (
          <div className="mt-5 border-t border-dp-sidebar-border pt-4">
            <p className="mb-1.5 px-2.5 text-[10px] font-semibold uppercase tracking-widest text-dp-sidebar-muted/30 select-none">
              Coming Soon
            </p>
            <div className="space-y-0.5">
              {futureNav.map((item) => (
                <Link
                  key={item.href}
                  href={item.href}
                  onClick={onNavClick}
                  className="group flex items-center gap-2.5 rounded-md px-2.5 py-[7px] text-[13px] font-medium text-dp-sidebar-muted/30 transition-colors hover:bg-white/[0.04] hover:text-dp-sidebar-muted/60"
                >
                  <item.icon className="h-[15px] w-[15px] shrink-0 opacity-40 group-hover:opacity-60" />
                  <span>{item.label}</span>
                </Link>
              ))}
            </div>
          </div>
        )}
      </nav>

      {/* ── User section ── */}
      <div className="shrink-0 border-t border-dp-sidebar-border">
        {collapsed ? (
          /* Collapsed: stacked avatar + logout */
          <div className="flex flex-col items-center gap-1 px-2 py-3">
            {user?.avatar_url ? (
              <img
                src={user.avatar_url}
                alt={user.name}
                title={user.name}
                className="h-7 w-7 rounded-full ring-1 ring-white/10"
              />
            ) : (
              <div
                title={user?.name}
                className="flex h-7 w-7 items-center justify-center rounded-full bg-dp-primary/80 text-[10px] font-bold text-white"
              >
                {initials}
              </div>
            )}
            <button
              onClick={logout}
              title="Sign out"
              className="rounded-md p-1.5 text-dp-sidebar-muted/50 transition-colors hover:bg-white/10 hover:text-white"
            >
              <LogOut className="h-3.5 w-3.5" />
            </button>
          </div>
        ) : (
          /* Expanded: full user row */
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
              <p className="truncate text-[12px] font-semibold leading-tight text-white">
                {user?.name}
              </p>
              <p className="truncate text-[10px] text-dp-sidebar-muted/60">{user?.role_name}</p>
            </div>
            <button
              onClick={logout}
              title="Sign out"
              className="shrink-0 rounded-md p-1.5 text-dp-sidebar-muted/50 transition-colors hover:bg-white/10 hover:text-white"
            >
              <LogOut className="h-3.5 w-3.5" />
            </button>
          </div>
        )}

        {/* Collapse toggle — desktop only */}
        {onToggleCollapse && (
          <div className="border-t border-dp-sidebar-border/50 px-2 py-1.5">
            <button
              onClick={onToggleCollapse}
              title={collapsed ? "Expand sidebar" : "Collapse sidebar"}
              className={cn(
                "flex w-full items-center rounded-md px-2 py-1.5 text-[11px] font-medium text-dp-sidebar-muted/40 transition-colors hover:bg-white/[0.06] hover:text-dp-sidebar-muted/70",
                collapsed ? "justify-center" : "gap-2"
              )}
            >
              {collapsed ? (
                <ChevronRight className="h-3.5 w-3.5" />
              ) : (
                <>
                  <ChevronLeft className="h-3.5 w-3.5" />
                  <span>Collapse</span>
                </>
              )}
            </button>
          </div>
        )}
      </div>
    </aside>
  );
}
