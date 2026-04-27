import Link from "next/link";
import { auth, currentUser } from "@clerk/nextjs/server";
import { UserButton } from "@clerk/nextjs";
import { CreateAdminForm } from "./create-form";

type AdminSummary = {
  userId: string;
  email: string;
  role: string;
  firstName?: string;
  lastName?: string;
};

async function fetchAdmins(): Promise<
  | { ok: true; data: AdminSummary[] }
  | { ok: false; error: string; status?: number }
> {
  const api = process.env.NEXT_PUBLIC_API_URL;
  if (!api) return { ok: false, error: "NEXT_PUBLIC_API_URL not set" };
  try {
    const { getToken } = await auth();
    const token = await getToken();
    if (!token) return { ok: false, error: "no Clerk token" };
    const res = await fetch(`${api}/api/admin/admins`, {
      headers: { Authorization: `Bearer ${token}` },
      cache: "no-store",
    });
    const body = await res.text();
    if (!res.ok) return { ok: false, error: body, status: res.status };
    const json = JSON.parse(body);
    return { ok: true, data: json.admins ?? [] };
  } catch (e) {
    return { ok: false, error: e instanceof Error ? e.message : String(e) };
  }
}

export default async function AdminsPage() {
  const user = await currentUser();
  const role = (user?.publicMetadata as { role?: string } | undefined)?.role;
  const isSuperAdmin = role === "super_admin";
  const result = await fetchAdmins();

  return (
    <main className="flex flex-1 flex-col gap-6 p-10">
      <header className="flex items-center justify-between border-b border-black/10 pb-4 dark:border-white/10">
        <div className="flex items-center gap-4">
          <Link href="/dashboard" className="text-sm text-zinc-500 hover:underline">
            ← Dashboard
          </Link>
          <h1 className="text-2xl font-semibold">Admins</h1>
          <span className="rounded-full bg-zinc-200 px-2 py-0.5 font-mono text-xs text-zinc-700 dark:bg-zinc-800 dark:text-zinc-300">
            your role: {role ?? "(unset)"}
          </span>
        </div>
        <UserButton />
      </header>

      {isSuperAdmin ? (
        <section className="rounded-lg border border-black/10 p-6 dark:border-white/10">
          <h2 className="mb-4 text-lg font-medium">Create a new admin</h2>
          <CreateAdminForm />
        </section>
      ) : (
        <section className="rounded-lg border border-amber-500/40 bg-amber-500/5 p-6 text-sm">
          <p className="font-medium text-amber-800 dark:text-amber-300">
            Only the super admin can create admins.
          </p>
          <p className="mt-1 text-xs text-zinc-600 dark:text-zinc-400">
            Your public_metadata.role is{" "}
            <code className="font-mono">{role ?? "(unset)"}</code>. To become
            super admin, set <code>public_metadata.role = &quot;super_admin&quot;</code>{" "}
            in the Clerk dashboard.
          </p>
        </section>
      )}

      <section className="rounded-lg border border-black/10 p-6 dark:border-white/10">
        <h2 className="mb-4 text-lg font-medium">Existing admins</h2>
        {!result.ok ? (
          <div className="rounded border border-red-500/40 bg-red-500/5 p-4 text-sm text-red-700 dark:text-red-400">
            <p className="font-medium">Could not load admins (HTTP {result.status ?? "?"})</p>
            <p className="mt-1 font-mono text-xs whitespace-pre-wrap">{result.error}</p>
            <p className="mt-2 text-xs text-zinc-600 dark:text-zinc-400">
              This endpoint is super-admin-only.
            </p>
          </div>
        ) : result.data.length === 0 ? (
          <p className="text-sm text-zinc-500">No admins yet.</p>
        ) : (
          <ul className="divide-y divide-black/10 text-sm dark:divide-white/10">
            {result.data.map((a) => (
              <li key={a.userId} className="flex items-center justify-between py-3">
                <div>
                  <p className="font-medium">
                    {a.firstName || a.lastName
                      ? `${a.firstName ?? ""} ${a.lastName ?? ""}`.trim()
                      : a.email}
                  </p>
                  <p className="font-mono text-xs text-zinc-500">{a.email}</p>
                </div>
                <span className="rounded-full bg-zinc-200 px-2 py-0.5 font-mono text-xs text-zinc-700 dark:bg-zinc-800 dark:text-zinc-300">
                  {a.role || "(no role)"}
                </span>
              </li>
            ))}
          </ul>
        )}
      </section>
    </main>
  );
}
