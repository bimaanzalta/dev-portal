// TODO: Replace this placeholder style with final design from DESIGN.md
interface PageHeaderProps {
  title: string;
  description?: string;
  action?: React.ReactNode;
}

export function PageHeader({ title, description, action }: PageHeaderProps) {
  return (
    <div className="mb-6 flex items-center justify-between">
      <div>
        <h1 className="text-xl font-semibold tracking-tight text-dp-ink">{title}</h1>
        {description && <p className="mt-1 text-sm text-dp-ink-subtle">{description}</p>}
      </div>
      {action && <div>{action}</div>}
    </div>
  );
}
