"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { useQuery } from "@tanstack/react-query";
import api from "@/lib/api";
import { PageHeader } from "@/components/shared/page-header";
import { FileUploadField } from "@/components/tickets/file-upload-field";
import { SelectedFileList } from "@/components/tickets/selected-file-list";
import type { Project } from "@/types";

// TODO: Replace this placeholder UI with final design from DESIGN.md.
// Reporters can create tickets on behalf of clients (optional client_id field).

const TICKET_TYPES = [
  { value: "bug", label: "Bug" },
  { value: "error", label: "Error" },
  { value: "feature_request", label: "Feature Request" },
  { value: "maintenance", label: "Maintenance" },
  { value: "improvement", label: "Improvement" },
  { value: "support", label: "Support" },
  { value: "task", label: "Task" },
  { value: "deployment", label: "Deployment" },
  { value: "documentation", label: "Documentation" },
];

export default function ReporterCreateTicketPage() {
  const router = useRouter();
  const [form, setForm] = useState({
    project_id: "",
    title: "",
    description: "",
    type: "bug",
  });
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);
  const [files, setFiles] = useState<File[]>([]);

  const { data: projects } = useQuery<Project[]>({
    queryKey: ["reporter-projects-for-create"],
    queryFn: async () => {
      const res = await api.get("/projects");
      return res.data.data ?? [];
    },
  });

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setError("");
    setLoading(true);
    try {
      let res;
      if (files.length > 0) {
        const fd = new FormData();
        fd.append("project_id", form.project_id);
        fd.append("title", form.title);
        fd.append("description", form.description || "");
        fd.append("type", form.type);
        files.forEach((f) => fd.append("files", f));
        res = await api.post("/tickets", fd, { headers: { "Content-Type": "multipart/form-data" } });
      } else {
        res = await api.post("/tickets", {
          project_id: Number(form.project_id),
          title: form.title,
          description: form.description || undefined,
          type: form.type,
        });
      }
      if (res.data.success) {
        router.push(`/reporter/tickets/${res.data.data.ticket_number}`);
      }
    } catch (err: unknown) {
      setError(
        (err as { response?: { data?: { message?: string } } })?.response?.data?.message ||
          "Failed to create ticket"
      );
    } finally {
      setLoading(false);
    }
  };

  const field = (key: keyof typeof form) => ({
    value: form[key],
    onChange: (e: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement | HTMLSelectElement>) =>
      setForm((f) => ({ ...f, [key]: e.target.value })),
  });

  const inputClass =
    "w-full rounded-md border border-[var(--dp-hairline)] bg-[var(--dp-surface-2)] px-3 py-2 text-sm text-[var(--dp-ink)] placeholder-[var(--dp-ink-subtle)] focus:outline-none focus:ring-2 focus:ring-[var(--dp-primary)]";

  return (
    <div className="space-y-6">
      <PageHeader title="New Ticket" description="Submit a ticket on behalf of a client" />

      <form onSubmit={handleSubmit} className="max-w-xl space-y-4">
        <div>
          <label className="mb-1 block text-sm font-medium text-[var(--dp-ink)]">Project</label>
          <select {...field("project_id")} required className={inputClass}>
            <option value="">Select a project</option>
            {projects?.map((p) => (
              <option key={p.id} value={p.id}>
                {p.name}
              </option>
            ))}
          </select>
        </div>

        <div>
          <label className="mb-1 block text-sm font-medium text-[var(--dp-ink)]">Title</label>
          <input
            type="text"
            {...field("title")}
            required
            placeholder="Briefly describe the issue"
            className={inputClass}
          />
        </div>

        <div>
          <label className="mb-1 block text-sm font-medium text-[var(--dp-ink)]">Type</label>
          <select {...field("type")} className={inputClass}>
            {TICKET_TYPES.map((t) => (
              <option key={t.value} value={t.value}>
                {t.label}
              </option>
            ))}
          </select>
        </div>

        <div>
          <label className="mb-1 block text-sm font-medium text-[var(--dp-ink)]">Description</label>
          <textarea
            {...field("description")}
            rows={5}
            placeholder="Provide details, steps to reproduce, expected vs actual behavior…"
            className={inputClass}
          />
        </div>

        <div>
          <FileUploadField files={files} onChange={setFiles} disabled={loading} />
          <SelectedFileList files={files} onRemove={(i) => setFiles((f) => f.filter((_, idx) => idx !== i))} />
        </div>

        {error && <p className="text-sm text-dp-error">{error}</p>}

        <div className="flex flex-col-reverse gap-2 sm:flex-row">
          <button
            type="button"
            onClick={() => router.back()}
            className="w-full rounded-md border border-[var(--dp-hairline)] px-4 py-2 text-sm font-medium text-[var(--dp-ink)] hover:bg-[var(--dp-surface-2)] sm:w-auto"
          >
            Cancel
          </button>
          <button
            type="submit"
            disabled={loading}
            className="w-full rounded-md bg-[var(--dp-primary)] px-4 py-2 text-sm font-medium text-white hover:bg-[var(--dp-primary-hover)] disabled:opacity-50 sm:w-auto"
          >
            {loading ? "Submitting…" : "Submit Ticket"}
          </button>
        </div>
      </form>
    </div>
  );
}
