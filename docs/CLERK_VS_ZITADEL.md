# Clerk vs Zitadel for Keenu — Meeting Defense Brief

**Audience:** Malik (defending Clerk) + the k-one team (proposing Zitadel), 2026-04-24 6 PM.

**Purpose:** Give you a decision framework that lets you defend *the right answer* for Keenu's context — which is not automatically "Clerk wins" or "Zitadel wins." Read §1 first; the rest is ammunition.

> ⚠️ **I could not access `github.com/bazaartechnologies/k-one` with the GH token on this machine** (user `AbdulRehmanKhursheed` is not a member of the `bazaartechnologies` org). So every claim below about what the *other stream* is doing with Zitadel is **inferred from Zitadel's public capabilities, not their actual code**. Push them to show their repo during the meeting. If they've built something genuinely different from what I describe, update this doc afterward.

---

## 1. TL;DR — the answer you want to walk in with

The real question is not "Clerk or Zitadel?" It's **"what's the cost of being wrong, at what scale, on what axis?"**

**My honest recommendation based on what I know about Keenu:**

> **Hybrid is optimal. All-Clerk is defensible *only* for MVP. All-Zitadel is overkill unless your 12-month customer count exceeds ~100k.**

- **Admin + Merchant tiers (10s–low-1000s of users): use Clerk.** B2B multi-tenant Organizations, invitations, sign-in tokens, and the Next.js SDK are best-in-class. This is what we built. Ship it.
- **Storefront tier (potentially 100k+ customers, phone-OTP-heavy, Pakistan SMS):** **this is where Clerk breaks down** and Zitadel (or any OIDC-native alternative with a pluggable SMS provider) wins. See §4.

Walk in not defending "all Clerk forever" — defend **"Clerk for B2B panels, open question for storefront."** That's the strongest, most honest position. It disarms the opposition because you're agreeing with their strongest point.

If the meeting must pick one: **Clerk wins on time-to-market, Zitadel wins at scale**. Ask: *"When do we need storefront at scale — 3 months or 18?"* The answer dictates the call.

---

## 2. What we actually built (proof, not promise)

You have working code today. They have to show theirs.

- `apps/backend/internal/auth/clerk.go` — JWT verification across 3 Clerk apps routed by `iss`, with a clean `Identity{Kind, UserID, OrgID, OrgRole, AdminRole}` model and 3 composable middlewares (`RequireKind`, `RequireAdminRole`, `RequireOrgRole`).
- `apps/backend/internal/handler/*` — admin-creates-admin, admin-creates-merchant, owner-invites-staff. All three end-to-end tested today.
- `apps/admin-web`, `apps/merchant-web`, `apps/storefront-web` — three Next.js portals, each talking to its own Clerk app. Role-aware UI with defense-in-depth backend gating.

**What this proves:** Clerk is sufficient for Keenu's B2B admin and merchant tiers. Anyone arguing otherwise has to refute a working implementation, not a design doc.

**What this does *not* prove:** That Clerk is the right tool for the storefront. We validated admin and merchant. Storefront phone+OTP is Pro-gated and blocked by Pakistan SMS gateway concerns (see §4).

---

## 3. Clerk — honest strengths and weaknesses

### Strengths (for Keenu specifically)

| Strength | Why it matters for Keenu |
|----------|--------------------------|
| **B2B Organizations are a first-class concept** | One restaurant = one Clerk Org. Staff = org members. `org:admin` vs `org:cashier` is exactly the model we need. Zitadel models multi-tenancy too (via Organizations + Projects), but Clerk's opinionated model maps 1:1 to a restaurant SaaS. |
| **Organization invitations built in** | Owner invites cashier → Clerk handles email → invitee signs up → auto-joined as `org:cashier`. Zero custom invitation infra. We wrote ~30 lines of Go to wire this; Zitadel equivalent is significantly more. |
| **Sign-in tokens for admin-created users** | Admin creates merchant → backend mints a one-time token → `?__clerk_ticket=` URL lands the owner directly in-app. Exactly the "operator creates user, sends them a magic link" flow we need. |
| **Session-token customization** | We inject `role` and `org_role` into the JWT itself so the backend doesn't need a second API call per request. 10-minute config change. |
| **Next.js SDK** | `<SignIn/>`, `<UserButton/>`, `clerkMiddleware()` — the DX is the best in the industry. Zitadel integrates via generic OIDC libraries; no dedicated Next.js SDK. |
| **Zero ops** | No Postgres to run, no HA to worry about, no patching. For a small team shipping fast, this is a 5-person-week saving. |
| **Compliance out of the box** | SOC 2 Type 2, GDPR. If Keenu ever lands enterprise customers, this matters. |

### Weaknesses (honest)

| Weakness | Why it matters for Keenu |
|----------|--------------------------|
| **Cloud-only, data in US/EU** | Pakistan data sovereignty? SBP regulations if payments touch auth data? Customer PII on foreign infrastructure is a regulatory and political risk. This is a **real** concern; don't hand-wave it. |
| **SMS is Twilio-only, no pluggable provider** | Twilio-to-Pakistan SMS is ~$0.05/msg and unreliable. Jazz/Telenor/local gateways are ~$0.005/msg. At 100k customers × 2 OTPs/month that's **$100/mo with Jazz, $10k/mo with Twilio**. This is **the single strongest argument against Clerk for storefront.** |
| **Phone+OTP is Pro-gated (paywalled)** | Free tier won't do phone. Starts at $25/mo Pro, but the phone auth itself layers on top. |
| **Per-MAU pricing** | Free up to 10k MAUs, then ~$0.02/MAU. At 500k customers that's $10k/mo just for Clerk. Zitadel self-hosted is $0. Zitadel Cloud is action-priced, cheaper at volume. |
| **Vendor lock-in** | Data export exists but migrating off Clerk means re-verifying every user (password hashes don't transfer cleanly to all IdPs). Zitadel uses standard OIDC; easier to migrate *away from*. |
| **Closed source** | If Clerk has an outage, Keenu is down. If Clerk raises prices 3x, you pay or rebuild. |

---

## 4. Zitadel — honest strengths and weaknesses (inferred, not from their repo)

### Strengths (for Keenu specifically)

| Strength | Why it matters for Keenu |
|----------|--------------------------|
| **HTTP webhook for SMS / email providers** | Plug Jazz, Telenor, local SMS gateway — any HTTP endpoint. This is **Zitadel's killer feature for Pakistan**. Clerk cannot do this. |
| **Self-hostable, Apache 2.0** | Run on-prem, in Pakistan, on any cloud region. Data sovereignty solved. No per-MAU cost. |
| **Zitadel Cloud exists** | Don't want to self-host? Their cloud is action-priced, not MAU-priced. Generally much cheaper at scale than Clerk. |
| **Standard OIDC / OAuth2** | Portable. If Zitadel goes away, migrating to Auth0 / Keycloak / anything else is mechanical. |
| **Event-sourced architecture → strong audit** | Every change is an event. Great for compliance reviews. Clerk has audit logs too, but less granular. |
| **Actions (custom scripts at login/signup)** | Want to enrich the JWT with a database lookup? Run a custom script in Zitadel. Clerk has webhooks but no in-request script execution. |
| **Multi-tenancy model is richer** | Zitadel's Organizations + Projects + Grants is more flexible than Clerk's flat Orgs model. Overkill for Keenu today, but useful if you ever white-label. |

### Weaknesses (honest)

| Weakness | Why it matters for Keenu |
|----------|--------------------------|
| **Self-hosting is real ops burden** | Postgres HA, backups, upgrades, monitoring. If the k-one team is small, this bites. |
| **No dedicated Next.js SDK** | Integrate via generic OIDC (next-auth, better-auth, custom). More code; more bugs. The DX gap is real. |
| **Hosted login UI is functional but less polished than Clerk** | Customizable, but you'll spend time on it. Or build your own UI and use Zitadel's session API. |
| **B2B multi-tenancy is configurable but less opinionated** | You'll make more design decisions. "One org per restaurant" works, but you have to set it up yourself. |
| **Smaller ecosystem** | Fewer Stack Overflow answers, fewer example repos, fewer tutorials. Hiring-wise: devs with Zitadel experience are rarer than Clerk. |
| **Zitadel Cloud is EU (Germany) / US for data regions — no Pakistan** | If you go Zitadel Cloud you *still* have data residency issues; only self-host solves this. |

---

## 5. The decision matrix — apply to Keenu's actual context

| Axis | Question to answer | If yes → Clerk | If yes → Zitadel |
|------|--------------------|----------------|------------------|
| **Time to market** | Do we need identity shipping in <4 weeks? | ✅ | ❌ (2+ wk self-host bring-up) |
| **Scale (storefront)** | Will storefront have >100k MAU in 12 months? | ❌ ($ destroyer) | ✅ |
| **SMS cost / reliability** | Must customer OTP go via a Pakistan SMS gateway? | ❌ (Twilio-locked) | ✅ (webhook) |
| **Data residency** | Must customer PII stay in Pakistan? | ❌ | ✅ (self-host only) |
| **Ops capacity** | Do we have DevOps/SRE to run Postgres HA? | N/A (no ops) | ✅ |
| **DX for Next.js / B2B** | Is dev-velocity on the admin/merchant panels critical? | ✅ | ❌ |
| **Compliance (enterprise)** | Will we sell to customers demanding SOC 2 before GA? | ✅ (ready now) | ⚠️ (you own the audit) |
| **Budget predictability** | Is it OK for identity to cost ~$0.02/MAU/month? | ✅ (if scale is small) | ✅ (flat self-host cost) |
| **Vendor risk tolerance** | Are we OK being dependent on Clerk staying solvent/reasonable? | ✅ | ❌ |

**Count the ✅s for your context. That's the call.**

---

## 6. Likely counter-arguments and responses

**Them: "Clerk is closed source, we can't own it."**
- You: Agreed for the storefront. **Not for the admin/merchant panels** — the OIDC lock-in risk on 50 admin users is zero. For storefront, point conceded; let's talk about Zitadel there.

**Them: "Zitadel is cheaper at scale."**
- You: Correct for storefront. **For 50 admins and 500 merchants, Clerk is under $50/month** — the cheapness argument doesn't apply. The real question is whether we want to unify the stack or run hybrid.

**Them: "Pakistan SMS requires our gateway — Clerk can't do it."**
- You: **That's our strongest shared concern.** Clerk cannot. This is why I'm arguing hybrid or Zitadel-for-storefront. *Do not try to defend Clerk here — it's indefensible.*

**Them: "We can do B2B orgs in Zitadel too."**
- You: You can. Show me the code. We did Clerk in 2 days; what's your timeline?

**Them: "Two IdPs is complexity we shouldn't take on."**
- You: **This is their strongest argument.** Counter: our backend already routes JWTs by issuer — adding a Zitadel issuer is ~20 lines. The frontend apps are already separate (3 Next.js apps). The "two IdPs" cost is one more entry in a resolver map. Weigh that against saving $100k/year in SMS costs.

**Them: "What about the customer data we've already put in Zitadel?"**
- You: Nothing committed yet on either side that's production data. No sunk cost to honor.

**Them: "Clerk had outages last month."**
- You: Every cloud has outages. Zitadel Cloud has had them too. Self-hosted Zitadel has whatever uptime our Postgres+K8s can give it. This argument cuts both ways.

**Them: "We want data sovereignty."**
- You: Genuine concern. For B2B panels, data volume is tiny and risk is low. For storefront PII, **you're right** — Clerk can't solve this. That's the hybrid argument.

---

## 7. Questions to ask them (that expose assumptions)

Walking in with questions is stronger than walking in with defenses.

1. **"What's your projected customer MAU at 12 months? 24 months?"** If they don't have a number, their cost argument is handwaving. If the number is <100k, the Zitadel cost advantage is small.
2. **"Which SMS provider are you wired to in your POC?"** If Twilio: they haven't actually solved the Pakistan problem, they just kicked the can. If Jazz/local: ask for the webhook config — this is worth seeing.
3. **"How are you doing B2B orgs and invitations?"** Zitadel supports both but it's configuration-heavy. Show them our 30-line invitation handler and ask for the equivalent.
4. **"Who owns the Zitadel self-hosted infra?"** If no named owner, production will bite. This isn't a dig; it's a practical question. Clerk removes this question entirely.
5. **"What's the migration story if Zitadel the company goes away?"** Their strongest answer: "we self-host, we own the data." Fine. But that only works if you're willing to actually self-host on day one — running Zitadel Cloud has similar vendor risk to Clerk.
6. **"Have you tested Pakistan SMS delivery end-to-end?"** Testing is cheap; don't commit to a stack before running an OTP round-trip.
7. **"What's the cost of each approach at your projected MAU?"** Make them put numbers on the table. If they can't, the "scale" argument is theater.

---

## 8. Non-negotiable facts both teams should agree on

Use these to ground the conversation:

1. **Clerk cannot integrate a local Pakistani SMS gateway.** Fact. No amount of arguing changes this.
2. **Clerk's per-MAU pricing model does not scale linearly with Keenu's likely storefront growth.** Fact.
3. **Zitadel self-hosting carries real ops burden that Keenu has not yet staffed for.** Fact, assuming your current headcount.
4. **Our Clerk implementation works end-to-end today for admin, merchant, and staff tiers.** Verified 2026-04-24.
5. **Neither team has tested storefront phone+OTP end-to-end with a Pakistan recipient.** Both sides need to do this before the real call.

---

## 9. The framing that lets you win

Don't frame this as **"my tool vs your tool."** Frame it as **"what's the cost of each tradeoff for *this* business over *this* time horizon?"**

When you concede Zitadel's storefront strengths, you gain credibility for defending Clerk on admin/merchant. When they concede Clerk's B2B panel strengths, you gain a hybrid proposal. **The hybrid answer is the one the business should probably pick.** It also happens to be the one where you already have working code.

If forced to pick one:
- **For ≤3-month MVP horizon: Clerk.** Ship, measure, migrate later.
- **For ≥12-month production horizon with scale ambitions: Zitadel (or hybrid).** Eat the cost now to avoid rebuilding in a year.

---

## 10. Pre-meeting checklist

- [ ] Get access to `github.com/bazaartechnologies/k-one` (or confirm the real name). Until you've seen their actual code, every claim about "what they're doing" is guessing.
- [ ] Know your storefront MAU projection for 12 and 24 months. Without this number you cannot argue cost.
- [ ] Know whether storefront phone+OTP is mandatory for launch or can defer to email.
- [ ] Know the compliance / legal team's stance on customer PII location.
- [ ] Have the working admin → merchant → staff flow ready to demo if asked.
- [ ] Read §1 and §6 one more time.

---

## Appendix A — Facts and figures worth memorizing

- **Clerk pricing (as of 2025):** Free up to 10k MAU. Pro starts ~$25/mo. Per-MAU overage ~$0.02. SMS via Twilio at Twilio's rates (~$0.05/msg to PK).
- **Zitadel Cloud pricing:** Free for dev. Paid tiers action-priced (sub-cent per action). Self-host: infra cost only.
- **Twilio SMS to Pakistan:** ~$0.05/msg.
- **Local Pakistan SMS gateways:** ~$0.005–0.01/msg typical. Bulk contracts lower.
- **Our Clerk setup cost in engineering time:** ~1.5 days end-to-end (validated 2026-04-24).
- **Typical Zitadel self-host bring-up:** 1–2 weeks for a production-ready cluster (Postgres HA, monitoring, auth UI customization).

## Appendix B — Source links

These are all Clerk/Zitadel public docs — no insider info. Worth opening in tabs before the meeting so you can pull up specifics:

- Clerk Organizations docs — model + invitations
- Clerk Session Token customization — the template we used for `role` / `org_role`
- Clerk pricing page — bring up the MAU math
- Zitadel Actions docs — their equivalent of webhooks-in-the-request-path
- Zitadel SMS notification provider docs — the HTTP webhook story
- Zitadel self-hosting docs — bring up the Postgres/ops footprint
