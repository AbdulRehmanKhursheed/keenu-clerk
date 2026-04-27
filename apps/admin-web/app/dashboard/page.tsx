import Link from "next/link";
import { auth, currentUser } from "@clerk/nextjs/server";
import { UserButton } from "@clerk/nextjs";


async function callWhoami(): Promise<
  | { ok: true; data: unknown }
  | { ok: false; error: string }
> {
  const api = process.env.NEXT_PUBLIC_API_URL;
  if (!api) return { ok: false, error: "NEXT_PUBLIC_API_URL not set" };

  try {
    const { getToken } = await auth();
    const token = await getToken();
    if (!token) return { ok: false, error: "no Clerk token on session" };

    const res = await fetch(`${api}/api/whoami`, {
      headers: { Authorization: `Bearer ${token}` },
      cache: "no-store",
    });
    const body = await res.text();
    if (!res.ok) return { ok: false, error: `${res.status} ${body}` };
    return { ok: true, data: JSON.parse(body) };
  } catch (e) {
    return { ok: false, error: e instanceof Error ? e.message : String(e) };
  }
}

export default async function Dashboard() {
  const { userId } = await auth();
  const user = await currentUser();
  const whoami = await callWhoami();
  const role = (user?.publicMetadata as { role?: string } | undefined)?.role;
  const isSuperAdmin = role === "super_admin";

  return (
    <main className="flex flex-1 flex-col gap-6 p-10">
      <header className="flex items-center justify-between border-b border-black/10 pb-4 dark:border-white/10">
        <div className="flex items-center gap-6">
          <h1 className="text-2xl font-semibold">Admin dashboard</h1>
          <nav className="flex items-center gap-4 text-sm">
            <Link href="/merchants" className="text-zinc-600 hover:underline dark:text-zinc-400">
              Restaurants →
            </Link>
            {isSuperAdmin && (
              <Link href="/admins" className="text-zinc-600 hover:underline dark:text-zinc-400">
                Admins →
              </Link>
            )}
          </nav>
        </div>
        <UserButton />
      </header>

      <section className="rounded-lg border border-black/10 p-6 dark:border-white/10">
        <h2 className="mb-2 text-lg font-medium">Signed in as (Clerk session)</h2>
        <p className="text-sm text-zinc-700 dark:text-zinc-300">
          {user?.primaryEmailAddress?.emailAddress}
        </p>
        <p className="mt-1 font-mono text-xs text-zinc-500">userId: {userId}</p>
        <p className="mt-1 font-mono text-xs text-zinc-500">
          role (public_metadata): {role ?? "(unset)"}
          {isSuperAdmin && " ← super admin"}
        </p>
      </section>

      <section className="rounded-lg border border-black/10 p-6 dark:border-white/10">
        <h2 className="mb-2 text-lg font-medium">
          Backend <code className="font-mono text-sm">GET /api/whoami</code>
        </h2>
        {whoami.ok ? (
          <pre className="overflow-x-auto rounded bg-black/5 p-4 text-xs dark:bg-white/5">
            {JSON.stringify(whoami.data, null, 2)}
          </pre>
        ) : (
          <div className="rounded border border-red-500/40 bg-red-500/5 p-4 text-sm text-red-700 dark:text-red-400">
            <p className="font-medium">Backend call failed</p>
            <p className="mt-1 font-mono text-xs">{whoami.error}</p>
            <p className="mt-2 text-xs text-zinc-600 dark:text-zinc-400">
              Is <code>go run .</code> running in <code>apps/backend/</code>?
            </p>
          </div>
        )}
      </section>
    </main>
  );
}
