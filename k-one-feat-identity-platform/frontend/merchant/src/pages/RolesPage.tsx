import { useState, useEffect } from "react";
import { useRoles } from "../hooks/useRoles";
import { usePermissions } from "../hooks/usePermissions";
import Button from "../components/ui/Button";

const ALL_PERMISSIONS = [
  { group: "POS", perms: ["pos.sale", "pos.refund", "pos.table_service", "pos.split_check"] },
  { group: "Cash", perms: ["cash.drawer.open"] },
  { group: "Staff", perms: ["staff.create", "staff.delete"] },
  { group: "Menu", perms: ["menu.edit"] },
  { group: "Billing", perms: ["billing.manage"] },
  { group: "Reports", perms: ["reports.view.sales", "reports.view.tax", "reports.export"] },
  { group: "Kitchen", perms: ["kds.read", "kds.update_ticket"] },
];

export default function RolesPage() {
  const { data, isLoading, updatePermissions } = useRoles();
  const { canManageRoles } = usePermissions();

  if (!canManageRoles) {
    return (
      <div className="text-center py-16">
        <p className="text-sm" style={{ color: "var(--text-tertiary)" }}>
          Only owners can manage role permissions.
        </p>
      </div>
    );
  }

  const DEFAULT_ROLES = ["owner", "manager", "cashier", "waiter", "kitchen", "accountant"];
  const existingRoles = data?.roles ?? [];
  const existingMap = new Map(existingRoles.map((r) => [r.role, r.permissions]));
  const roles = DEFAULT_ROLES.map((name) => ({
    role: name,
    permissions: existingMap.get(name) ?? [],
  }));

  return (
    <div className="space-y-6">
      <h1 className="text-3xl" style={{ fontFamily: "var(--serif)", fontWeight: 500, lineHeight: 1.1 }}>
        Roles & Permissions
      </h1>
      <p className="text-sm" style={{ color: "var(--text-tertiary)" }}>
        Configure what each role can do in your organization.
      </p>

      {isLoading && [1, 2].map((i) => (
        <div key={i} className="h-32 rounded-xl animate-pulse" style={{ background: "var(--warm-sand)" }} />
      ))}

      <div className="space-y-4">
        {roles.map((role) => (
          <RoleCard
            key={role.role}
            roleName={role.role}
            initialPermissions={role.permissions}
            onSave={(perms) =>
              updatePermissions.mutate({ role: role.role, data: { permissions: perms } })
            }
            saving={updatePermissions.isPending}
          />
        ))}
      </div>
    </div>
  );
}

function RoleCard({
  roleName, initialPermissions, onSave, saving,
}: {
  roleName: string;
  initialPermissions: string[];
  onSave: (perms: string[]) => void;
  saving: boolean;
}) {
  const [perms, setPerms] = useState<Set<string>>(new Set(initialPermissions));
  const [dirty, setDirty] = useState(false);

  useEffect(() => {
    setPerms(new Set(initialPermissions));
    setDirty(false);
  }, [initialPermissions]);

  function toggle(perm: string) {
    setPerms((prev) => {
      const next = new Set(prev);
      if (next.has(perm)) next.delete(perm);
      else next.add(perm);
      return next;
    });
    setDirty(true);
  }

  const permCount = perms.size;
  const totalCount = ALL_PERMISSIONS.reduce((acc, g) => acc + g.perms.length, 0);

  return (
    <div
      style={{
        background: "var(--ivory)",
        border: "1px solid var(--border-cream)",
        borderRadius: 12,
        overflow: "hidden",
      }}
    >
      {/* Header */}
      <div
        className="flex items-center justify-between px-5 py-4"
        style={{ borderBottom: "1px solid var(--border-cream)" }}
      >
        <div className="flex items-baseline gap-3">
          <h3 className="text-base capitalize" style={{ fontFamily: "var(--serif)", fontWeight: 500 }}>
            {roleName}
          </h3>
          <span className="text-xs" style={{ color: "var(--text-tertiary)", fontFamily: "var(--mono)" }}>
            {permCount}/{totalCount}
          </span>
        </div>
        <Button
          variant="primary"
          size="sm"
          onClick={() => onSave(Array.from(perms))}
          loading={saving}
          disabled={!dirty}
        >
          Save
        </Button>
      </div>

      {/* Permission groups */}
      <div className="px-5 py-4 space-y-4">
        {ALL_PERMISSIONS.map((group) => (
          <div key={group.group}>
            <p
              className="text-xs uppercase tracking-wider mb-2"
              style={{ color: "var(--text-tertiary)", fontWeight: 600, fontSize: 10, letterSpacing: "0.8px" }}
            >
              {group.group}
            </p>
            <div className="flex flex-wrap gap-2">
              {group.perms.map((perm) => {
                const active = perms.has(perm);
                return (
                  <button
                    key={perm}
                    onClick={() => toggle(perm)}
                    className="text-xs px-3 py-1.5 cursor-pointer transition-all duration-150"
                    style={{
                      background: active ? "var(--terracotta)" : "var(--parchment)",
                      color: active ? "var(--ivory)" : "var(--text-tertiary)",
                      border: active ? "1px solid var(--terracotta)" : "1px solid var(--border-cream)",
                      borderRadius: 6,
                      fontFamily: "var(--mono)",
                      fontSize: 11,
                    }}
                  >
                    {perm.replace("pos.", "").replace("cash.", "").replace("reports.", "").replace("kds.", "")}
                  </button>
                );
              })}
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}
