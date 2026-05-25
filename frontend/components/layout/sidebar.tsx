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
  X,
} from "lucide-react";

interface NavItem {
  label: string;
  href: string;
  icon: React.ElementType;
}

interface SidebarProps {
  onNavClick?: () => void;
  collapsed?: boolean;
  onToggleCollapse?: () => void;
}

// TODO: Replace this placeholder layout with final design from DESIGN.md
export function Sidebar({ onNavClick, collapsed = false, onToggleCollapse }: SidebarProps) {
  const pathname = usePathname();
  const { user } = useAuth();
  const roleSlug = user?.role_slug;

  const mainNav: NavItem[] = [
    { label: "Dashboard", href: "/dashboard", icon: LayoutDashboard },
    { label: "Projects", href: "/projects", icon: FolderKanban },
    { label: "Tickets", href: "/tickets", icon: Ticket },
    { label: "My Tickets", href: "/my-tickets", icon: ListTodo },
    ...(isInternalUser(roleSlug) ? [{ label: "Developer Tasks", href: "/tasks", icon: ClipboardList }] : []),
    ...(isInternalUser(roleSlug) ? [{ label: "My Tasks", href: "/my-tasks", icon: CheckSquare }] : []),
    ...(canViewWorkload(roleSlug) ? [{ label: "Developers", href: "/developers", icon: Users }] : []),
    ...(canViewWorkload(roleSlug) ? [{ label: "Reports", href: "/reports/performance", icon: BarChart3 }] : []),
    ...(canManageSettings(roleSlug) ? [{ label: "Settings", href: "/settings/users", icon: Settings }] : []),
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

  return (
    <aside
      className={cn(
        "fixed left-0 top-0 z-40 flex h-screen flex-col border-r border-dp-hairline bg-dp-surface-1 transition-[width] duration-200 ease-in-out",
        collapsed ? "w-16" : "w-60"
      )}
    >
      {/* Brand */}
      <div className="flex h-14 shrink-0 items-center border-b border-dp-hairline px-3">
        <Link
          href="/dashboard"
          onClick={onNavClick}
          title="Dev Portal"
          className={cn(
            "flex items-center gap-2 min-w-0",
            collapsed ? "justify-center w-full" : "flex-1 overflow-hidden"
          )}
        >
          <div className="flex h-7 w-7 shrink-0 items-center justify-center rounded-md bg-dp-primary">
            <span className="text-xs font-bold text-white">DP</span>
          </div>
          {!collapsed && (
            <span className="truncate text-sm font-semibold text-dp-ink">Dev Portal</span>
          )}
        </Link>
        {/* Close button — mobile drawer only */}
        {onNavClick && !onToggleCollapse && (
          <button
            onClick={onNavClick}
            className="ml-auto shrink-0 rounded-md p-1.5 text-dp-ink-subtle hover:bg-dp-surface-2 hover:text-dp-ink transition-colors"
            aria-label="Close navigation"
          >
            <X className="h-4 w-4" />
          </button>
        )}
      </div>

      {/* Main navigation */}
      <nav className="flex-1 overflow-y-auto px-2 py-3">
        <div className="space-y-0.5">
          {mainNav.map((item) => {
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
                  "flex items-center rounded-md px-2.5 py-2 text-sm transition-colors",
                  collapsed ? "justify-center" : "gap-2.5",
                  isActive
                    ? "bg-dp-surface-2 text-dp-ink"
                    : "text-dp-ink-subtle hover:bg-dp-surface-2 hover:text-dp-ink"
                )}
              >
                <item.icon className="h-4 w-4 shrink-0" />
                {!collapsed && <span>{item.label}</span>}
              </Link>
            );
          })}
        </div>

        {/* Future modules — hidden when collapsed */}
        {!collapsed && (
          <div className="mt-6 border-t border-dp-hairline pt-4">
            <p className="mb-2 px-2.5 text-xs font-medium uppercase tracking-wider text-dp-ink-tertiary">
              Coming Soon
            </p>
            <div className="space-y-0.5">
              {futureNav.map((item) => (
                <Link
                  key={item.href}
                  href={item.href}
                  onClick={onNavClick}
                  className="flex items-center gap-2.5 rounded-md px-2.5 py-2 text-sm text-dp-ink-tertiary hover:bg-dp-surface-2 hover:text-dp-ink-subtle transition-colors"
                >
                  <item.icon className="h-4 w-4 shrink-0" />
                  <span>{item.label}</span>
                </Link>
              ))}
            </div>
          </div>
        )}
      </nav>

      {/* Collapse toggle — desktop only (hidden on mobile drawer) */}
      {onToggleCollapse && (
        <div className="shrink-0 border-t border-dp-hairline p-2">
          <button
            onClick={onToggleCollapse}
            title={collapsed ? "Expand sidebar" : "Collapse sidebar"}
            className={cn(
              "flex w-full items-center rounded-md px-2 py-2 text-sm text-dp-ink-subtle hover:bg-dp-surface-2 hover:text-dp-ink transition-colors",
              collapsed ? "justify-center" : "gap-2"
            )}
          >
            {collapsed ? (
              <ChevronRight className="h-4 w-4 shrink-0" />
            ) : (
              <>
                <ChevronLeft className="h-4 w-4 shrink-0" />
                <span>Collapse</span>
              </>
            )}
          </button>
        </div>
      )}
    </aside>
  );
}
