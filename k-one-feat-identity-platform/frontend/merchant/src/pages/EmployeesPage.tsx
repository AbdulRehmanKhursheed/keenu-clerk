import { useState, useMemo } from "react";
import { useEmployees } from "../hooks/useEmployees";
import { useBranches } from "../hooks/useBranches";
import { useRoles } from "../hooks/useRoles";
import { usePermissions } from "../hooks/usePermissions";
import type { CreateEmployeeReq } from "../api/client";
import Button from "../components/ui/Button";
import Input from "../components/ui/Input";
import Select from "../components/ui/Select";
import Modal from "../components/ui/Modal";
import Tag from "../components/ui/Tag";
import ConfirmDialog from "../components/ui/ConfirmDialog";

export default function EmployeesPage() {
  const { data, isLoading, createEmployee, deleteEmployee } = useEmployees();
  const { data: branchData } = useBranches();
  const { canManageEmployees, isOwner } = usePermissions();
  const [showCreate, setShowCreate] = useState(false);
  const [deleteTarget, setDeleteTarget] = useState<{ id: string; name: string } | null>(null);

  const employees = data?.employees ?? [];
  const branchMap = useMemo(() => {
    const m: Record<string, string> = {};
    branchData?.branches?.forEach((b) => { m[b.id] = b.name; });
    return m;
  }, [branchData]);

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div className="flex items-baseline gap-3">
          <h1 className="text-3xl" style={{ fontFamily: "var(--serif)", fontWeight: 500, lineHeight: 1.1 }}>
            Employees
          </h1>
          <span className="text-sm" style={{ color: "var(--text-tertiary)", fontFamily: "var(--mono)" }}>
            {employees.length}
          </span>
        </div>
        {canManageEmployees && (
          <Button variant="primary" onClick={() => setShowCreate(true)}>
            Add Employee
          </Button>
        )}
      </div>

      {/* List */}
      <div
        style={{
          background: "var(--ivory)",
          border: "1px solid var(--border-cream)",
          borderRadius: 12,
          overflow: "hidden",
        }}
      >
        {isLoading && [1, 2, 3].map((i) => (
          <div key={i} className="h-16 animate-pulse" style={{ background: "var(--warm-sand)", margin: 1 }} />
        ))}

        {employees.map((e, i) => (
          <div
            key={e.id}
            className="flex items-center justify-between px-5 py-4"
            style={{ borderTop: i > 0 ? "1px solid var(--border-cream)" : undefined }}
          >
            <div className="flex items-center gap-3 min-w-0">
              {/* Avatar */}
              <div
                className="w-9 h-9 rounded-full flex items-center justify-center shrink-0 text-xs font-medium"
                style={{
                  background: e.is_active ? "var(--warm-sand)" : "var(--border-cream)",
                  color: e.is_active ? "var(--charcoal)" : "var(--text-tertiary)",
                  fontFamily: "var(--serif)",
                }}
              >
                {(e.display_name || e.email)[0]?.toUpperCase()}
              </div>
              <div className="min-w-0">
                <div className="flex items-center gap-2">
                  <p className="text-sm font-medium truncate" style={{ color: "var(--text-primary)" }}>
                    {e.display_name || e.email}
                  </p>
                  <span
                    className="w-1.5 h-1.5 rounded-full shrink-0"
                    style={{ background: e.is_active ? "var(--success)" : "var(--error)" }}
                  />
                </div>
                <p className="text-xs mt-0.5" style={{ color: "var(--text-tertiary)" }}>
                  {e.email}
                  {e.primary_branch_id && branchMap[e.primary_branch_id] && (
                    <> · {branchMap[e.primary_branch_id]}</>
                  )}
                </p>
              </div>
            </div>
            <div className="flex items-center gap-3 shrink-0 ml-4">
              <Tag label={e.role || "—"} accent />
              {isOwner && (
                <button
                  onClick={() => setDeleteTarget({ id: e.id, name: e.display_name || e.email })}
                  className="text-xs cursor-pointer transition-colors"
                  style={{ color: "var(--text-tertiary)", background: "none", border: "none", fontFamily: "var(--sans)" }}
                >
                  Deactivate
                </button>
              )}
            </div>
          </div>
        ))}

        {!isLoading && employees.length === 0 && (
          <div className="text-center py-12">
            <p className="text-sm mb-4" style={{ color: "var(--text-tertiary)" }}>No employees yet</p>
            {canManageEmployees && (
              <Button variant="primary" onClick={() => setShowCreate(true)}>
                Add your first employee
              </Button>
            )}
          </div>
        )}
      </div>

      <CreateEmployeeModal
        open={showCreate}
        onClose={() => setShowCreate(false)}
        onSubmit={(data) => {
          createEmployee.mutate(data, { onSuccess: () => setShowCreate(false) });
        }}
        loading={createEmployee.isPending}
        branches={branchData?.branches ?? []}
      />

      <ConfirmDialog
        open={!!deleteTarget}
        onClose={() => setDeleteTarget(null)}
        onConfirm={() => {
          if (deleteTarget) {
            deleteEmployee.mutate(deleteTarget.id, { onSuccess: () => setDeleteTarget(null) });
          }
        }}
        title="Deactivate Employee"
        message={`Are you sure you want to deactivate ${deleteTarget?.name}? They will no longer be able to sign in.`}
        loading={deleteEmployee.isPending}
      />
    </div>
  );
}

function CreateEmployeeModal({
  open, onClose, onSubmit, loading, branches,
}: {
  open: boolean;
  onClose: () => void;
  onSubmit: (data: CreateEmployeeReq) => void;
  loading: boolean;
  branches: { id: string; name: string }[];
}) {
  const { data: rolesData } = useRoles();
  const [form, setForm] = useState({
    email: "", display_name: "", phone: "", password: "",
    role: "", primary_branch_id: "",
  });
  const [errors, setErrors] = useState<Record<string, string>>({});

  function set(key: string, val: string) {
    setForm((prev) => ({ ...prev, [key]: val }));
  }

  function handleSubmit() {
    const errs: Record<string, string> = {};
    if (!form.email.trim()) errs.email = "Required";
    if (!form.display_name.trim()) errs.display_name = "Required";
    if (!form.password || form.password.length < 8) errs.password = "Min 8 characters";
    if (!form.role) errs.role = "Select a role";
    if (!form.primary_branch_id) errs.primary_branch_id = "Select a branch";
    setErrors(errs);
    if (Object.keys(errs).length > 0) return;

    onSubmit({
      email: form.email.trim(),
      display_name: form.display_name.trim(),
      phone: form.phone.trim() || undefined,
      password: form.password,
      role: form.role,
      primary_branch_id: form.primary_branch_id,
      authorized_branches: [form.primary_branch_id],
    });
  }

  const DEFAULT_ROLES = ["owner", "manager", "cashier", "waiter", "kitchen", "accountant"];
  const existingRoles = (rolesData?.roles ?? []).map((r) => r.role);
  const allRoles = [...new Set([...existingRoles, ...DEFAULT_ROLES])];
  const roleOptions = allRoles.map((r) => ({ value: r, label: r.charAt(0).toUpperCase() + r.slice(1) }));
  const branchOptions = branches.map((b) => ({ value: b.id, label: b.name }));

  return (
    <Modal open={open} onClose={onClose} title="Add Employee">
      <div className="space-y-4">
        <Input label="Email" value={form.email} onChange={(e) => set("email", e.target.value)} error={errors.email} placeholder="employee@kababjees.pk" />
        <Input label="Full Name" value={form.display_name} onChange={(e) => set("display_name", e.target.value)} error={errors.display_name} placeholder="First Last" />
        <Input label="Phone" value={form.phone} onChange={(e) => set("phone", e.target.value)} placeholder="+923001234567" />
        <Input label="Password" type="password" value={form.password} onChange={(e) => set("password", e.target.value)} error={errors.password} placeholder="Min 8 characters" />
        <Select label="Role" value={form.role} onChange={(e) => set("role", e.target.value)} error={errors.role} options={roleOptions} placeholder="Select role" />
        <Select label="Primary Branch" value={form.primary_branch_id} onChange={(e) => set("primary_branch_id", e.target.value)} error={errors.primary_branch_id} options={branchOptions} placeholder="Select branch" />
      </div>
      <div className="flex justify-end gap-3 mt-6">
        <Button variant="ghost" onClick={onClose}>Cancel</Button>
        <Button variant="primary" onClick={handleSubmit} loading={loading}>Create</Button>
      </div>
    </Modal>
  );
}
