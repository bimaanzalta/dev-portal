// TODO: Replace this placeholder style with final design from DESIGN.md
interface EmptyStateProps {
  title: string;
  description?: string;
  action?: React.ReactNode;
  icon?: React.ReactNode;
}

export function EmptyState({ title, description, action, icon }: EmptyStateProps) {
  return (
    <div className="flex flex-col items-center justify-center rounded-lg border border-dashed border-dp-hairline bg-dp-surface-1/50 py-12 text-center">
      {icon && <div className="mb-3 text-dp-ink-tertiary">{icon}</div>}
      <h3 className="text-sm font-medium text-dp-ink">{title}</h3>
      {description && <p className="mt-1 text-sm text-dp-ink-subtle">{description}</p>}
      {action && <div className="mt-4">{action}</div>}
    </div>
  );
}
