"use client";

import { XCircle } from "lucide-react";

export default function RejectedPage() {
  return (
    <div className="flex min-h-screen items-center justify-center bg-[var(--dp-canvas)]">
      <div className="max-w-sm text-center">
        <div className="mx-auto mb-4 flex h-14 w-14 items-center justify-center rounded-full bg-dp-tint-rose">
          <XCircle className="h-7 w-7 text-dp-error" />
        </div>
        <h1 className="text-lg font-semibold text-[var(--dp-ink)]">Account Rejected</h1>
        <p className="mt-2 text-sm text-[var(--dp-ink-subtle)]">
          Your account request has been rejected. Please contact an administrator if you believe this is an error.
        </p>
      </div>
    </div>
  );
}
