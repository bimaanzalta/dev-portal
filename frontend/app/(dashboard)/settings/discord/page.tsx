"use client";

import { useState } from "react";
import { useQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import api from "@/lib/api";
import { PageHeader } from "@/components/shared/page-header";
import type { DiscordWebhook } from "@/types";
import { Plus } from "lucide-react";

export default function DiscordSettingsPage() {
  const queryClient = useQueryClient();
  const [showForm, setShowForm] = useState(false);

  const { data: webhooks } = useQuery({
    queryKey: ["discord-webhooks"],
    queryFn: async () => {
      const res = await api.get("/settings/discord-webhooks");
      return res.data.data as DiscordWebhook[];
    },
  });

  const createMutation = useMutation({
    mutationFn: async (data: { name: string; webhook_url: string; channel_name?: string }) => {
      await api.post("/settings/discord-webhooks", data);
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["discord-webhooks"] });
      setShowForm(false);
    },
  });

  const testMutation = useMutation({
    mutationFn: async (id: number) => {
      await api.post(`/settings/discord-webhooks/${id}/test`);
    },
  });

  function handleCreate(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const form = new FormData(e.currentTarget);
    createMutation.mutate({
      name: form.get("name") as string,
      webhook_url: form.get("webhook_url") as string,
      channel_name: (form.get("channel_name") as string) || undefined,
    });
  }

  const inputCls = "w-full rounded-md border border-[var(--dp-hairline)] bg-[var(--dp-surface-2)] px-3 py-2 text-sm text-[var(--dp-ink)] placeholder:text-[var(--dp-ink-tertiary)] focus:border-[var(--dp-primary)] focus:outline-none";

  return (
    <div>
      <PageHeader
        title="Discord Webhooks"
        description="Manage Discord notification webhooks"
        action={
          <button onClick={() => setShowForm(!showForm)} className="inline-flex items-center gap-1.5 rounded-md bg-[var(--dp-primary)] px-3 py-1.5 text-sm font-medium text-white hover:bg-[var(--dp-primary-hover)]">
            <Plus className="h-3.5 w-3.5" /> Add Webhook
          </button>
        }
      />

      {showForm && (
        <form onSubmit={handleCreate} className="mb-6 space-y-3 rounded-lg border border-[var(--dp-hairline)] bg-[var(--dp-surface-1)] p-4">
          <input name="name" required placeholder="Webhook name" className={inputCls} />
          <input name="webhook_url" required placeholder="https://discord.com/api/webhooks/..." className={inputCls} />
          <input name="channel_name" placeholder="Channel name (optional)" className={inputCls} />
          <button type="submit" className="rounded-md bg-[var(--dp-primary)] px-4 py-2 text-sm font-medium text-white hover:bg-[var(--dp-primary-hover)]">Save</button>
        </form>
      )}

      <div className="space-y-3">
        {webhooks?.map((wh) => (
          <div key={wh.id} className="flex items-center justify-between rounded-lg border border-[var(--dp-hairline)] bg-[var(--dp-surface-1)] px-4 py-3">
            <div>
              <p className="text-sm font-medium text-[var(--dp-ink)]">{wh.name}</p>
              <p className="text-xs text-[var(--dp-ink-subtle)]">{wh.channel_name || "Global"} · {wh.is_active ? "Active" : "Inactive"}</p>
            </div>
            <button
              onClick={() => testMutation.mutate(wh.id)}
              className="rounded-md bg-[var(--dp-surface-2)] px-3 py-1 text-xs text-[var(--dp-ink-muted)] hover:text-[var(--dp-ink)]"
            >
              Test
            </button>
          </div>
        ))}
      </div>
    </div>
  );
}
