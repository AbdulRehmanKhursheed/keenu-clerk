import { Link } from "react-router-dom";
import { useMe } from "../hooks/useMe";
import { useBranches } from "../hooks/useBranches";
import { useEmployees } from "../hooks/useEmployees";
import Tag from "../components/ui/Tag";

export default function DashboardPage() {
  const { data: me } = useMe();
  const { data: branchData } = useBranches();
  const { data: empData } = useEmployees();

  if (!me) return null;

  return (
    <div className="space-y-8">
      <h1 className="text-3xl" style={{ fontFamily: "var(--serif)", fontWeight: 500, lineHeight: 1.1 }}>
        Dashboard
      </h1>

      {/* Profile card */}
      <div
        className="p-7 relative overflow-hidden"
        style={{
          background: "var(--ivory)",
          border: "1px solid var(--border-cream)",
          borderRadius: 16,
          boxShadow: "rgba(0,0,0,0.03) 0px 2px 16px",
        }}
      >
        <div className="flex items-start gap-5">
          <div
            className="w-12 h-12 rounded-full flex items-center justify-center shrink-0"
            style={{ background: "var(--terracotta)", color: "var(--ivory)", fontFamily: "var(--serif)", fontWeight: 500, fontSize: 20 }}
          >
            {(me.display_name || me.email)[0]?.toUpperCase()}
          </div>
          <div className="flex-1 min-w-0">
            <h2 className="text-xl truncate" style={{ fontFamily: "var(--serif)", fontWeight: 500 }}>
              {me.display_name || me.email}
            </h2>
            <p className="text-sm mt-0.5" style={{ color: "var(--text-secondary)" }}>{me.email}</p>
            <div className="flex flex-wrap gap-2 mt-3">
              {me.role && <Tag label={me.role} accent />}
              {me.org_slug && <Tag label={me.org_slug} />}
              {me.org_name && me.org_name !== me.org_slug && (
                <Tag label={me.org_name} />
              )}
            </div>
          </div>
        </div>

        {/* Permissions */}
        {me.permissions?.length > 0 && (
          <div className="mt-5 pt-5" style={{ borderTop: "1px solid var(--border-cream)" }}>
            <p
              className="text-xs uppercase tracking-wider mb-3"
              style={{ color: "var(--text-tertiary)", fontWeight: 600, fontSize: 10, letterSpacing: "0.8px" }}
            >
              Permissions
            </p>
            <div className="flex flex-wrap gap-1.5">
              {me.permissions.map((p) => (
                <span
                  key={p}
                  className="px-2 py-1"
                  style={{
                    background: "var(--parchment)",
                    color: "var(--text-secondary)",
                    fontFamily: "var(--mono)",
                    fontSize: 11,
                    borderRadius: 5,
                    border: "1px solid var(--border-cream)",
                    lineHeight: 1,
                  }}
                >
                  {p}
                </span>
              ))}
            </div>
          </div>
        )}
      </div>

      {/* Stats */}
      <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
        <StatLink to="/branches" label="Branches" count={branchData?.branches?.length ?? 0} icon="#" />
        <StatLink to="/employees" label="Employees" count={empData?.employees?.length ?? 0} icon="@" />
      </div>
    </div>
  );
}

function StatLink({ to, label, count, icon }: { to: string; label: string; count: number; icon: string }) {
  return (
    <Link
      to={to}
      className="group block p-6 transition-all duration-200"
      style={{
        background: "var(--ivory)",
        border: "1px solid var(--border-cream)",
        borderRadius: 12,
        textDecoration: "none",
        color: "inherit",
      }}
    >
      <div className="flex items-center justify-between">
        <div>
          <p className="text-xs uppercase tracking-wider" style={{ color: "var(--text-tertiary)", fontWeight: 600, fontSize: 10, letterSpacing: "0.8px" }}>
            {label}
          </p>
          <p className="text-3xl mt-2" style={{ fontFamily: "var(--serif)", fontWeight: 500, color: "var(--text-primary)" }}>
            {count}
          </p>
        </div>
        <span
          className="text-2xl transition-transform duration-200 group-hover:translate-x-1"
          style={{ fontFamily: "var(--mono)", color: "var(--text-tertiary)", opacity: 0.4 }}
        >
          {icon}
        </span>
      </div>
    </Link>
  );
}
