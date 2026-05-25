import { cn } from "@/lib/utils";

interface StatCardProps {
  label: string;
  value: number | string;
  icon?: React.ReactNode;
  variant?: "default" | "warning" | "error" | "success";
}

export function StatCard({ label, value, icon, variant = "default" }: StatCardProps) {
  return (
    <div className="rounded-xl border border-dp-hairline bg-dp-canvas p-5 shadow-sm">
      <div className="flex items-start justify-between gap-3">
        <p className="text-xs font-semibold uppercase tracking-wider text-dp-ink-subtle">{label}</p>
        {icon && (
          <div
            className={cn(
              "flex h-8 w-8 shrink-0 items-center justify-center rounded-lg",
              variant === "warning" && "bg-dp-tint-peach text-dp-brand-orange",
              variant === "error" && "bg-dp-tint-rose text-dp-error",
              variant === "success" && "bg-dp-tint-mint text-dp-brand-green",
              variant === "default" && "bg-dp-tint-lavender text-dp-primary"
            )}
          >
            {icon}
          </div>
        )}
      </div>
      <p className="mt-3 text-2xl font-semibold tracking-tight text-dp-ink">{value}</p>
    </div>
  );
}
