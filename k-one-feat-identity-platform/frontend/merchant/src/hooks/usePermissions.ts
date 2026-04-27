import { useMe } from "./useMe";

export function usePermissions() {
  const { data: me } = useMe();
  const role = me?.role ?? "";
  const perms = new Set(me?.permissions ?? []);

  return {
    role,
    permissions: perms,
    isOwner: role === "owner",
    hasPermission: (p: string) => perms.has(p),
    canManageBranches: role === "owner",
    canManageEmployees: role === "owner" || role === "manager",
    canManageRoles: role === "owner",
  };
}
