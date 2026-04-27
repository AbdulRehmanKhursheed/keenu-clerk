import Link from "next/link";
import { auth } from "@clerk/nextjs/server";
import { OrganizationSwitcher, UserButton } from "@clerk/nextjs";
import { InviteStaffForm } from "./invite-form";

type Member = {
  membershipId: string;
  userId: string;
  email?: string;
  firstName?: string;
  lastName?: string;
  orgRole: string;
};

type Pending = {
  invitationId: string;
  email: string;
  orgRole: string;
  status: string;
};

async function fetchStaff(): Promise<
  | { ok: true; members: Member[]; pending: Pending[] }
  | { ok: false; error: string; status?: number }
> {
  const api = process.env.NEXT_PUBLIC_API_URL;
  if (!api) return { ok: false, error: "NEXT_PUBLIC_API_URL not set" };
  try {
    const { getToken } = await auth();
    const token = await getToken();
    if (!token) return { ok: false, error: "no Clerk token" };
    const res = await fetch(`${api}/api/merchant/staff`, {
      headers: { Authorization: `Bearer ${token}` },
      cache: "no-store",
    });
    const body = await res.text();
    if (!res.ok) return { ok: false, error: body, status: res.status };
    const json = JSON.parse(body);
    return {
      ok: true,
      members: json.members ?? [],
      pending: json.pendingInvitations ?? [],
    };
  } catch (e) {
    return { ok: false, error: e instanceof Error ? e.message : String(e) };
  }
}

export default async function StaffPage() {
  const { orgId, orgSlug, orgRole } = await auth();
  const isOwner = orgRole === "org:admin";
  const result = await fetchStaff();

  return (
    <main className="flex flex-1 flex-col gap-6 p-10">
      <header className="flex items-center justify-between border-b border-black/10 pb-4 dark:border-white/10">
        <div className="flex items-center gap-4">
          <Link href="/dashboard" className="text-sm text-zinc-500 hover:underline">
            ← Dashboard
          </Link>
          <h1 className="text-2xl font-semibold">Staff</h1>
          <span className="rounded-full bg-zinc-200 px-2 py-0.5 font-mono text-xs text-zinc-700 dark:bg-zinc-800 dark:text-zinc-300">
            {orgSlug ?? orgId ?? "(no org)"} · {orgRole ?? "(no role)"}
          </span>
        </div>
        <div className="flex items-center gap-3">
          <OrganizationSwitcher hidePersonal afterSelectOrganizationUrl="/staff" />
          <UserButton />
        </div>
      </header>

      {isOwner ? (
        <section className="rounded-lg border border-black/10 p-6 dark:border-white/10">
          <h2 className="mb-4 text-lg font-medium">Invite a staff member</h2>
          <InviteStaffForm />
        </section>
      ) : (
        <section className="rounded-lg border border-amber-500/40 bg-amber-500/5 p-6 text-sm">
          <p className="font-medium text-amber-800 dark:text-amber-300">
            Only the owner (org:admin) can invite staff.
          </p>
        </section>
      )}

      <section className="rounded-lg border border-black/10 p-6 dark:border-white/10">
        <h2 className="mb-4 text-lg font-medium">Current staff</h2>
        {!result.ok ? (
          <div className="rounded border border-red-500/40 bg-red-500/5 p-4 text-sm text-red-700 dark:text-red-400">
            <p className="font-medium">Could not load staff (HTTP {result.status ?? "?"})</p>
            <p className="mt-1 font-mono text-xs whitespace-pre-wrap">{result.error}</p>
          </div>
        ) : result.members.length === 0 ? (
          <p className="text-sm text-zinc-500">No staff yet.</p>
        ) : (
          <ul className="divide-y divide-black/10 text-sm dark:divide-white/10">
            {result.members.map((m) => (
              <li key={m.membershipId} className="flex items-center justify-between py-3">
                <div>
                  <p className="font-medium">
                    {m.firstName || m.lastName
                      ? `${m.firstName ?? ""} ${m.lastName ?? ""}`.trim()
                      : m.email || m.userId}
                  </p>
                  {m.email && <p className="font-mono text-xs text-zinc-500">{m.email}</p>}
                </div>
                <span className="rounded-full bg-zinc-200 px-2 py-0.5 font-mono text-xs text-zinc-700 dark:bg-zinc-800 dark:text-zinc-300">
                  {m.orgRole}
                </span>
              </li>
            ))}
          </ul>
        )}
      </section>

      <section className="rounded-lg border border-black/10 p-6 dark:border-white/10">
        <h2 className="mb-4 text-lg font-medium">Pending invitations</h2>
        {!result.ok ? (
          <p className="text-sm text-zinc-500">—</p>
        ) : result.pending.length === 0 ? (
          <p className="text-sm text-zinc-500">No pending invitations.</p>
        ) : (
          <ul className="divide-y divide-black/10 text-sm dark:divide-white/10">
            {result.pending.map((p) => (
              <li key={p.invitationId} className="flex items-center justify-between py-3">
                <p className="font-mono text-xs">{p.email}</p>
                <span className="rounded-full bg-zinc-200 px-2 py-0.5 font-mono text-xs text-zinc-700 dark:bg-zinc-800 dark:text-zinc-300">
                  {p.orgRole} · {p.status}
                </span>
              </li>
            ))}
          </ul>
        )}
      </section>
    </main>
  );
}
