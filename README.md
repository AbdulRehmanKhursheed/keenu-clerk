# keenu-identity

Identity layer for Keenu (Bazaar's restaurant platform). Three Next.js portals backed by Clerk + a shared go-zero backend.

## Structure

```
apps/
  admin-web/        Next.js — Bazaar/Keenu staff onboard merchants (email auth)
  merchant-web/     Next.js — restaurant owners & staff (email auth + Clerk Orgs)
  storefront-web/   Next.js — customers browse/order (phone auth)
  backend/          go-zero — single API, validates JWTs from all 3 Clerk apps
packages/           shared TS packages (later)
```

## Clerk applications

Three separate Clerk applications live under the same Clerk account:

| App              | Auth method        | Organizations | Sign-up         |
|------------------|--------------------|---------------|-----------------|
| keenu-admin      | email + password   | off           | invite-only     |
| keenu-merchant   | email + password   | **on** (1 org per restaurant) | public (for now) |
| keenu-storefront | phone + OTP        | off           | public          |

## Local dev

```bash
pnpm install
pnpm dev:admin       # http://localhost:3001
pnpm dev:merchant    # http://localhost:3002
pnpm dev:storefront  # http://localhost:3003
```

Each app reads its own `.env.local` — see `apps/<name>/.env.example`.
# keenu-clerk
