// TODO: Replace this placeholder style with final design from DESIGN.md.
import type { ReactNode } from "react";

interface Props {
  children: ReactNode;
}

export function PublicProjectLayout({ children }: Props) {
  return (
    <div className="min-h-screen bg-[var(--dp-bg)] text-[var(--dp-ink)]">
      <header className="border-b border-[var(--dp-hairline)] bg-[var(--dp-surface-1)]">
        <div className="mx-auto max-w-2xl px-4 py-4">
          <p className="text-sm font-semibold text-[var(--dp-ink)]">Dev Portal</p>
        </div>
      </header>
      <main className="mx-auto max-w-2xl px-4 py-10">{children}</main>
    </div>
  );
}
