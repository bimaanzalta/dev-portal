import type { PublicProject, PublicTicketResult } from "./types";
import type { PublicTicketFormValues } from "./schemas";

const BASE = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080/api";

export async function getPublicProject(slug: string): Promise<PublicProject> {
  const res = await fetch(`${BASE}/public/projects/${slug}`, { cache: "no-store" });
  if (!res.ok) throw new Error("Not found");
  const json = await res.json();
  return json.data as PublicProject;
}

export async function submitPublicTicket(
  slug: string,
  values: PublicTicketFormValues,
  files: File[]
): Promise<PublicTicketResult> {
  const form = new FormData();
  form.append("reporter_name", values.reporter_name);
  form.append("reporter_email", values.reporter_email);
  if (values.reporter_phone) form.append("reporter_phone", values.reporter_phone);
  form.append("title", values.title);
  form.append("type", values.type);
  form.append("description", values.description);
  // honeypot
  form.append("website_url", values.website_url ?? "");
  files.forEach((f) => form.append("attachments[]", f));

  const res = await fetch(`${BASE}/public/projects/${slug}/tickets`, {
    method: "POST",
    body: form,
  });

  const json = await res.json();
  if (!res.ok) throw new Error(json.message ?? "Submission failed");
  return json.data as PublicTicketResult;
}
