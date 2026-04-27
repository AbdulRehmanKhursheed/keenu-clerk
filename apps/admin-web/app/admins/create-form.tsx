"use client";

import { useState, useTransition } from "react";
import { useAuth } from "@clerk/nextjs";
import { useRouter } from "next/navigation";

type Result = {
  userId: string;
  email: string;
  role: string;
  signInUrl: string;
  message: string;
};

export function CreateAdminForm() {
  const { getToken } = useAuth();
  const router = useRouter();
  const [pending, startTransition] = useTransition();
  const [result, setResult] = useState<Result | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [email, setEmail] = useState("");
  const [firstName, setFirstName] = useState("");
  const [lastName, setLastName] = useState("");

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
        const res = await fetch(`${api}/api/admin/admins`, {
          method: "POST",
          headers: {
            Authorization: `Bearer ${token}`,
            "Content-Type": "application/json",
          },
          body: JSON.stringify({ email, firstName, lastName }),
        });
        const body = await res.text();
        if (!res.ok) {
          setError(`${res.status} ${body}`);
          return;
        }
        setResult(JSON.parse(body));
        setEmail("");
        setFirstName("");
        setLastName("");
        router.refresh();
      } catch (e) {
        setError(e instanceof Error ? e.message : String(e));
      }
    });
  }

  return (
    <div className="flex flex-col gap-4">
      <form onSubmit={submit} className="grid grid-cols-1 gap-3 sm:grid-cols-[1fr_1fr_1fr_auto]">
        <input
          type="email"
          placeholder="Email"
          required
          value={email}
          onChange={(e) => setEmail(e.target.value)}
          className="rounded border border-black/15 px-3 py-2 text-sm dark:border-white/20 dark:bg-transparent"
        />
        <input
          type="text"
          placeholder="First name (optional)"
          value={firstName}
          onChange={(e) => setFirstName(e.target.value)}
          className="rounded border border-black/15 px-3 py-2 text-sm dark:border-white/20 dark:bg-transparent"
        />
        <input
          type="text"
          placeholder="Last name (optional)"
          value={lastName}
          onChange={(e) => setLastName(e.target.value)}
          className="rounded border border-black/15 px-3 py-2 text-sm dark:border-white/20 dark:bg-transparent"
        />
        <button
          type="submit"
          disabled={pending}
          className="rounded bg-black px-4 py-2 text-sm text-white disabled:opacity-50 dark:bg-white dark:text-black"
        >
          {pending ? "Creating…" : "Create admin"}
        </button>
      </form>

      {error && (
        <div className="rounded border border-red-500/40 bg-red-500/5 p-4 text-sm text-red-700 dark:text-red-400">
          <p className="font-medium">Create failed</p>
          <p className="mt-1 font-mono text-xs whitespace-pre-wrap">{error}</p>
        </div>
      )}

      {result && (
        <div className="rounded border border-emerald-500/40 bg-emerald-500/5 p-4 text-sm">
          <p className="font-medium text-emerald-700 dark:text-emerald-400">
            Created admin &quot;{result.email}&quot; — sign-in link below.
          </p>
          <dl className="mt-3 grid grid-cols-[auto_1fr] gap-x-4 gap-y-1 text-xs">
            <dt className="text-zinc-500">User ID</dt>
            <dd className="font-mono">{result.userId}</dd>
            <dt className="text-zinc-500">Role</dt>
            <dd className="font-mono">{result.role}</dd>
            <dt className="text-zinc-500">Sign-in URL</dt>
            <dd>
              <a
                href={result.signInUrl}
                target="_blank"
                rel="noreferrer"
                className="font-mono break-all text-blue-600 underline dark:text-blue-400"
              >
                {result.signInUrl}
              </a>
            </dd>
          </dl>
          <p className="mt-3 text-xs text-zinc-600 dark:text-zinc-400">
            Copy this link to the new admin. Expires in 3 days.
          </p>
        </div>
      )}
    </div>
  );
}
