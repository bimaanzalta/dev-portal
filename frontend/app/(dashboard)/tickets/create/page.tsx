"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { useQuery } from "@tanstack/react-query";
import api from "@/lib/api";
import { PageHeader } from "@/components/shared/page-header";
import { FileUploadField } from "@/components/tickets/file-upload-field";
import { SelectedFileList } from "@/components/tickets/selected-file-list";
import { TICKET_TYPES, TICKET_TYPE_LABELS, TICKET_PRIORITIES, TICKET_PRIORITY_LABELS } from "@/lib/constants";
import type { Project } from "@/types";

export default function CreateTicketPage() {
  const router = useRouter();
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");
  const [files, setFiles] = useState<File[]>([]);

  const { data: projects } = useQuery({
    queryKey: ["projects-list"],
    queryFn: async () => {
      const res = await api.get("/projects");
      return res.data.data as Project[];
    },
  });

  async function handleSubmit(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();
    setLoading(true);
    setError("");
    const nativeForm = e.currentTarget;
    try {
      if (files.length > 0) {
        const fd = new FormData();
        fd.append("project_id", nativeForm.project_id.value);
        fd.append("title", nativeForm.title_field.value);
        fd.append("description", nativeForm.description.value || "");
        fd.append("type", nativeForm.type_field.value);
        fd.append("priority", nativeForm.priority.value);
        fd.append("due_date", nativeForm.due_date.value || "");
        files.forEach((f) => fd.append("files", f));
        await api.post("/tickets", fd, { headers: { "Content-Type": "multipart/form-data" } });
      } else {
        await api.post("/tickets", {
          project_id: Number(nativeForm.project_id.value),
          title: nativeForm.title_field.value,
          description: nativeForm.description.value || undefined,
          type: nativeForm.type_field.value,
          priority: nativeForm.priority.value,
          due_date: nativeForm.due_date.value || undefined,
        });
      }
      router.push("/tickets");
    } catch (err: unknown) {
      const msg = (err as { response?: { data?: { message?: string } } })?.response?.data?.message;
      setError(msg || "Failed to create ticket");
    } finally {
      setLoading(false);
    }
  }

  const inputCls =
    "w-full rounded-md border border-[var(--dp-hairline)] bg-[var(--dp-surface-2)] px-3 py-2 text-sm text-[var(--dp-ink)] placeholder:text-[var(--dp-ink-tertiary)] focus:border-[var(--dp-primary)] focus:outline-none";

  return (
    <div className="mx-auto max-w-2xl">
      <PageHeader title="Create Ticket" />
      {error && <p className="mb-4 text-sm text-dp-error">{error}</p>}
      <form
        onSubmit={handleSubmit}
        className="space-y-4 rounded-lg border border-[var(--dp-hairline)] bg-[var(--dp-surface-1)] p-4 sm:p-6"
      >
        <div>
          <label className="mb-1 block text-xs font-medium text-[var(--dp-ink-subtle)]">Project *</label>
          <select name="project_id" required className={inputCls}>
            <option value="">Select project</option>
            {projects?.map((p) => (
              <option key={p.id} value={p.id}>{p.name}</option>
            ))}
          </select>
        </div>
        <div>
          <label className="mb-1 block text-xs font-medium text-[var(--dp-ink-subtle)]">Title *</label>
          <input name="title_field" required className={inputCls} placeholder="Brief ticket title" />
        </div>
        <div>
          <label className="mb-1 block text-xs font-medium text-[var(--dp-ink-subtle)]">Description</label>
          <textarea name="description" rows={4} className={inputCls} placeholder="Describe the issue or request" />
        </div>
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <div>
            <label className="mb-1 block text-xs font-medium text-[var(--dp-ink-subtle)]">Type *</label>
            <select name="type_field" required className={inputCls}>
              {TICKET_TYPES.map((t) => (
                <option key={t} value={t}>{TICKET_TYPE_LABELS[t]}</option>
              ))}
            </select>
          </div>
          <div>
            <label className="mb-1 block text-xs font-medium text-[var(--dp-ink-subtle)]">Priority</label>
            <select name="priority" className={inputCls} defaultValue="medium">
              {TICKET_PRIORITIES.map((p) => (
                <option key={p} value={p}>{TICKET_PRIORITY_LABELS[p]}</option>
              ))}
            </select>
          </div>
        </div>
        <div>
          <label className="mb-1 block text-xs font-medium text-[var(--dp-ink-subtle)]">Due Date</label>
          <input name="due_date" type="date" className={inputCls} />
        </div>
        <div>
          <FileUploadField files={files} onChange={setFiles} disabled={loading} />
          <SelectedFileList
            files={files}
            onRemove={(i) => setFiles((f) => f.filter((_, idx) => idx !== i))}
          />
        </div>
        <div className="flex flex-col-reverse gap-2 pt-2 sm:flex-row sm:justify-end">
          <button
            type="button"
            onClick={() => router.back()}
            className="w-full rounded-md px-4 py-2 text-sm text-[var(--dp-ink-subtle)] hover:text-[var(--dp-ink)] sm:w-auto"
          >
            Cancel
          </button>
          <button
            type="submit"
            disabled={loading}
            className="w-full rounded-md bg-[var(--dp-primary)] px-4 py-2 text-sm font-medium text-white hover:bg-[var(--dp-primary-hover)] disabled:opacity-50 sm:w-auto"
          >
            {loading ? "Creating..." : "Create Ticket"}
          </button>
        </div>
      </form>
    </div>
  );
}
