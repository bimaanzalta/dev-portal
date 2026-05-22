"use client";

import { useAuth } from "@/lib/auth";
import { LogOut } from "lucide-react";

// TODO: Replace this placeholder layout with final design from DESIGN.md
export function Topbar() {
  const { user, logout } = useAuth();

  return (
    <header className="sticky top-0 z-30 flex h-14 items-center justify-between border-b border-dp-hairline bg-dp-surface-1/80 px-6 backdrop-blur-sm">
      <div />
      <div className="flex items-center gap-3">
        {user && (
          <>
            <div className="text-right">
              <p className="text-sm font-medium text-dp-ink">{user.name}</p>
              <p className="text-xs text-dp-ink-subtle">{user.role_name}</p>
            </div>
            {user.avatar_url && (
              <img
                src={user.avatar_url}
                alt={user.name}
                className="h-8 w-8 rounded-full border border-dp-hairline"
              />
            )}
            <button
              onClick={logout}
              className="ml-2 rounded-md p-1.5 text-dp-ink-subtle hover:bg-dp-surface-2 hover:text-dp-ink transition-colors"
              title="Logout"
            >
              <LogOut className="h-4 w-4" />
            </button>
          </>
        )}
      </div>
    </header>
  );
}
