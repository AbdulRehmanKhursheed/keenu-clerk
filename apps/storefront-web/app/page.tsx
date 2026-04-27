import Link from "next/link";
import { SignedIn, SignedOut, UserButton } from "@clerk/nextjs";

export default function Home() {
  return (
    <main className="flex flex-1 flex-col items-center justify-center gap-8 p-10 text-center">
      <div className="flex flex-col gap-2">
        <h1 className="text-4xl font-semibold tracking-tight">Keenu</h1>
        <p className="text-zinc-600 dark:text-zinc-400">
          Order from your favourite restaurants. Sign in with your phone number.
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
            href="/account"
            className="rounded-full bg-black px-6 py-3 text-white dark:bg-white dark:text-black"
          >
            My account
          </Link>
          <UserButton />
        </div>
      </SignedIn>
    </main>
  );
}
