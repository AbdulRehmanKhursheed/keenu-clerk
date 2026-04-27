"use client";

import { useState, useTransition } from "react";
import { useAuth } from "@clerk/nextjs";
import { useRouter } from "next/navigation";

type Result = {
  invitationId: string;
  email: string;
  orgRole: string;
  status: string;
  url?: string;
  message: string;
};

const roles = [
  { value: "cashier", label: "Cashier" },
  { value: "menu_editor", label: "Menu editor" },
  { value: "order_viewer", label: "Order viewer" },
];

export function InviteStaffForm() {
  const { getToken } = useAuth();
  const router = useRouter();
  const [pending, startTransition] = useTransition();
  const [result, setResult] = useState<Result | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [email, setEmail] = useState("");
  const [role, setRole] = useState(roles[0].value);

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setError(null);
    setResult(null);
    startTransition(async () => {
      try {
        const token = await getToken();
        if (!token) {
          setError("No Clerk token — are you signed in?");
          return;
        }
        const api = process.env.NEXT_PUBLIC_API_URL;
        const res = await fetch(`${api}/api/merchant/staff`, {
          method: "POST",
          headers: {
            Authorization: `Bearer ${token}`,
            "Content-Type": "application/json",
          },
          body: JSON.stringify({ email, role }),
        });
        const body = await res.text();
        if (!res.ok) {
          setError(`${res.status} ${body}`);
          return;
        }
        setResult(JSON.parse(body));
        setEmail("");
        router.refresh();
      } catch (e) {
        setError(e instanceof Error ? e.message : String(e));
      }
    });
  }

  return (
    <div className="flex flex-col gap-4">
      <form onSubmit={submit} className="grid grid-cols-1 gap-3 sm:grid-cols-[1fr_auto_auto]">
        <input
          type="email"
          placeholder="staff@example.com"
          required
          value={email}
          onChange={(e) => setEmail(e.target.value)}
          className="rounded border border-black/15 px-3 py-2 text-sm dark:border-white/20 dark:bg-transparent"
        />
        <select
          value={role}
          onChange={(e) => setRole(e.target.value)}
          className="rounded border border-black/15 px-3 py-2 text-sm dark:border-white/20 dark:bg-transparent"
        >
          {roles.map((r) => (
            <option key={r.value} value={r.value}>
              {r.label}
            </option>
          ))}
        </select>
        <button
          type="submit"
          disabled={pending}
          className="rounded bg-black px-4 py-2 text-sm text-white disabled:opacity-50 dark:bg-white dark:text-black"
        >
          {pending ? "Inviting…" : "Invite"}
        </button>
      </form>

      {error && (
        <div className="rounded border border-red-500/40 bg-red-500/5 p-4 text-sm text-red-700 dark:text-red-400">
          <p className="font-medium">Invite failed</p>
          <p className="mt-1 font-mono text-xs whitespace-pre-wrap">{error}</p>
        </div>
      )}

      {result && (
        <div className="rounded border border-emerald-500/40 bg-emerald-500/5 p-4 text-sm">
          <p className="font-medium text-emerald-700 dark:text-emerald-400">
            Invited {result.email} as {result.orgRole}
          </p>
          <p className="mt-2 text-xs text-zinc-600 dark:text-zinc-400">
            Clerk will send the invitation email. Status:{" "}
            <code className="font-mono">{result.status}</code>
          </p>
          {result.url && (
            <p className="mt-2 font-mono text-xs break-all text-zinc-500">
              {result.url}
            </p>
          )}
        </div>
      )}
    </div>
  );
}
