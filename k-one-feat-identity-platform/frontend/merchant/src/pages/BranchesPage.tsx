import { useState } from "react";
import { useBranches } from "../hooks/useBranches";
import { usePermissions } from "../hooks/usePermissions";
import Button from "../components/ui/Button";
import Input from "../components/ui/Input";
import Modal from "../components/ui/Modal";

export default function BranchesPage() {
  const { data, isLoading, createBranch } = useBranches();
  const { canManageBranches } = usePermissions();
  const [showCreate, setShowCreate] = useState(false);

  const branches = data?.branches ?? [];

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div className="flex items-baseline gap-3">
          <h1 className="text-3xl" style={{ fontFamily: "var(--serif)", fontWeight: 500, lineHeight: 1.1 }}>
            Branches
          </h1>
          <span className="text-sm" style={{ color: "var(--text-tertiary)", fontFamily: "var(--mono)" }}>
            {branches.length}
          </span>
        </div>
        {canManageBranches && (
          <Button variant="primary" onClick={() => setShowCreate(true)}>
            New Branch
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

        {branches.map((b, i) => (
          <div
            key={b.id}
            className="flex items-center justify-between px-5 py-4"
            style={{ borderTop: i > 0 ? "1px solid var(--border-cream)" : undefined }}
          >
            <div>
              <p className="text-sm font-medium" style={{ color: "var(--text-primary)" }}>{b.name}</p>
              <p className="text-xs mt-0.5" style={{ color: "var(--text-tertiary)" }}>
                {[b.address, b.phone].filter(Boolean).join(" · ") || "No details"}
              </p>
            </div>
            <span
              className="text-xs px-2 py-1 shrink-0"
              style={{
                background: "var(--parchment)",
                color: "var(--text-tertiary)",
                fontFamily: "var(--mono)",
                fontSize: 11,
                borderRadius: 5,
                border: "1px solid var(--border-cream)",
              }}
            >
              {b.timezone}
            </span>
          </div>
        ))}

        {!isLoading && branches.length === 0 && (
          <div className="text-center py-12">
            <p className="text-sm mb-4" style={{ color: "var(--text-tertiary)" }}>No branches yet</p>
            {canManageBranches && (
              <Button variant="primary" onClick={() => setShowCreate(true)}>
                Create your first branch
              </Button>
            )}
          </div>
        )}
      </div>

      <CreateBranchModal
        open={showCreate}
        onClose={() => setShowCreate(false)}
        onSubmit={(data) => {
          createBranch.mutate(data, { onSuccess: () => setShowCreate(false) });
        }}
        loading={createBranch.isPending}
      />
    </div>
  );
}

function CreateBranchModal({
  open, onClose, onSubmit, loading,
}: {
  open: boolean;
  onClose: () => void;
  onSubmit: (data: { name: string; address?: string; phone?: string; timezone?: string }) => void;
  loading: boolean;
}) {
  const [name, setName] = useState("");
  const [address, setAddress] = useState("");
  const [phone, setPhone] = useState("");
  const [errors, setErrors] = useState<Record<string, string>>({});

  function handleSubmit() {
    const errs: Record<string, string> = {};
    if (!name.trim()) errs.name = "Branch name is required";
    else if (name.trim().length < 2) errs.name = "Name must be at least 2 characters";
    setErrors(errs);
    if (Object.keys(errs).length > 0) return;

    onSubmit({
      name: name.trim(),
      address: address.trim() || undefined,
      phone: phone.trim() || undefined,
      timezone: "Asia/Karachi",
    });
  }

  return (
    <Modal open={open} onClose={onClose} title="New Branch">
      <div className="space-y-4">
        <Input label="Branch Name" value={name} onChange={(e) => setName(e.target.value)} error={errors.name} placeholder="e.g. Clifton" />
        <Input label="Address" value={address} onChange={(e) => setAddress(e.target.value)} placeholder="Block 5, Clifton, Karachi" />
        <Input label="Phone" value={phone} onChange={(e) => setPhone(e.target.value)} placeholder="+92-21-1234567" />
      </div>
      <div className="flex justify-end gap-3 mt-6">
        <Button variant="ghost" onClick={onClose}>Cancel</Button>
        <Button variant="primary" onClick={handleSubmit} loading={loading}>Create</Button>
      </div>
    </Modal>
  );
}
