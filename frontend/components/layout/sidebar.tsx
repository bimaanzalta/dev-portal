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
} from "lucide-react";

interface NavItem {
  label: string;
  href: string;
  icon: React.ElementType;
  section?: string;
}

// TODO: Replace this placeholder layout with final design from DESIGN.md
export function Sidebar() {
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
    <aside className="fixed left-0 top-0 z-40 flex h-screen w-60 flex-col border-r border-dp-hairline bg-dp-surface-1">
      {/* Brand */}
      <div className="flex h-14 items-center border-b border-dp-hairline px-4">
        <Link href="/dashboard" className="flex items-center gap-2">
          <div className="flex h-7 w-7 items-center justify-center rounded-md bg-dp-primary">
            <span className="text-xs font-bold text-white">DP</span>
          </div>
          <span className="text-sm font-semibold text-dp-ink">Dev Portal</span>
        </Link>
      </div>

      {/* Main navigation */}
      <nav className="flex-1 overflow-y-auto px-2 py-3">
        <div className="space-y-0.5">
          {mainNav.map((item) => {
            const isActive = pathname.startsWith(item.href);
            return (
              <Link
                key={item.href}
                href={item.href}
                className={cn(
                  "flex items-center gap-2.5 rounded-md px-2.5 py-1.5 text-sm transition-colors",
                  isActive
                    ? "bg-dp-surface-2 text-dp-ink"
                    : "text-dp-ink-subtle hover:bg-dp-surface-2 hover:text-dp-ink"
                )}
              >
                <item.icon className="h-4 w-4 shrink-0" />
                <span>{item.label}</span>
              </Link>
            );
          })}
        </div>

        {/* Future modules */}
        <div className="mt-6 border-t border-dp-hairline pt-4">
          <p className="mb-2 px-2.5 text-xs font-medium uppercase tracking-wider text-dp-ink-tertiary">
            Coming Soon
          </p>
          <div className="space-y-0.5">
            {futureNav.map((item) => (
              <Link
                key={item.href}
                href={item.href}
                className="flex items-center gap-2.5 rounded-md px-2.5 py-1.5 text-sm text-dp-ink-tertiary hover:bg-dp-surface-2 hover:text-dp-ink-subtle transition-colors"
              >
                <item.icon className="h-4 w-4 shrink-0" />
                <span>{item.label}</span>
              </Link>
            ))}
          </div>
        </div>
      </nav>
    </aside>
  );
}
