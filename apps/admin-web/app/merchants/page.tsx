import Link from "next/link";
import { auth } from "@clerk/nextjs/server";
import { UserButton } from "@clerk/nextjs";
import { CreateMerchantForm } from "./create-form";

type MerchantSummary = {
  orgId: string;
  name: string;
  slug: string;
  createdBy: string;
};

async function fetchMerchants(): Promise<
  | { ok: true; data: MerchantSummary[] }
  | { ok: false; error: string }
> {
  const api = process.env.NEXT_PUBLIC_API_URL;
  if (!api) return { ok: false, error: "NEXT_PUBLIC_API_URL not set" };
  try {
    const { getToken } = await auth();
    const token = await getToken();
    if (!token) return { ok: false, error: "no Clerk token" };
    const res = await fetch(`${api}/api/admin/merchants`, {
      headers: { Authorization: `Bearer ${token}` },
      cache: "no-store",
    });
    const body = await res.text();
    if (!res.ok) return { ok: false, error: `${res.status} ${body}` };
    const json = JSON.parse(body);
    return { ok: true, data: json.merchants ?? [] };
  } catch (e) {
    return { ok: false, error: e instanceof Error ? e.message : String(e) };
  }
}

export default async function MerchantsPage() {
  const result = await fetchMerchants();

  return (
    <main className="flex flex-1 flex-col gap-6 p-10">
      <header className="flex items-center justify-between border-b border-black/10 pb-4 dark:border-white/10">
        <div className="flex items-center gap-4">
          <Link href="/dashboard" className="text-sm text-zinc-500 hover:underline">
            ← Dashboard
          </Link>
          <h1 className="text-2xl font-semibold">Restaurants</h1>
        </div>
        <UserButton />
      </header>

      <section className="rounded-lg border border-black/10 p-6 dark:border-white/10">
        <h2 className="mb-4 text-lg font-medium">Onboard a new restaurant</h2>
        <CreateMerchantForm />
      </section>

      <section className="rounded-lg border border-black/10 p-6 dark:border-white/10">
        <h2 className="mb-4 text-lg font-medium">Existing restaurants</h2>
        {!result.ok ? (
          <div className="rounded border border-red-500/40 bg-red-500/5 p-4 text-sm text-red-700 dark:text-red-400">
            <p className="font-medium">Could not load restaurants</p>
            <p className="mt-1 font-mono text-xs">{result.error}</p>
            <p className="mt-2 text-xs text-zinc-600 dark:text-zinc-400">
              Likely cause: the backend doesn&apos;t have <code>CLERK_MERCHANT_SECRET_KEY</code> yet.
            </p>
          </div>
        ) : result.data.length === 0 ? (
          <p className="text-sm text-zinc-500">No restaurants yet. Create the first one above.</p>
        ) : (
          <ul className="divide-y divide-black/10 text-sm dark:divide-white/10">
            {result.data.map((m) => (
              <li key={m.orgId} className="flex items-center justify-between py-3">
                <div>
                  <p className="font-medium">{m.name}</p>
                  <p className="font-mono text-xs text-zinc-500">{m.slug}</p>
                </div>
                <span className="font-mono text-xs text-zinc-500">{m.orgId}</span>
              </li>
            ))}
          </ul>
        )}
      </section>
    </main>
  );
}
