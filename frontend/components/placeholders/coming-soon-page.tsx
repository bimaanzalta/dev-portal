import { Construction } from "lucide-react";

// TODO: Replace this placeholder style with final design from DESIGN.md
interface ComingSoonPageProps {
  title: string;
  description?: string;
}

export function ComingSoonPage({ title, description }: ComingSoonPageProps) {
  return (
    <div className="flex min-h-[60vh] flex-col items-center justify-center text-center">
      <div className="mb-4 flex h-16 w-16 items-center justify-center rounded-2xl bg-dp-surface-2 text-dp-ink-subtle">
        <Construction className="h-8 w-8" />
      </div>
      <h1 className="text-xl font-semibold text-dp-ink">{title}</h1>
      <p className="mt-2 max-w-md text-sm text-dp-ink-subtle">
        {description || "This module is coming soon. Stay tuned for updates."}
      </p>
      <div className="mt-4 rounded-full bg-dp-surface-2 px-3 py-1 text-xs font-medium text-dp-ink-subtle">
        Planned Feature
      </div>
    </div>
  );
}
