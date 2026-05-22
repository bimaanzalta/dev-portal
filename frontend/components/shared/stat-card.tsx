import { cn } from "@/lib/utils";

// TODO: Replace this placeholder style with final design from DESIGN.md
interface StatCardProps {
  label: string;
  value: number | string;
  icon?: React.ReactNode;
  variant?: "default" | "warning" | "error" | "success";
}

export function StatCard({ label, value, icon, variant = "default" }: StatCardProps) {
  return (
    <div className="rounded-lg border border-dp-hairline bg-dp-surface-1 p-4">
      <div className="flex items-center justify-between">
        <p className="text-xs font-medium uppercase tracking-wider text-dp-ink-subtle">{label}</p>
        {icon && (
          <div
            className={cn(
              "flex h-8 w-8 items-center justify-center rounded-md",
              variant === "warning" && "bg-dp-warning/10 text-dp-warning",
              variant === "error" && "bg-dp-error/10 text-dp-error",
              variant === "success" && "bg-dp-success/10 text-dp-success",
              variant === "default" && "bg-dp-primary/10 text-dp-primary"
            )}
          >
            {icon}
          </div>
        )}
      </div>
      <p className="mt-2 text-2xl font-semibold tracking-tight text-dp-ink">{value}</p>
    </div>
  );
}
