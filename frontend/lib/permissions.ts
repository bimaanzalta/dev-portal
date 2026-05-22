import type { RoleSlug } from "./constants";

export function canManageProjects(role?: RoleSlug | null): boolean {
  return role === "super_admin" || role === "lead_developer" || role === "project_manager";
}

export function canAssignTickets(role?: RoleSlug | null): boolean {
  return role === "super_admin" || role === "lead_developer" || role === "project_manager";
}

export function canApproveUsers(role?: RoleSlug | null): boolean {
  return role === "super_admin" || role === "lead_developer";
}

export function canViewWorkload(role?: RoleSlug | null): boolean {
  return role === "super_admin" || role === "lead_developer" || role === "project_manager";
}

export function canViewPerformance(role?: RoleSlug | null): boolean {
  return role === "super_admin" || role === "lead_developer" || role === "project_manager";
}

export function canManageSettings(role?: RoleSlug | null): boolean {
  return role === "super_admin" || role === "lead_developer";
}

export function isInternalUser(role?: RoleSlug | null): boolean {
  return role !== "client" && role !== "reporter";
}

export function isClient(role?: RoleSlug | null): boolean {
  return role === "client";
}

export function isReporter(role?: RoleSlug | null): boolean {
  return role === "reporter";
}

export function canCreateTickets(role?: RoleSlug | null): boolean {
  return (
    role === "client" ||
    role === "reporter" ||
    role === "super_admin" ||
    role === "lead_developer" ||
    role === "project_manager"
  );
}

export function canManageClientProjectAccess(role?: RoleSlug | null): boolean {
  return role === "super_admin" || role === "lead_developer" || role === "project_manager";
}

export function canCreateClientUser(role?: RoleSlug | null): boolean {
  return role === "super_admin" || role === "lead_developer" || role === "project_manager";
}
