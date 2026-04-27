import { NavLink } from "react-router-dom";
import { usePermissions } from "../../hooks/usePermissions";
import { useMe } from "../../hooks/useMe";

const navItems = [
  { to: "/", label: "Dashboard", icon: "~", always: true },
  { to: "/branches", label: "Branches", icon: "#", always: true },
  { to: "/employees", label: "Employees", icon: "@", always: true },
  { to: "/roles", label: "Roles", icon: "&", ownerOnly: true },
];

export default function Sidebar({ onClose }: { onClose?: () => void }) {
  const { canManageRoles } = usePermissions();
  const { data: me } = useMe();

  const filtered = navItems.filter(
    (item) => item.always || (item.ownerOnly && canManageRoles)
  );

  return (
    <div
      className="h-full flex flex-col"
      style={{ background: "var(--ivory)", borderRight: "1px solid var(--border-cream)" }}
    >
      {/* Brand */}
      <div className="px-5 h-14 flex items-center gap-2 shrink-0">
        <span
          className="text-lg"
          style={{ fontFamily: "var(--serif)", fontWeight: 500, color: "var(--text-primary)" }}
        >
          Keenu One
        </span>
      </div>

      {/* Nav */}
      <nav className="flex-1 px-3 py-2 space-y-0.5">
        {filtered.map((item) => (
          <NavLink
            key={item.to}
            to={item.to}
            end={item.to === "/"}
            onClick={onClose}
            className="block"
            style={({ isActive }) => ({
              padding: "8px 12px",
              borderRadius: 8,
              fontSize: 14,
              fontFamily: "var(--sans)",
              fontWeight: isActive ? 500 : 400,
              color: isActive ? "var(--text-primary)" : "var(--text-secondary)",
              background: isActive ? "var(--warm-sand)" : "transparent",
              textDecoration: "none",
              transition: "all 150ms",
              display: "flex",
              alignItems: "center",
              gap: 10,
            })}
          >
            <span
              style={{
                fontFamily: "var(--mono)",
                fontSize: 13,
                width: 20,
                textAlign: "center",
                color: "var(--text-tertiary)",
              }}
            >
              {item.icon}
            </span>
            {item.label}
          </NavLink>
        ))}
      </nav>

      {/* User footer */}
      {me && (
        <div
          className="px-5 py-4 shrink-0"
          style={{ borderTop: "1px solid var(--border-cream)" }}
        >
          <p className="text-sm font-medium truncate" style={{ color: "var(--text-primary)" }}>
            {me.display_name || me.email}
          </p>
          <p className="text-xs truncate mt-0.5" style={{ color: "var(--text-tertiary)" }}>
            {me.org_name || me.org_slug} &middot; {me.role}
          </p>
        </div>
      )}
    </div>
  );
}
