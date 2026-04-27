import Link from "next/link";
import { auth, currentUser } from "@clerk/nextjs/server";
import { OrganizationSwitcher, UserButton } from "@clerk/nextjs";

export default async function Dashboard() {
  const { userId, orgId, orgSlug, orgRole } = await auth();
  const user = await currentUser();
  const isOwner = orgRole === "org:admin";

  return (
    <main className="flex flex-1 flex-col gap-6 p-10">
      <header className="flex items-center justify-between border-b border-black/10 pb-4 dark:border-white/10">
        <div className="flex items-center gap-6">
          <h1 className="text-2xl font-semibold">Merchant dashboard</h1>
          <nav className="flex items-center gap-4 text-sm">
            {isOwner && (
              <Link href="/staff" className="text-zinc-600 hover:underline dark:text-zinc-400">
                Staff →
              </Link>
            )}
          </nav>
        </div>
        <div className="flex items-center gap-3">
          <OrganizationSwitcher
            hidePersonal
            afterSelectOrganizationUrl="/dashboard"
            afterCreateOrganizationUrl="/dashboard"
          />
          <UserButton />
        </div>
      </header>

      <section className="rounded-lg border border-black/10 p-6 dark:border-white/10">
        <h2 className="mb-2 text-lg font-medium">Signed in as</h2>
        <p className="text-sm text-zinc-700 dark:text-zinc-300">
          {user?.primaryEmailAddress?.emailAddress}
        </p>
        <p className="mt-1 font-mono text-xs text-zinc-500">userId: {userId}</p>
      </section>

      <section className="rounded-lg border border-black/10 p-6 dark:border-white/10">
        <h2 className="mb-2 text-lg font-medium">Active restaurant</h2>
        <dl className="grid grid-cols-[auto_1fr] gap-x-4 gap-y-1 text-sm">
          <dt className="text-zinc-500">Org ID</dt>
          <dd className="font-mono">{orgId ?? "—"}</dd>
          <dt className="text-zinc-500">Slug</dt>
          <dd className="font-mono">{orgSlug ?? "—"}</dd>
          <dt className="text-zinc-500">Role</dt>
          <dd className="font-mono">{orgRole ?? "—"}</dd>
        </dl>
      </section>

      <section className="rounded-lg border border-black/10 p-6 dark:border-white/10">
        <h2 className="mb-2 text-lg font-medium">Role-scoped actions (TODO)</h2>
        <ul className="list-inside list-disc text-sm text-zinc-700 dark:text-zinc-300">
          <li><b>owner</b>: invite staff, assign roles, view billing</li>
          <li><b>menu_editor</b>: edit menu items &amp; pricing</li>
          <li><b>cashier</b>: take orders, process payments</li>
          <li><b>order_viewer</b>: read-only order feed</li>
        </ul>
      </section>
    </main>
  );
}
