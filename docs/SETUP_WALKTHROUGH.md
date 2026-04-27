# Keenu Identity — Setup Walkthrough

End-to-end bring-up of the 4-tier identity model on Clerk. This is the exact sequence we ran on 2026-04-24; follow it to reproduce on a fresh machine or a fresh Clerk account.

---

## 1. Prerequisites

- Node 20+, pnpm 9+
- Go 1.22+
- A Clerk account (one account — all three apps live under it)
- Three free ports: `3001`, `3002`, `3003` (web) and `8888` (backend)

---

## 2. Create three Clerk applications

Sign in at [dashboard.clerk.com](https://dashboard.clerk.com) and create three apps under the same account:

| Clerk app          | Sign-in method       | Organizations | Sign-up          |
|--------------------|----------------------|---------------|------------------|
| **keenu-admin**    | email + password     | **OFF** (Danger Zone → Disable) | invite-only |
| **keenu-merchant** | email + password     | **ON** (1 org per restaurant) | invite-only |
| **keenu-storefront** | email + password (phone+OTP is Pro-gated — see [Known issues](#known-issues-and-gotchas)) | off | public |

For each app, copy the **Publishable key** and **Secret key** from the Clerk dashboard's API keys page.

---

## 3. Clerk dashboard configuration

Ordered sequence — each step depends on the previous. Do them in this order on **every** new Clerk account.

### 3a. keenu-admin

1. **Configure → Sessions → Customize session token → Edit**. Replace the JSON with:
   ```json
   { "role": "{{user.public_metadata.role}}" }
   ```
   Save. This surfaces `publicMetadata.role` in the JWT as a top-level `role` claim, which the backend reads for super-admin gating.

2. **Configure → User & Authentication → Email, Phone, Username**: Email = contact + sign-in ON. Phone = OFF.

3. **Organizations**: Danger Zone → disable organizations entirely. Admins don't belong to orgs; this removes Clerk's "Choose organization" prompt after sign-in.

4. **Configure → Account Portal → Redirects**:
   - After sign-up fallback: `/dashboard`
   - After sign-in fallback: `/dashboard`

5. **Users** → create your first admin manually (e.g. `malik.abdul@bazaartech.com`). Then **Edit user → Public metadata**:
   ```json
   { "role": "super_admin" }
   ```
   This is **Saad's tier** — only super_admins can create other admins.

### 3b. keenu-merchant

1. **Configure → Sessions → Customize session token → Edit**:
   ```json
   {
     "org_id": "{{org.id}}",
     "org_slug": "{{org.slug}}",
     "org_role": "{{org.role}}"
   }
   ```
   Save. Without this, the JWT has no org claims and `RequireOrgRole("org:admin")` fails with `no active organization`.

2. **Configure → User & Authentication → Email, Phone, Username**: Email as contact + sign-in ON. **Sign-up with email: ON** (required for org invitations — without it, Clerk rejects invites with `invitations_not_supported`). **Email verification code: ON**.

3. **Configure → Organizations**:
   - Enable organizations
   - Set **Membership required** for users (every merchant user must belong to at least one org)
   - Add custom org roles (Organizations → Roles). The default set includes `org:admin` and `org:member`. **Add three custom roles** to the same role set:
     - `org:cashier`
     - `org:menu_editor`
     - `org:order_viewer`

4. **Configure → Account Portal → Redirects**:
   - After sign-up fallback: `/dashboard`
   - After sign-in fallback: `/dashboard`

### 3c. keenu-storefront

1. **Configure → User & Authentication**: Email ON (sign-in + sign-up). Phone is Pro-only — leave off until billing is upgraded.
2. **Organizations**: disabled (customers don't belong to orgs).
3. **Account Portal → Redirects** → `/account` for both fallbacks.

---

## 4. Environment wiring

Copy each app's `.env.example` to `.env.local` and fill in the Clerk keys.

### `apps/backend/.env.example`
```bash
CLERK_ADMIN_PUBLISHABLE_KEY=pk_test_...
CLERK_ADMIN_SECRET_KEY=sk_test_...
CLERK_MERCHANT_PUBLISHABLE_KEY=pk_test_...
CLERK_MERCHANT_SECRET_KEY=sk_test_...
CLERK_STOREFRONT_PUBLISHABLE_KEY=pk_test_...
CLERK_STOREFRONT_SECRET_KEY=sk_test_...
ALLOWED_ORIGINS=http://localhost:3001,http://localhost:3002,http://localhost:3003
ADMIN_WEB_URL=http://localhost:3001
MERCHANT_WEB_URL=http://localhost:3002
STOREFRONT_WEB_URL=http://localhost:3003
```

Each Next.js app needs the publishable key for its **own** Clerk app only — never cross-wire them. Example for `apps/admin-web/.env.local`:
```bash
NEXT_PUBLIC_CLERK_PUBLISHABLE_KEY=pk_test_... # keenu-admin's pk
CLERK_SECRET_KEY=sk_test_...                   # keenu-admin's sk (used by Next.js middleware/API routes)
NEXT_PUBLIC_BACKEND_URL=http://localhost:8888
```

---

## 5. Install and run

```bash
pnpm install
# in four terminals — or background them:
pnpm --filter backend dev          # :8888
pnpm dev:admin                     # :3001
pnpm dev:merchant                  # :3002
pnpm dev:storefront                # :3003
```

---

## 6. The flow (what we validated on 2026-04-24)

### 6a. Saad creates a new admin (super_admin only)

1. Sign in at `localhost:3001` as Saad (`public_metadata.role = "super_admin"`).
2. Dashboard shows an **"Admins →"** nav link (hidden for plain admins).
3. `/admins` → fill email → **Create**.
4. Backend route: `POST /api/admin/admins`, gated by `ClerkAuth → RequireAdminRole("super_admin")`.
5. Handler in `apps/backend/internal/handler/admin_admins.go`:
   - Creates user in **keenu-admin** via `client.CreateUser(PublicMetadata: {"role": "admin"})`
   - Creates a 3-day sign-in token via `client.CreateSignInToken`
   - Returns a sign-in URL shaped `http://localhost:3001/sign-in?__clerk_ticket=<token>` — **this bypasses Clerk's hosted `accounts.dev` redirect**; the Clerk Next.js SDK consumes the ticket in-app.
6. Send the URL to the new admin. They click → set password → signed in as `role=admin`.

### 6b. Admin creates a merchant (restaurant)

1. Sign in at `localhost:3001` as any admin.
2. `/merchants` → fill restaurant name + owner email → **Create**.
3. Backend route: `POST /api/admin/merchants`, gated by `RequireKind(KindAdmin)` (any admin, super or not).
4. Handler in `admin_merchants.go`:
   - Creates user in **keenu-merchant** (note: different Clerk app, different secret key)
   - Creates a Clerk Organization with that user as creator (org:admin)
   - Creates a 3-day sign-in token
   - Returns `http://localhost:3002/sign-in?__clerk_ticket=<token>`
5. Owner clicks link → sets password → signed in at merchant-web with `xanders · org:admin`.

### 6c. Merchant owner invites staff

1. Sign in at `localhost:3002` as the owner.
2. Dashboard shows **"Staff →"** link only because `org_role === "org:admin"`.
3. `/staff` → email + role dropdown (Cashier / Menu editor / Order viewer) → **Invite**.
4. Backend route: `POST /api/merchant/staff`, gated by `RequireKind(KindMerchant) + RequireOrgRole("org:admin")`.
5. Handler in `merchant_staff.go`:
   - Maps role key → `org:cashier` / `org:menu_editor` / `org:order_viewer` (rejects anything else so callers can't crown themselves `org:admin`)
   - Calls `client.CreateOrganizationInvitation(orgID, ...)` on keenu-merchant
6. Clerk emails the invitee. They click the link → Clerk's sign-up flow → auto-joins the org with the right role.

### 6d. Customer self-signup (storefront)

Customers sign up themselves at `localhost:3003/sign-up` — no backend step. Email on free tier, phone+OTP when upgraded.

---

## 7. Architecture summary

```
┌──────────────┐     ┌──────────────┐     ┌──────────────┐
│  admin-web   │     │ merchant-web │     │storefront-web│
│  :3001       │     │   :3002      │     │   :3003      │
│  keenu-admin │     │keenu-merchant│     │ keenu-storefront │
└──────┬───────┘     └──────┬───────┘     └──────┬───────┘
       │                    │                    │
       │   Bearer <jwt>     │                    │
       └────────────────────┴────────────────────┘
                            │
                       ┌────▼─────┐
                       │  backend │ :8888  (go-zero)
                       │          │
                       │ ClerkAuth middleware:
                       │   - peek `iss` from JWT
                       │   - route to matching JWKS
                       │     (3 Clerk apps = 3 issuers)
                       │   - verify RS256 signature
                       │   - attach Identity{Kind,UserID,OrgID,OrgRole,AdminRole}
                       │
                       │ Then one of:
                       │   - RequireKind(admin|merchant|storefront)
                       │   - RequireAdminRole("super_admin")
                       │   - RequireOrgRole("org:admin")
                       └──────────┘
```

Key file: `apps/backend/internal/auth/clerk.go`. Every protected route composes `ClerkAuth` + one gating middleware; the Identity struct is the single source of truth for authorization decisions.

---

## 8. Known issues and gotchas

These bit us during setup — document so the next person doesn't re-discover them.

| Gotcha | Symptom | Fix |
|--------|---------|-----|
| No session-token template on keenu-merchant | Backend 403 `no active organization` even though frontend shows `org:admin` | Add `org_id` / `org_slug` / `org_role` claims in the session-token template (step 3b.1) |
| Email sign-up disabled on keenu-merchant | `invitations_not_supported` error on staff invite | Turn on "Sign-up with email" + a verification method (step 3b.2) |
| Clerk's hosted `accounts.dev` page has no Home URL | After sign-up, user lands on "You're signed in but Clerk cannot redirect" | Set Account Portal → After sign-up/sign-in fallback paths (step 3b.4 / 3a.4); OR bypass entirely by using `?__clerk_ticket=` URLs that the Next.js SDK consumes in-app (already done in our handlers) |
| Dev-mode Clerk "new device" verification | Sign-in from a fresh browser prompts for an email code that never arrives (fake emails) | Expected; use a real email or `+` aliasing (`you+essam@bazaartech.com`). Not a bug. |
| `org:admin` comes from Clerk's default role set — custom roles must be *added to the same set* | "Cannot create role set" when trying to create a second set | Don't create a new set; Organizations → Roles → edit the existing default set and add three custom roles |
| Phone+OTP on keenu-storefront is Pro-gated | Clerk refuses to enable phone sign-in on hobby tier | Use email as fallback until plan is upgraded (or pick a different IdP — see `CLERK_VS_ZITADEL.md`) |

---

## 9. What's NOT done yet

- **Custom `/sign-up` page on merchant-web** — staff invitations currently land on Clerk's `accounts.dev` hosted sign-up rather than an in-app page. Polish pass.
- **`/select-restaurant` page** — the middleware redirects users with no active org here, but the page itself is a stub.
- **Phone+OTP storefront flow** — requires Clerk Pro plan OR a migration to a different IdP.
- **Production Clerk instance** — we're on dev mode. Prod Clerk needs custom domain + real SMTP.
- **CI/CD, observability, audit logging** — none of this is in place.
- **Tests** — no tests on the backend auth middleware. High priority to add before we trust this in prod.

---

## 10. Reference — files that matter

```
apps/backend/
  main.go                              — route wiring, middleware composition
  internal/auth/clerk.go               — JWT verify + Identity + gating middlewares
  internal/clerk/client.go             — HTTP client for Clerk Backend API
  internal/clerk/users.go              — CreateUser, UpdateUser, ListUsers
  internal/clerk/organizations.go      — CreateOrganization, ListOrganizations
  internal/clerk/invitations.go        — org invitations + memberships
  internal/clerk/sign_in_tokens.go     — one-time sign-in tokens (3-day expiry)
  internal/handler/admin_admins.go     — super_admin only
  internal/handler/admin_merchants.go  — any admin
  internal/handler/merchant_staff.go   — org:admin only
  internal/config/config.go            — env loading, AppURLs for ticket URL construction

apps/admin-web/
  middleware.ts                        — Clerk middleware, route matchers
  app/sign-in/                         — consumes __clerk_ticket
  app/dashboard/                       — role-aware nav (hides Admins for non-super)
  app/admins/                          — super_admin UI
  app/merchants/                       — any-admin UI

apps/merchant-web/
  middleware.ts                        — requires active org for /dashboard + /staff
  app/sign-in/                         — consumes __clerk_ticket
  app/dashboard/                       — role-aware nav (hides Staff for non-org:admin)
  app/staff/                           — org:admin UI

apps/storefront-web/
  app/sign-up/                         — public customer signup
  app/sign-in/                         — public customer signin
  app/account/                         — signed-in customer home
```
