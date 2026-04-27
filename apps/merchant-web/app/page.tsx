import Link from "next/link";
import { SignedIn, SignedOut, UserButton } from "@clerk/nextjs";

export default function Home() {
  return (
    <main className="flex flex-1 flex-col items-center justify-center gap-8 p-10 text-center">
      <div className="flex flex-col gap-2">
        <h1 className="text-4xl font-semibold tracking-tight">Keenu Merchant</h1>
        <p className="text-zinc-600 dark:text-zinc-400">
          Restaurant owner &amp; staff portal — manage your menu, orders, and team.
        </p>
      </div>
      <SignedOut>
        <Link
          href="/sign-in"
          className="rounded-full bg-black px-6 py-3 text-white dark:bg-white dark:text-black"
        >
          Sign in
        </Link>
      </SignedOut>
      <SignedIn>
        <div className="flex items-center gap-4">
          <Link
            href="/dashboard"
            className="rounded-full bg-black px-6 py-3 text-white dark:bg-white dark:text-black"
          >
            Go to dashboard
          </Link>
          <UserButton />
        </div>
      </SignedIn>
    </main>
  );
}
