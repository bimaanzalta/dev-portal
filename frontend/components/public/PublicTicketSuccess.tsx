// TODO: Replace this placeholder style with final design from DESIGN.md.
interface Props {
  ticketNumber: string;
  successMessage?: string;
  onReset: () => void;
}

export function PublicTicketSuccess({ ticketNumber, successMessage, onReset }: Props) {
  return (
    <div className="rounded-lg border border-[var(--dp-hairline)] bg-[var(--dp-surface-1)] p-8 text-center">
      <div className="mx-auto mb-4 flex h-12 w-12 items-center justify-center rounded-full bg-dp-tint-mint text-dp-success text-2xl">
        ✓
      </div>
      <h2 className="mb-2 text-lg font-semibold text-[var(--dp-ink)]">
        {successMessage ?? "Your ticket has been submitted!"}
      </h2>
      <p className="mb-6 text-sm text-[var(--dp-ink-subtle)]">
        Ticket number: <span className="font-mono font-medium text-[var(--dp-ink)]">{ticketNumber}</span>
      </p>
      <button
        onClick={onReset}
        className="rounded-md border border-[var(--dp-hairline)] px-4 py-2 text-sm text-[var(--dp-ink-subtle)] hover:text-[var(--dp-ink)]"
      >
        Submit another
      </button>
    </div>
  );
}
