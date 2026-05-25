"use client";

import { Ban } from "lucide-react";

export default function SuspendedPage() {
  return (
    <div className="flex min-h-screen items-center justify-center bg-[var(--dp-canvas)]">
      <div className="max-w-sm text-center">
        <div className="mx-auto mb-4 flex h-14 w-14 items-center justify-center rounded-full bg-dp-tint-peach">
          <Ban className="h-7 w-7 text-dp-warning" />
        </div>
        <h1 className="text-lg font-semibold text-[var(--dp-ink)]">Account Suspended</h1>
        <p className="mt-2 text-sm text-[var(--dp-ink-subtle)]">
          Your account has been suspended. Please contact an administrator for assistance.
        </p>
      </div>
    </div>
  );
}
