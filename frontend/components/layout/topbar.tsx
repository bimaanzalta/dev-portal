"use client";

import { Menu } from "lucide-react";
import { usePathname } from "next/navigation";

interface TopbarProps {
  onMenuClick?: () => void;
}

const PAGE_TITLES: Record<string, string> = {
  "/dashboard": "Dashboard",
  "/projects": "Projects",
  "/tickets": "Tickets",
  "/my-tickets": "My Tickets",
  "/tasks": "Developer Tasks",
  "/my-tasks": "My Tasks",
  "/developers": "Developers",
  "/reports/performance": "Performance Report",
  "/settings/users": "Settings",
  "/settings/users/pending": "Pending Approvals",
  "/settings/discord": "Discord Settings",
};

function getPageTitle(pathname: string): string {
  if (PAGE_TITLES[pathname]) return PAGE_TITLES[pathname];
  for (const [key, title] of Object.entries(PAGE_TITLES)) {
    if (pathname.startsWith(key + "/")) return title;
  }
  return "Dev Portal";
}

export function Topbar({ onMenuClick }: TopbarProps) {
  const pathname = usePathname();
  const pageTitle = getPageTitle(pathname);

  return (
    <header className="sticky top-0 z-30 flex h-14 items-center gap-3 border-b border-dp-hairline bg-dp-canvas px-4">
      {/* Mobile hamburger */}
      {onMenuClick && (
        <button
          onClick={onMenuClick}
          className="shrink-0 rounded-md p-1.5 text-dp-ink-subtle transition-colors hover:bg-dp-surface-1 hover:text-dp-ink lg:hidden"
          aria-label="Toggle navigation"
        >
          <Menu className="h-5 w-5" />
        </button>
      )}

      {/* Mobile: logo text */}
      <span className="text-sm font-semibold text-dp-ink lg:hidden">{pageTitle}</span>

      {/* Desktop: breadcrumb-style page title */}
      <span className="hidden text-sm font-semibold text-dp-ink lg:block">{pageTitle}</span>
    </header>
  );
}
