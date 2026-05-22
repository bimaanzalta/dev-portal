import { notFound } from "next/navigation";
import { getPublicProject } from "@/features/public/api";
import { PublicProjectLayout } from "@/components/public/PublicProjectLayout";
import { PublicTicketForm } from "@/components/public/PublicTicketForm";

interface Props {
  params: Promise<{ slug: string }>;
}

export async function generateMetadata({ params }: Props) {
  const { slug } = await params;
  try {
    const project = await getPublicProject(slug);
    return { title: project.title ?? `Submit a ticket — ${project.name}` };
  } catch {
    return { title: "Not Found" };
  }
}

export default async function PublicProjectPage({ params }: Props) {
  const { slug } = await params;

  let project;
  try {
    project = await getPublicProject(slug);
  } catch {
    notFound();
  }

  return (
    <PublicProjectLayout>
      <PublicTicketForm project={project} />
    </PublicProjectLayout>
  );
}
