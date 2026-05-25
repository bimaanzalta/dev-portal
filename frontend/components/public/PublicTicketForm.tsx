"use client";

// TODO: Replace this placeholder style with final design from DESIGN.md.
import { useState, useRef } from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { publicTicketSchema, type PublicTicketFormValues } from "@/features/public/schemas";
import { submitPublicTicket } from "@/features/public/api";
import { TICKET_TYPES, TICKET_TYPE_LABELS } from "@/lib/constants";
import { PublicTicketSuccess } from "./PublicTicketSuccess";
import type { PublicProject } from "@/features/public/types";

interface Props {
  project: PublicProject;
}

export function PublicTicketForm({ project }: Props) {
  const [files, setFiles] = useState<File[]>([]);
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState("");
  const [result, setResult] = useState<{ ticketNumber: string; successMessage?: string } | null>(null);
  const fileRef = useRef<HTMLInputElement>(null);

  const {
    register,
    handleSubmit,
    reset,
    formState: { errors },
  } = useForm<PublicTicketFormValues>({
    resolver: zodResolver(publicTicketSchema),
  });

  const onSubmit = async (values: PublicTicketFormValues) => {
    setSubmitting(true);
    setError("");
    try {
      const res = await submitPublicTicket(project.slug, values, files);
      setResult({ ticketNumber: res.ticket_number, successMessage: res.success_message });
    } catch (err: unknown) {
      setError((err as Error).message ?? "Submission failed. Please try again.");
    } finally {
      setSubmitting(false);
    }
  };

  const handleReset = () => {
    setResult(null);
    setFiles([]);
    reset();
  };

  if (result) {
    return (
      <PublicTicketSuccess
        ticketNumber={result.ticketNumber}
        successMessage={result.successMessage}
        onReset={handleReset}
      />
    );
  }

  const inputCls =
    "w-full rounded-md border border-[var(--dp-hairline)] bg-[var(--dp-surface-2)] px-3 py-2 text-sm text-[var(--dp-ink)] placeholder:text-[var(--dp-ink-tertiary)] focus:border-[var(--dp-primary)] focus:outline-none";
  const errorCls = "mt-1 text-xs text-dp-error";

  return (
    <div>
      <h1 className="mb-1 text-xl font-semibold text-[var(--dp-ink)]">
        {project.title ?? `Submit a ticket — ${project.name}`}
      </h1>
      {project.description && (
        <p className="mb-6 text-sm text-[var(--dp-ink-subtle)]">{project.description}</p>
      )}

      {error && (
        <div className="mb-4 rounded-md border border-red-800 bg-red-900/20 px-4 py-3 text-sm text-dp-error/80">
          {error}
        </div>
      )}

      <form onSubmit={handleSubmit(onSubmit)} className="space-y-5 rounded-lg border border-[var(--dp-hairline)] bg-[var(--dp-surface-1)] p-4 sm:p-6">
        {/* Honeypot — hidden from real users */}
        <input type="text" {...register("website_url")} style={{ display: "none" }} tabIndex={-1} autoComplete="off" />

        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <div>
            <label className="mb-1 block text-xs font-medium text-[var(--dp-ink-subtle)]">Your Name *</label>
            <input {...register("reporter_name")} className={inputCls} placeholder="Full name" />
            {errors.reporter_name && <p className={errorCls}>{errors.reporter_name.message}</p>}
          </div>
          <div>
            <label className="mb-1 block text-xs font-medium text-[var(--dp-ink-subtle)]">Email *</label>
            <input {...register("reporter_email")} type="email" className={inputCls} placeholder="you@example.com" />
            {errors.reporter_email && <p className={errorCls}>{errors.reporter_email.message}</p>}
          </div>
        </div>

        <div>
          <label className="mb-1 block text-xs font-medium text-[var(--dp-ink-subtle)]">Phone</label>
          <input {...register("reporter_phone")} type="tel" className={inputCls} placeholder="Optional" />
        </div>

        <div>
          <label className="mb-1 block text-xs font-medium text-[var(--dp-ink-subtle)]">Subject *</label>
          <input {...register("title")} className={inputCls} placeholder="Brief summary of the issue" />
          {errors.title && <p className={errorCls}>{errors.title.message}</p>}
        </div>

        <div>
          <label className="mb-1 block text-xs font-medium text-[var(--dp-ink-subtle)]">Type *</label>
          <select {...register("type")} className={inputCls} defaultValue="">
            <option value="" disabled>Select type...</option>
            {TICKET_TYPES.map((t) => (
              <option key={t} value={t}>{TICKET_TYPE_LABELS[t]}</option>
            ))}
          </select>
          {errors.type && <p className={errorCls}>{errors.type.message}</p>}
        </div>

        <div>
          <label className="mb-1 block text-xs font-medium text-[var(--dp-ink-subtle)]">Description *</label>
          <textarea
            {...register("description")}
            rows={5}
            className={inputCls}
            placeholder="Describe the issue in detail. Include steps to reproduce if applicable."
          />
          {errors.description && <p className={errorCls}>{errors.description.message}</p>}
        </div>

        <div>
          <label className="mb-1 block text-xs font-medium text-[var(--dp-ink-subtle)]">Attachments</label>
          <input
            ref={fileRef}
            type="file"
            multiple
            className="hidden"
            onChange={(e) => {
              if (e.target.files) setFiles(Array.from(e.target.files));
            }}
          />
          <button
            type="button"
            onClick={() => fileRef.current?.click()}
            className="rounded-md border border-dashed border-[var(--dp-hairline)] px-4 py-3 text-sm text-[var(--dp-ink-subtle)] hover:border-[var(--dp-primary)] hover:text-[var(--dp-ink)] w-full text-center"
          >
            {files.length > 0 ? `${files.length} file(s) selected` : "Click to attach files"}
          </button>
          {files.length > 0 && (
            <ul className="mt-2 space-y-1">
              {files.map((f, i) => (
                <li key={i} className="flex items-center justify-between text-xs text-[var(--dp-ink-muted)]">
                  <span className="truncate">{f.name}</span>
                  <button
                    type="button"
                    onClick={() => setFiles((prev) => prev.filter((_, idx) => idx !== i))}
                    className="ml-2 text-dp-error hover:text-dp-error/80"
                  >
                    ×
                  </button>
                </li>
              ))}
            </ul>
          )}
        </div>

        <div className="flex justify-end pt-2">
          <button
            type="submit"
            disabled={submitting}
            className="w-full rounded-md bg-[var(--dp-primary)] px-6 py-2 text-sm font-medium text-white hover:bg-[var(--dp-primary-hover)] disabled:opacity-50 sm:w-auto"
          >
            {submitting ? "Submitting..." : "Submit Ticket"}
          </button>
        </div>
      </form>
    </div>
  );
}
