# Meeting Findings — Clerk vs Zitadel for Keenu One

**Date:** 2026-04-24, for the 6 PM decision meeting.
**Basis:** Our Clerk implementation (validated end-to-end today) + a file-level read of the k-one team's `feat/identity-platform` branch + their architecture ADR v2.0.

This supersedes the speculative sections of `CLERK_VS_ZITADEL.md`. That doc was written before I had their code; this one is grounded in what they actually built.

---

## 1. What you should walk in saying — the honest single-tool answer

**Hybrid is off the table.** Two identity vendors = two dashboards, two SDKs, two outage blast radii, two on-call runbooks, two migration stories. The license cost is the least of it. If we're picking one, we're picking one.

**The honest answer given their ADR's scale targets (18k merchants, 2–5M consumer MAU at 24–36mo) is Zitadel.** Three axes make this unavoidable:

1. **Cost.** Clerk per-MAU pricing at 3.5M consumer MAU is ~$840k/yr. Zitadel self-host is ~$100–150k/yr including infra + SRE. ~$700k/yr delta at the stated target. Even negotiated Clerk enterprise pricing ($0.005/MAU) is still ~$200k/yr vs ~$0 marginal for Zitadel.
2. **Cross-restaurant consumer SSO** (Kababjees customer logs in at OPTP with the same account). Their ADR commits to this. **Clerk cannot do this natively** — per-app user directories are siloed. Requires a 4th custom Clerk app + manual sync glue. That's a rebuild either way.
3. **Pakistan data residency.** No Clerk region exists for Pakistan or Bahrain. If PDPA passes or SBP tightens in the next 24 months, Clerk is ruled out for consumer PII. Zitadel self-host in AWS Bahrain (me-south-1) solves this.

**The Clerk-everywhere case exists, but only if leadership pre-commits to three things staying false for 24+ months:**
- Cross-restaurant consumer SSO is **not** a product requirement (against their own ADR)
- Phone-OTP is **never** needed on storefront (Jazz/Telenor integration impossible on Clerk)
- Pakistan data residency **never** becomes mandatory (betting against the regulatory trajectory)

If any one of those becomes true, you're rebuilding on Zitadel anyway, at higher cost, with live customer data to migrate. **That's the scenario that actually has two tools — Clerk now, Zitadel later.**

### The pitch to walk in with

Pivot from defender to technical lead:
> "I went deep on Clerk for two days. It works — admin, merchant, and staff flows are validated end-to-end. But reading the k-one ADR carefully, the scale targets and the cross-restaurant consumer SSO commitment make Clerk the wrong 24-month tool. I'd rather we unify on Zitadel and bring the lessons from my implementation — specifically the invitation UX, the in-app sign-in ticket pattern, and the clean 4-tier RBAC model — into their stack. That's the lower total cost than shipping Clerk and rebuilding in 18 months."

**This is the strongest professional move.** It shows you can update beliefs based on evidence. Defending a losing technical position makes you look attached; conceding with a clear carry-over plan makes you look senior.

### The narrow case where Clerk wins

Only defend Clerk if **all three** of these are true in the meeting:
1. Phase 1 is the real decision horizon (≤6 months, ≤50k consumer MAU), AND
2. Leadership explicitly accepts a rebuild at Phase 2, AND
3. Cross-restaurant consumer SSO is officially deferred out of the Phase 1 product scope

If anyone in the room says "we want Kababjees customers to flow into OPTP" or "PDPA is coming" or "we're scaling hard," the Clerk defense collapses. Don't die on this hill.

---

## 2. What WE built (your proof)

Validated end-to-end today with real JWT verification and real Clerk API traffic:

| Flow | Gated by | Endpoint | File |
|---|---|---|---|
| Saad (super_admin) creates admin | `RequireAdminRole("super_admin")` | `POST /api/admin/admins` | `internal/handler/admin_admins.go` |
| Admin creates restaurant + owner | `RequireKind(admin)` | `POST /api/admin/merchants` | `internal/handler/admin_merchants.go` |
| Owner (org:admin) invites staff | `RequireKind(merchant) + RequireOrgRole("org:admin")` | `POST /api/merchant/staff` | `internal/handler/merchant_staff.go` |
| JWT verification across 3 Clerk apps | Route by `iss` → JWKS | `ClerkAuth` middleware | `internal/auth/clerk.go` |

**Three Next.js portals:** admin-web (3001), merchant-web (3002), storefront-web (3003) — each bound to its own Clerk app, with role-aware UI + defense-in-depth on the backend.

**Invitation UX:** admin-created users receive a `?__clerk_ticket=` URL that lands them directly in-app, bypassing the Clerk hosted sign-in page. This is clean; they don't have an equivalent.

**What we haven't built:** cross-restaurant consumer SSO, branch-level scoping, audit logging, self-hosted data residency path, phone-OTP storefront flow.

---

## 3. What THEY built (findings from the code)

**Stack:** Go 1.26 + go-zero (same as us) + Postgres 16 + GORM. Zitadel Cloud (`kababjees-5gpm3k.us1.zitadel.cloud`). React 19 + Vite + `react-oidc-context` on the frontend.

**Token verification:** OAuth2 **introspection** (runtime API call to Zitadel per request), not JWKS. This is slower than our JWKS-based verification — they pay a round-trip to Zitadel on every authenticated request. At scale this will hurt latency; not a blocker today.

**Multi-tenancy:** 1 Zitadel org per restaurant + project grants + role keys (owner/manager/cashier/waiter/kitchen/accountant). **Branch-level scoping in their local DB** (`branches`, `employee_branches.primary_branch_id`, `authorized_branch_ids[]`). We have nothing equivalent — Clerk has no concept of branches.

**Authorization:** Middleware + in-handler role checks. No composable middleware stack like our `RequireKind + RequireOrgRole`. Role checks happen ad-hoc inside each handler (`if !authCtx.IsGrantedRole("owner") && ...`). Our gating is more uniform.

**Permissions:** Stored as JSON in Zitadel org metadata (`role_perms_*` keys), resolved server-side. Avoids our repeated-claim-in-JWT model. Cleaner for per-org role customization.

**Flows implemented:**
- ✅ Admin onboards org + owner user
- ✅ Owner creates staff (but staff get credentials provisioned upfront — no invitation link)
- ❌ No invitation flow (like our `?__clerk_ticket=` URL pattern)
- ❌ No consumer self-signup
- ❌ No SMS/OTP wiring (despite Zitadel supporting it via HTTP webhook)
- ❌ No admin portal frontend yet
- ❌ No consumer frontend yet

**Maturity:** MVP+. Zero tests, no CI, no observability, limited error handling. **Roughly on par with ours.**

**Their ADR (architecture doc) says:**
- Phase 1: Zitadel Cloud Pro, ~$200/mo, email+Google SSO only, **phone-OTP deferred**
- Phase 2 (~month 18): migrate to self-hosted Zitadel in **AWS Bahrain (me-south-1)** — same codebase, lightweight migration
- Targets: 15 merchants → 18k, ~500 staff → 200k, ~50k consumer MAU → **2–5M consumer MAU** at 24–36 months
- Industry pattern: two separate directories (merchant vs consumer), cross-restaurant consumer SSO following the Shop Pay / Toast guest-account model
- Compliance framing: SBP PSD Circular 04/2025 (MFA on password reset, 2hr cool-off, device fingerprinting), SBP BPRD 01/2023 Cloud Outsourcing Framework

This is a serious document. The industry-pattern analysis is right. The scale targets are honest. The phased Cloud → self-host path is smart.

---

## 4. Pakistan-specific comparison

| Axis | Our Clerk setup | Their Zitadel setup |
|---|---|---|
| **Data residency (PDPA, SBP cloud framework)** | US/EU only. No Pakistan/Bahrain option at any price. | Phase 1 US/EU (Zitadel Cloud). **Phase 2 AWS Bahrain self-host** — regional residency achievable. |
| **SBP Cloud Outsourcing Framework (BPRD 01/2023)** | Foreign cloud with regulated PII. Needs explicit SBP sign-off. Can be done but adds audit burden. | Same Phase 1 position. Phase 2 self-host in regional cloud sidesteps the foreign-cloud clauses entirely. |
| **SBP PSD Circular 04/2025 (MFA on password reset, 2hr contact-change cool-off, device fingerprinting)** | Clerk supports MFA + session management + device tracking. Cool-off logic would need custom code. | Zitadel supports same primitives. They'd also have to build cool-off logic. **Roughly tied.** |
| **Pakistan SMS gateway (Jazz/Telenor/Kaleem)** | ❌ Twilio-only. Pakistan delivery is ~$0.05/msg, unreliable. **No webhook escape hatch.** | ✅ HTTP webhook to any provider. Can wire Jazz/Telenor at ~$0.005/msg. **Not yet wired in their repo, but architecturally possible.** |
| **Phone-OTP (Phase 1)** | Pro-gated. Also Twilio-locked even on Pro. | Their ADR explicitly drops phone-OTP from Phase 1 — **so the SMS argument is neutralized for v1.** But they've kept the door open for Phase 2. |
| **SBP incident response / data export** | Clerk APIs exist but you're subject to their SLA and retention policies. | Self-host Phase 2 = full control. Cloud Phase 1 = similar to Clerk. |
| **Audit logs / retention (12mo+)** | Clerk has audit events via API + dashboard. Retention depends on plan. | Zitadel is event-sourced by design. Every change is a durable event. Better audit story when regulators ask. |
| **Compliance certifications** | SOC 2 Type 2, HIPAA-ready, ISO 27001. Strong. | Zitadel Cloud is SOC 2 + ISO 27001. Self-host compliance is your own problem. |

**Net Pakistan verdict:**
- **Phase 1 (6 months, email+password, no phone-OTP):** roughly tied. Both viable under current Pakistan regulations with the right SBP notifications.
- **Phase 2+ (data residency mandatory, volumes grow, phone-OTP likely mandatory for consumers):** **Zitadel wins decisively.** Bahrain self-host + webhook SMS is a compliance and cost story Clerk cannot tell.

If Keenu's legal/compliance lead cares about PDPA passing in the next 24 months (and they should), Zitadel is the less risky foundation.

---

## 5. Production scale comparison (12 → 36 months)

### 5a. Cost math at their stated scale targets

Inputs from their ADR:
- 24–36 month target: **18,000 merchants, ~200k staff, 2–5M consumer MAU**
- Phase 1 (6 mo): 15 merchants, ~500 staff, ~50k consumer MAU

Rough annual identity cost at the 36-month target (ballpark, not a quote):

| Component | Clerk | Zitadel self-host | Zitadel Cloud (Enterprise) |
|---|---|---|---|
| Admin+Merchant (200.5k MAU total) | ~$4k/mo at $0.02/MAU over 10k free = **~$48k/yr** | **~$0 marginal** (infra covers both) | **~$200/mo base + actions** |
| Consumer (3.5M MAU midpoint) | $0.02/MAU × 3.49M = **~$840k/yr** | **~$0 marginal** (infra scales with DB) | Action-priced, probably **~$30–80k/yr** |
| Infra (Postgres HA, k8s, monitoring) | $0 | **~$30–60k/yr AWS Bahrain** | $0 |
| SMS (if phone-OTP enabled at 3.5M customers, 2 OTPs/user/yr via Jazz) | **~$35k/yr** (plus Twilio markup) | **~$35k/yr** (direct Jazz contract) | Same |
| Ops staff (0.25–0.5 SRE for self-host) | $0 | **$25–50k/yr** | $0 |
| **Estimated total at 36mo** | **~$900k/yr** | **~$90–145k/yr** | **~$40–90k/yr** |

**Numbers are indicative, not audited.** But the shape is clear: at the stated scale, Clerk costs ~10× more than either Zitadel path.

### 5b. Other scale dimensions

| Dimension | Clerk at scale | Zitadel at scale |
|---|---|---|
| **Latency (Karachi → auth)** | Clerk US/EU edges. ~150–300ms from PK. | Zitadel Cloud: similar. **Self-host Bahrain: <50ms.** Their ADR targets <100ms — achievable only with self-host. |
| **Auth hot path cost** | JWT verification is local via JWKS (what we do) — very fast. ✅ | **Their current code uses introspection (RPC to Zitadel per request)** — much slower. They'd need to switch to JWT+claims like us before scale. This is a real concern in their implementation, not Zitadel itself. |
| **Cross-restaurant consumer SSO** | ❌ Clerk per-app users are siloed. Customer at Kababjees has no account at OPTP. **Would require a 4th custom Clerk app + manual user-sync glue.** | ✅ Their Shop Pay / Toast-guest model is native — one consumer directory, any restaurant queries it. **This is the single biggest architectural win for their approach.** |
| **Vendor risk at scale** | If Clerk raises prices 3x, 3.5M-MAU customer gets a $2.5M/yr bill. Migration cost at that point is months of engineering. | Self-host removes this. Cloud mitigates it (you can migrate your hosted data to self-host without rewriting code). |
| **Data portability** | Clerk export exists but requires user re-auth; password hashes don't port cleanly everywhere. | Standard OIDC. Portable by design. |
| **Branch hierarchy (per their ADR & code)** | We'd have to build this from scratch on top of Clerk. | Already modeled in their DB. |

**Net scale verdict:** at the stated 24–36 month targets, **Zitadel wins on cost, latency, consumer SSO, and vendor risk** — convincingly. Clerk's advantages (DX, invitation UX, 3-app separation) are genuine but don't offset the scale gap.

---

## 6. Where Clerk genuinely wins (don't concede these)

These are the things to anchor on in the meeting — the specific axes where our choice is better:

1. **Multi-app isolation via issuer routing is simpler.** Three Clerk apps, three issuers, one Go function. Their Zitadel setup with one instance + two projects (merchant, consumer) is also fine, but architecturally less isolated.
2. **Sign-in ticket flow for admin-created users.** `?__clerk_ticket=` URL lands the user in-app without a password step on first login. They manually set passwords upfront — a worse UX.
3. **Organization invitations are first-class in Clerk.** Owner invites staff → Clerk emails → invitee signs up → auto-joined with the right role. They have no invitation flow at all; staff are provisioned with credentials by the owner.
4. **`org:admin` / `org:cashier` role slugs are Clerk-native.** No DB table, no join. Their role→permission map lives in Zitadel metadata — works, but more moving parts.
5. **Next.js SDK DX is in a different class.** `<SignIn/>`, `<UserButton/>`, `clerkMiddleware()`, `currentUser()`. Their `react-oidc-context` setup is more boilerplate, more bugs, more re-auth edge cases to debug.
6. **Time-to-market proven.** We went zero → validated 4-tier in ~2 days. Their MVP+ is at a similar maturity but they've been working on it longer (inferred from the ADR versioning — v1 was Auth0+Firebase, v2 is Zitadel, meaning at least one pivot).
7. **Session-token customization is dead simple.** 10-minute config change in the Clerk dashboard to surface `role` or `org_role` as a top-level JWT claim. Zitadel has Actions but they're more code.

---

## 7. Where Zitadel genuinely wins (concede these)

Don't fight on these. Agreement here gives you credibility on §6.

1. **Cross-restaurant consumer SSO is native.** Clerk would require an entirely separate architecture (a 4th Clerk app + custom cross-app user sync, OR abandoning Clerk Orgs).
2. **Data residency path to AWS Bahrain.** Clerk has no equivalent. Phase 2 compliance is a real requirement.
3. **SMS gateway pluggability via HTTP webhook.** Pakistan SMS economics require this eventually. Clerk cannot offer it at any plan tier.
4. **Scale economics.** At 3.5M consumer MAUs, the cost delta is ~$700k/yr in Zitadel's favor. This is not hand-wavy.
5. **Branch-level authorization model.** They have it; we'd have to build it from scratch.
6. **Event-sourced audit log.** Better compliance story than Clerk's API-only audit events.
7. **Open source + standards-based.** OIDC everywhere. Portable. No single-vendor risk.
8. **Industry pattern alignment.** Their two-directory, cross-tenant-consumer-SSO design matches Toast, Shopify, Square, Stripe. Ours doesn't.

---

## 8. Recommended decision framework for the meeting

Force the room to answer these three questions in order. **Their ADR has already answered all three against Clerk.** If leadership agrees with their ADR, the call is made.

**Q1: What's the 24–36 month consumer MAU target?**
- If <100k → Clerk is viable long-term. Cost delta is small.
- If 100k–1M → Clerk is painful but survivable. Migration cost at that point is ~1–2 engineer-months.
- **If 1M+ (their ADR: 2–5M) → Clerk is architecturally wrong. Pick Zitadel now.**

**Q2: Is cross-restaurant consumer SSO a product commitment?**
- If yes (their ADR: yes — Shop Pay model) → Clerk cannot deliver this cleanly. **Zitadel.**
- If no → Clerk is viable for consumer.

**Q3: Does legal/compliance need customer PII in Pakistan / Bahrain within 24 months?**
- If yes (PDPA trajectory suggests this) → Clerk is ruled out for consumer tier. **Zitadel.**
- If no → either works.

**Since two-tool hybrid is off the table**, and the three answers above point to Zitadel for consumer, the admin+merchant tier follows. Unifying on a single stack (Zitadel) is cheaper operationally than running two, even if we lose some Clerk DX on the panel side.

**Your strongest position:** "Zitadel for everything. My Clerk implementation's invitation UX, in-app sign-in ticket pattern, and 4-tier RBAC model become requirements for the Zitadel build. Two weeks of porting beats eighteen months of operating two stacks and then migrating anyway."

---

## 9. Three things to ask them directly

These questions either validate their approach or expose gaps. Don't be hostile; they're legitimate.

1. **"Your current Zitadel verification is introspection, not JWKS. At 3.5M MAU that's a hot-path round-trip on every request. What's the plan to move to JWT claims?"** — If they haven't thought about it, their scale story is shaky on execution. If they have a plan, great.

2. **"You don't have invitation flows yet. Onboarding 500 staff in Phase 1 means 500 manual password provisions. What's the plan?"** — They'll need to build what we already built. Concrete work estimate.

3. **"Your ADR commits to AWS Bahrain in Phase 2. Who owns the infra? What's the SRE plan?"** — If there's no named owner, Phase 2 migration is at risk, which weakens the "we'll self-host when it matters" narrative.

---

## 10. One-paragraph summary for leadership (if asked)

> "Both streams have working MVPs of comparable maturity. The k-one stream's architecture — two separate directories (merchant vs consumer), cross-restaurant consumer SSO, phased Zitadel Cloud to self-hosted Bahrain — aligns with how Toast, Shopify, and Square actually structure this problem. At the ADR's stated 24–36 month target of 2–5M consumer MAUs, Clerk's per-user pricing becomes untenable (~$700k/yr cost premium), Clerk has no data residency path to Pakistan or Bahrain, and Clerk cannot deliver cross-restaurant consumer SSO natively. A hybrid-vendor approach was considered but rejected — running two identity systems doubles operational surface without solving the scale problem. My recommendation is to unify on Zitadel and carry over the specific wins from the Clerk implementation: organization-invitation flow, in-app sign-in ticket pattern, and the 4-tier RBAC middleware model. Two weeks of porting beats eighteen months of operating two stacks and a forced migration later."

---

## 11. Pre-meeting 30-minute checklist

- [ ] Read §1, §6, §7, §10 again. These are the lines you need to deliver.
- [ ] Have our working admin → merchant → staff demo ready to run on localhost if asked.
- [ ] Know the three numbers: 18k merchants, 200k staff, 2–5M consumer MAU (from their ADR).
- [ ] Know the three costs: ~$900k/yr Clerk vs ~$100k/yr Zitadel at that scale (order of magnitude).
- [ ] Be ready to concede §7 items without defensiveness. It builds credibility.
- [ ] Have the three questions in §9 written on a sticky note.
- [ ] **Internalize the pivot:** you are walking in to propose "unify on Zitadel, carry Clerk learnings forward." Not "Clerk everywhere." Not hybrid. That's the honest answer and the professionally strongest move.

## 12. The carry-over pitch (if you choose to unify on Zitadel)

If the room lands on Zitadel, here is what to volunteer to port from the Clerk implementation. Framing these as requirements rather than rework makes you part of the winning stream, not the losing one.

1. **Organization-invitation flow.** Our `POST /api/merchant/staff` handler (`apps/backend/internal/handler/merchant_staff.go`) calls Clerk's invitation API with a role mapping (`cashier` → `org:cashier`, etc.) that rejects anything not in the allow-list. Their Zitadel implementation has no invitation flow — staff are manually provisioned. This is a couple of days to port: Zitadel supports email invitations via their Management API + a custom sign-up URL.
2. **In-app sign-in ticket pattern.** Our admin-creates-merchant flow returns `http://localhost:3002/sign-in?__clerk_ticket=<token>` so the user lands inside the app instead of bouncing through a hosted auth portal. Zitadel has one-time password / setup-link equivalents — build the same pattern there.
3. **Composable gating middleware.** Our `ClerkAuth → RequireKind → RequireAdminRole/RequireOrgRole` stack (`apps/backend/internal/auth/clerk.go`) is cleaner than their ad-hoc in-handler `if !authCtx.IsGrantedRole(...)` checks. Port the middleware shape; swap the claim extraction.
4. **Per-issuer JWT verification with JWKS.** Our `ClerkAuth` middleware routes by `iss` claim to the right JWKS. Their current Zitadel setup uses **introspection** (RPC per request) — fine for MVP, too slow at scale. Port our JWKS-caching pattern; they'll need this before 1M MAU anyway.
5. **Defense-in-depth UI gating.** Our frontends check roles before rendering nav (`Staff →` only for `org_role === "org:admin"`), but the backend is authoritative. Clean pattern; re-apply on their React app.
6. **Session-token template idea.** We put `role` and `org_role` claims directly in the JWT so the backend doesn't need a second lookup per request. Zitadel's equivalent is Actions — recommend they set up an action to inject the same claim shape so the port is mechanical.

**Presented right, this is ~1.5–2 engineer-weeks of carry-over work. Worth it given the alternative is running two stacks.**
