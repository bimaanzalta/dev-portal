"use client";

import { useEffect, useState } from "react";
import { CheckCircle, Clock } from "lucide-react";
import api from "@/lib/api";

export default function WaitingApprovalPage() {
  const [approved, setApproved] = useState(false);

  useEffect(() => {
    // Poll /auth/me every 10 s. When the account becomes active the backend
    // also refreshes the JWT cookie automatically (see auth/handler.go Me).
    // We then redirect to the GitHub OAuth login so the user lands with a
    // fresh token that carries their role and active status.
    const check = async () => {
      try {
        const res = await api.get("/auth/me");
        if (res.data?.data?.status === "active") {
          setApproved(true);
        }
      } catch {
        // ignore — keep polling
      }
    };

    check();
    const id = setInterval(check, 10_000);
    return () => clearInterval(id);
  }, []);

  if (approved) {
    return (
      <div className="flex min-h-screen items-center justify-center bg-[var(--dp-canvas)]">
        <div className="max-w-sm text-center">
          <div className="mx-auto mb-4 flex h-14 w-14 items-center justify-center rounded-full bg-dp-tint-mint">
            <CheckCircle className="h-7 w-7 text-dp-brand-green" />
          </div>
          <h1 className="text-lg font-semibold text-[var(--dp-ink)]">Account Approved!</h1>
          <p className="mt-2 text-sm text-[var(--dp-ink-subtle)]">
            Your account has been approved. Click below to continue.
          </p>
          <a
            href={`${process.env.NEXT_PUBLIC_API_URL}/auth/github/login`}
            className="mt-4 inline-block rounded-md bg-[var(--dp-primary)] px-4 py-2 text-sm font-medium text-white hover:opacity-90"
          >
            Continue to Portal
          </a>
        </div>
      </div>
    );
  }

  return (
    <div className="flex min-h-screen items-center justify-center bg-[var(--dp-canvas)]">
      <div className="max-w-sm text-center">
        <div className="mx-auto mb-4 flex h-14 w-14 items-center justify-center rounded-full bg-[var(--dp-surface-2)]">
          <Clock className="h-7 w-7 text-[var(--dp-primary)]" />
        </div>
        <h1 className="text-lg font-semibold text-[var(--dp-ink)]">Waiting for Approval</h1>
        <p className="mt-2 text-sm text-[var(--dp-ink-subtle)]">
          Your account is pending approval from an administrator. This page checks automatically — you will be notified here once approved.
        </p>
      </div>
    </div>
  );
}
