import { auth, currentUser } from "@clerk/nextjs/server";
import { UserButton } from "@clerk/nextjs";

export default async function Account() {
  const { userId } = await auth();
  const user = await currentUser();

  return (
    <main className="flex flex-1 flex-col gap-6 p-10">
      <header className="flex items-center justify-between border-b border-black/10 pb-4 dark:border-white/10">
        <h1 className="text-2xl font-semibold">My account</h1>
        <UserButton />
      </header>

      <section className="rounded-lg border border-black/10 p-6 dark:border-white/10">
        <h2 className="mb-2 text-lg font-medium">Signed in as</h2>
        <p className="text-sm text-zinc-700 dark:text-zinc-300">
          {user?.primaryPhoneNumber?.phoneNumber ?? "(no phone on file)"}
        </p>
        <p className="mt-1 font-mono text-xs text-zinc-500">userId: {userId}</p>
      </section>

      <section className="rounded-lg border border-black/10 p-6 dark:border-white/10">
        <h2 className="mb-2 text-lg font-medium">Coming soon</h2>
        <ul className="list-inside list-disc text-sm text-zinc-700 dark:text-zinc-300">
          <li>Past orders</li>
          <li>Saved addresses</li>
          <li>Favourite restaurants</li>
        </ul>
      </section>
    </main>
  );
}
