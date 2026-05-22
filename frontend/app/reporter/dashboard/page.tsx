"use client";

import { useQuery } from "@tanstack/react-query";
import api from "@/lib/api";
import { useAuth } from "@/lib/auth";
import { StatCard } from "@/components/shared/stat-card";
import { PageHeader } from "@/components/shared/page-header";
import { Ticket, Clock, AlertCircle, CheckCircle } from "lucide-react";

// TODO: Replace this placeholder UI with final design from DESIGN.md.

interface ReporterDashboard {
  my_tickets: number;
  active_tickets: number;
  need_feedback: number;
  resolved_tickets: number;
}

export default function ReporterDashboardPage() {
  const { user } = useAuth();

  const { data: stats } = useQuery<ReporterDashboard>({
    queryKey: ["reporter-dashboard"],
    queryFn: async () => {
      const res = await api.get("/reports/reporter-dashboard");
      return res.data.data;
    },
  });

  return (
    <div className="space-y-6">
      <PageHeader
        title={`Welcome, ${user?.name}`}
        description="Manage and track tickets on behalf of clients"
      />

      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <StatCard
          label="My Tickets"
          value={stats?.my_tickets ?? "—"}
          icon={<Ticket className="h-4 w-4" />}
        />
        <StatCard
          label="Active"
          value={stats?.active_tickets ?? "—"}
          icon={<Clock className="h-4 w-4" />}
        />
        <StatCard
          label="Awaiting Feedback"
          value={stats?.need_feedback ?? "—"}
          icon={<AlertCircle className="h-4 w-4" />}
        />
        <StatCard
          label="Resolved"
          value={stats?.resolved_tickets ?? "—"}
          icon={<CheckCircle className="h-4 w-4" />}
        />
      </div>
    </div>
  );
}
