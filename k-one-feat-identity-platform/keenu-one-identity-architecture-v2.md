# Keenu One — Identity Domain Architecture

**Document type:** Architecture Decision Record & Phase 1 Implementation Blueprint
**Audience:** Leadership, Product, Engineering
**Status:** Proposal for review
**Version:** 2.0 (revised — Zitadel-first path)

---

## Executive Summary

Keenu One's first domain is Identity. Two decisions shape everything else:

1. **Do we run one identity system or two?** (One for merchant staff AND consumers, or separated directories?)
2. **Which vendor(s) do we pick, and when do we migrate?**

After surveying how Square, Toast, Shopify, Clover, and Stripe structure their platforms, evaluating nine identity providers, and mapping the options against Pakistan's regulatory and economic realities, the recommendation is:

> **Two separate identity directories, both operated on a single vendor: Zitadel.** Run two isolated Zitadel instances — one for merchant identity, one for consumer identity — starting on **Zitadel Cloud Pro** (~$200/month total across both instances). Migrate to **self-hosted Zitadel in AWS Bahrain (me-south-1)** around month 18 when cost, scale, or data-residency requirements warrant it. The migration is lightweight because Zitadel Cloud and self-hosted run the exact same codebase.

Authentication methods in Phase 1 are **email + password** and **Google SSO** for both populations. Phone numbers are stored as a contact attribute (to call customers, coordinate delivery, call employees) but **phone-OTP login is out of scope for v1** — it can be added later without redesigning the system.

This is version 2.0 of the document. Version 1.0 recommended Auth0 + Firebase. Section 9 explains why we revised the call.

---

## 1. Business & Feature Requirements

### 1.1 What we are building

Keenu One is the platform layer being built on top of Keenu's existing payments and POS footprint (18,000 installed merchants). Think Square or Toast for Pakistan — one connected universe of POS, payments, loyalty, ordering, and analytics. Identity is the first domain because every other domain depends on it.

### 1.2 Two distinct user populations

**Merchant users (staff of the businesses using Keenu One).**
- A merchant (restaurant/retail business) has one or more branches.
- Each branch employs staff in roles such as Owner, Manager, Cashier, Waiter, Kitchen, Accountant.
- Roles carry granular permissions (who can issue refunds, open the cash drawer, view reports, edit the menu, hire staff).
- Owners need to manage their own staff without Keenu intervention (self-service).
- Some merchants will want to store redacted CNIC numbers for their employees (last 4 digits displayed; full CNIC vaulted).
- Phone numbers for staff are required (for operational calls, shift coordination).

**Consumer users (end customers of those businesses).**
- A customer registers on any Keenu-One-powered restaurant (e.g. Kababjees) and creates credentials.
- When that same customer later uses another Keenu-One-powered restaurant (e.g. OPTP), they can log in with the same credentials — **cross-restaurant SSO**.
- Profile data (name, delivery addresses, preferences) is portable; loyalty and order history stay per-restaurant.
- Login methods in Phase 1: **email + password** and **Google SSO**.
- Phone number is stored for delivery calls; it is not used as a login factor in v1.

### 1.3 Non-functional requirements

| Dimension | Requirement |
|---|---|
| Scale (pilot) | 15 merchants, ~500 staff, ~50,000 consumer MAUs within 6 months |
| Scale (target) | 18,000 merchants, ~200,000 staff, 2–5M consumer MAUs within 24–36 months |
| Latency | <100ms auth round-trip from Karachi/Lahore/Islamabad |
| Data residency | Phase 1: SBP-compliant offshore acceptable. Phase 2: regional (Bahrain/Mumbai) required before draft Pakistan PDPA likely passes |
| Security | SBP PSD Circular 04/2025 — MFA for password reset, ≥2-hour cool-off on contact change, device fingerprinting |
| Self-service | Merchant owners invite and manage their own staff; consumers self-register |
| Auditability | Every login, role change, and permission grant is logged and retained 12+ months |

### 1.4 Explicit scope exclusions for Phase 1

- **Phone-OTP login** (both merchant and consumer). Phone numbers are stored, not authenticated.
- **Biometric login** (fingerprint/face).
- **CNIC-based authentication** (CNIC is stored for HR/compliance, never used as a login credential).
- **Federated B2B SSO (SAML/OIDC)** for merchants who want to bring their own IdP. Reassess in Phase 2.

---

## 2. Industry Patterns: How Mature Platforms Structure Identity

Before picking a vendor, it is worth looking at how every serious platform in this category has solved the same problem. The pattern is remarkably consistent.

| Platform | Merchant identity | Consumer identity | Unified? | Hierarchy depth | Cross-tenant consumer SSO |
|---|---|---|---|---|---|
| **Square** | `TeamMember` (per seller, `is_owner` flag) | `Customer` per seller | **Separate** | 3 levels (Merchant → Location → TeamMember) | No |
| **Toast** | `Employee` bound to `Restaurant` GUID | "Local by Toast" guest account | **Separate** | **4–5 levels** (Group → Sub-group → Restaurant → Employee → Job) | **Yes** — one guest account across all Toast OO sites |
| **Shopify** | `StaffMember` (REST User resource) | `Customer` per shop + Shop Pay wallet | **Separate** | 3–4 levels (Org → Shop → Location → Staff) | **Yes** — Shop Pay (150M+ users) |
| **Clover** | `Employee` with ADMIN/MANAGER/EMPLOYEE system roles | `Customer` per merchant | **Separate** | 2 levels (flattest) | No |
| **Stripe** | Connected `Account` + `Person` sub-objects | `Customer` + Stripe Link wallet | **Separate** | 2 levels | **Yes** — Stripe Link (email + OTP/passkey) |

### 2.1 Three patterns that are universal

**1. Merchant staff and consumers live in separate directories.** Zero exceptions across the five platforms surveyed. Even Shopify — a company fanatical about consolidation — keeps `StaffMember` and `Customer` in different tables with different APIs.

**2. The merchant model is a hierarchy: Organization → Location → Employee → Role → Permission.** Toast goes deepest (Restaurant Groups can nest). Clover is the shallowest (just Merchant → Employee) and is the most constrained for chains. For a platform like Keenu One that must serve both single-branch cafés and 50-branch chains, the Toast model is the right reference.

**3. Cross-tenant consumer SSO uses a shared consumer directory owned by the platform.** Shop Pay, Stripe Link, and Toast's guest account all follow this shape: email is the primary identifier, the platform operates one consumer database that every merchant's storefront can read against, and the consumer's payment methods / addresses / order history flow automatically. Square is the notable holdout that never built this, and it shows up in Square's weaker consumer-side conversion versus Shop Pay.

### 2.2 What this means for Keenu One

We should copy the Toast model for merchants (deep hierarchy with nestable organization groups for chains) and the Shop Pay model for consumers (single platform-operated directory, email as key). Designing a single unified directory instead would put us outside the industry pattern for no benefit we can articulate and with several costs we can.

---

## 3. Decision: Two Separated Identity Directories

The temptation with a greenfield platform is to build one clean user table and treat merchant-vs-consumer as a flag. It is the wrong move. Here is the reasoning in three frames.

### 3.1 The product frame

Consumer identity and merchant identity pull the design in opposite directions:

- A consumer wants **one account that follows them everywhere** on the platform. Cross-restaurant portability is the feature.
- A merchant employee wants **strict scoping to their own branch's data** and never a cross-tenant footprint. Isolation is the feature.

A unified directory forces us to encode "is this user acting as a consumer or as an employee right now?" at every single authorization decision. That flag is a bug magnet, and it creates a product experience where the person logging in has to pick their mode. Every mature platform avoided this.

### 3.2 The security and compliance frame

The two directories have fundamentally different PII profiles:

- **Merchant side:** CNIC numbers, tax identifiers (NTN), bank accounts, wage data, HR records.
- **Consumer side:** Names, delivery addresses, order history, payment method tokens, loyalty balances.

Mixing them multiplies the regulatory scope. SBP's Cloud Outsourcing Framework (BPRD 01/2023) treats the whole directory as material if it contains any regulated PII. Keeping consumer PII in a separate directory keeps the most-regulated perimeter small, which keeps audits fast and change management cheap.

### 3.3 The operational frame

Consumer auth and merchant auth have different failure modes, different attack profiles, and different upgrade cadences:

- Consumer side is read-heavy, spiky (social media drives traffic), targeted by credential stuffing and bot signups.
- Merchant side is write-heavy on role changes, steady in login volume, targeted by insider abuse and credential theft.

Running them in separate isolated instances means a consumer-side incident (DDoS during a viral moment, account-takeover campaign) doesn't knock POS terminals offline, and vice versa. **Blast radius isolation is the non-negotiable operational benefit of separation.**

### 3.4 How the two directories interoperate

A merchant employee who is also a consumer at another restaurant? That is the natural case, not an edge case. The pattern that works — used by both Shopify and Toast — is:

- The link point is the **normalized email** (and optionally hashed phone number).
- When an employee of Restaurant A visits Restaurant B as a diner, they log into the **consumer directory** with their personal email. The merchant directory is never involved.
- If we later want to offer staff-discount programs across the boundary, it is an explicit opt-in "link your consumer account" action inside the employee portal — consent-gated, one-way foreign key, never automatic.

Separation does not prevent interoperability; it just makes interoperability explicit and auditable.

### 3.5 Visualizing the separation

```mermaid
graph TB
    subgraph Merchant["MERCHANT IDENTITY INSTANCE"]
        MIdP[Zitadel Merchant Instance]
        MDB[(Merchant Directory<br/>Orgs • Branches • Staff • Roles)]
        CNIC[(CNIC Vault<br/>KMS-encrypted tokens)]
        MIdP --- MDB
        MDB -. token FK .- CNIC
    end

    subgraph Consumer["CONSUMER IDENTITY INSTANCE"]
        CIdP[Zitadel Consumer Instance]
        CDB[(Consumer Directory<br/>global • cross-restaurant)]
        CIdP --- CDB
    end

    subgraph Apps["KEENU ONE APPLICATIONS"]
        POS[POS terminals]
        Admin[Merchant Admin Portal]
        Site[Restaurant websites]
        Mobile[Consumer mobile app]
    end

    POS --> MIdP
    Admin --> MIdP
    Site --> CIdP
    Mobile --> CIdP

    MIdP -. issues JWT .-> API[Keenu One APIs]
    CIdP -. issues JWT .-> API

    style Merchant fill:#e8f1ff,stroke:#2563eb
    style Consumer fill:#f0fdf4,stroke:#16a34a
    style Apps fill:#fefce8,stroke:#ca8a04
```

---

## 4. Decision: Single Vendor (Zitadel), Two Instances

Having decided the identities must be separate, the next question is whether to operate them on the same vendor or different vendors. This is where v1.0 of this document recommended Auth0 + Firebase. We revised to single-vendor Zitadel after a closer look at the tradeoffs.

### 4.1 Why one vendor is preferable to two

Running two separate vendors (e.g. Auth0 for merchants, Firebase for consumers) has real costs that are easy to overlook in a pilot:

- **Two SDKs, two admin dashboards, two IAM models, two JWT shapes, two upgrade cycles, two contracts, two support channels, two compliance questionnaires.** Manageable, but every item is friction.
- **Cross-identity features get harder.** "Link my consumer account to my staff account for staff discounts" is a straightforward query inside one Zitadel deployment with two instances; across Auth0 + Firebase it's a federation dance with token exchange and data reconciliation.
- **Team knowledge is fragmented.** Deep expertise on Auth0's Actions doesn't transfer to Firebase; deep expertise on Firebase custom claims doesn't transfer to Auth0 Organizations. With one vendor, every engineer's investment compounds.
- **Migration surface area doubles.** If we ever need to change vendors for compliance or cost reasons, we do it twice.

The principle: **one vendor, two instances** captures most of the separation benefits (blast radius, data isolation) while keeping the operational surface unified.

### 4.2 Why Zitadel specifically

The candidates were Auth0, Firebase/GCIP, Clerk, WorkOS, AWS Cognito, Keycloak, Ory, FusionAuth, and Zitadel. Zitadel wins on four dimensions that matter most for Keenu One:

**1. Native hierarchy matches our domain.** Zitadel's Instance → Organization → Project → User model maps 1:1 to Keenu Platform → Restaurant → Branch → Staff. Auth0 Organizations are flat (Branch has to live in `app_metadata`). Firebase has no native RBAC at all.

**2. Cloud → Self-Host is the same codebase.** This is structurally different from every other candidate. Zitadel Cloud and self-hosted Zitadel run identical software, with the same APIs, config, and database schema. Migration is close to a database restore, not a vendor migration. Auth0 → self-host means Auth0 → Keycloak/Ory/Zitadel: a proper 4–8 week vendor migration with password-hash export via support ticket.

**3. Data residency optionality.** When we self-host, we choose the region. AWS me-south-1 (Bahrain) is 40–80ms from Pakistan and is a compliance-friendly jurisdiction under SBP's cloud framework. Auth0 offers private cloud deployments at significantly higher cost; Firebase data lives in Google's multi-region fabric with no per-region pinning.

**4. Pricing is reasonable across the entire growth curve.** Zitadel Cloud Pro is $100/month per instance with 25,000 DAU included. Self-hosted is infrastructure cost only (Apache 2.0 / AGPL 3.0 license is free for our usage). There is no "growth penalty" cliff — Auth0's base price jumps from $150 to $800 the moment we exceed 10 organizations (restaurant #11 onwards).

### 4.3 Tradeoffs of this choice

We are not hiding these. The Zitadel path has real costs to consider:

| Tradeoff | Detail | Mitigation |
|---|---|---|
| **Smaller ecosystem than Auth0** | Fewer Stack Overflow answers, fewer tutorials, smaller community. Iteration speed on edge cases is slower. | Engineering team familiarizes with Zitadel during pilot. Zitadel has paid support available. |
| **Pakistani market penetration is thinner** | Auth0 is used by major PK fintechs; institutional compliance knowledge exists. Zitadel is newer in the region. | Engage SBP compliance team early regardless of vendor. |
| **Zitadel is a smaller company than Okta** | Acquisition / pivot / price-hike risk is non-zero. Zitadel is a Swiss startup. | AGPL license means if Zitadel Cloud ever shuts down, we self-host the same software indefinitely. This is a stronger mitigation than Auth0 offers. |
| **Recent breaking-change upgrades** | Major versions 2025.4, 2025.12, 2026.2 had breaking changes. Downgrades are not supported. | Lock version alignment between Cloud and self-host. Database backup before every upgrade. |
| **License change to AGPL 3.0 in 2025** | If we *modify Zitadel and offer it as a service*, we must disclose modifications. | Non-issue for our use case — we run Zitadel internally to authenticate our platform's users. Confirm with legal. |

### 4.4 The consumer-side tradeoff: Zitadel vs Firebase

The single place where the single-vendor choice has a real alternative is the consumer side. Firebase is dramatically cheaper at consumer scale (millions of MAUs), so it's worth making the tradeoff explicit.

| Criterion | Zitadel (consumer instance) | Firebase |
|---|---|---|
| Email + password, Google SSO | ✅ | ✅ |
| Passkeys / WebAuthn | ✅ included | ⚠ available, some features paid |
| Account linking (email → Google) | ✅ | ✅ |
| Cost at 500K MAU | ~$500–2,500/mo (Cloud) | ~$1,500–2,000/mo |
| Cost at 5M MAU | ~$20K–40K/mo (Cloud) or ~$3K/mo + FTE (self-host) | **~$16K/mo** |
| Data residency | ✅ Bahrain when self-hosted | ❌ Google multi-region, no pin |
| Unified vendor with merchant side | ✅ | ❌ |
| Blast-radius isolation from merchant side | ✅ (separate instance) | ✅ (different vendor) |
| Cross-identity features (staff-as-consumer linking) | ✅ straightforward | ⚠ federation dance |
| Operational load at scale | Higher (we own it if self-hosted) | Lower (Google's problem) |

**The honest read:** Firebase is 5–10x cheaper than Zitadel Cloud specifically at 5M+ MAU because of Google's volume pricing bands. If Keenu One hits hyperscale consumer volumes AND stays on cloud (not self-host), Firebase saves real money. But we don't know yet whether consumer volume will reach 5M or plateau at 500K–1M (the latter is typical for Pakistani payments platforms), and the data-residency benefit of Zitadel is a real Phase 2 strategic advantage that Firebase structurally can't offer.

**Our call:** Start with Zitadel for both sides. Design the consumer integration behind a clean abstraction (a `ConsumerIdentityProvider` interface) so that if we're wrong about consumer scale or economics, we can switch the consumer side to Firebase at Phase 2 (month 12) as a deliberate decision based on real data — actual MAU trajectory, PDPA progress, and self-host readiness. This is a deferred decision, not a dodge; it's the right call to defer because we don't have the inputs to make it well today.

---

## 5. Available Solutions — How Zitadel Compares

The full vendor matrix was evaluated across nine candidates. Here is the summary.

| Vendor | Multi-tenant hierarchy | Cloud → Self-host migration | Consumer scale cost | Verdict |
|---|---|---|---|---|
| **Zitadel** | ✅ Native 4-level (Instance → Org → Project → User) | ✅ **Same codebase** — lightweight | ~$16K/mo (self-host) at 5M MAU | **✅ Recommended** |
| Auth0 B2B | ⚠ Flat orgs + app_metadata | ❌ Proper vendor migration required | Prohibitive at consumer scale | v1.0 recommendation — superseded |
| Firebase / GCIP | ⚠ Tenants (1K default quota) | ❌ Not portable — no self-host | **$16K/mo at 5M MAU (cheapest)** | Fallback for consumer side only |
| Clerk | ⚠ Flat orgs, 10-role cap | ❌ No self-host option | Prohibitive ($118K/mo at 5M MAU) | Pilot only |
| WorkOS + FGA | ✅ Best hierarchy modeling | ❌ No self-host | $10K/mo | Blocked: no Flutter SDK |
| AWS Cognito | ⚠ Groups or pool-per-tenant | ❌ Not portable | $78K/mo | Viable backup |
| Keycloak | ⚠ Realm-per-tenant scale limit ~1K | ✅ Fully self-hostable | Infra cost + FTEs | Red Hat support bundled only |
| Ory Kratos | ❌ Multi-tenancy is commercial add-on | ✅ Self-hostable | Commercial license required | Licensing trap |
| FusionAuth | ✅ Tenants + roles | ✅ Self-hostable | $3,300/mo flat | Source-available, not OSI |

### 5.1 Pricing reality check — what we actually pay

**Zitadel Cloud pricing (April 2026, from zitadel.com/pricing):**

| Plan | Price | Included |
|---|---|---|
| Free | $0 | 100 DAU/month, unlimited users stored, unlimited orgs, 3 IdPs |
| **Pro** | **$100/mo** | **25,000 DAU/month**, 1 custom domain, 3 IdPs, 99.5% SLA |
| Enterprise | Custom | Higher DAU, dedicated data location, 99.9% SLA |

The unit is **DAU (Daily Active Users) summed over the month**. If a cashier logs in on 20 working days, they count as 20 DAU against the Pro plan's 25,000 cap.

**Why we don't start on the Free tier:** the 100 DAU/month cap is tighter than it looks. One restaurant with ~5 active cashiers × 20 working days = 100 DAU-days — the entire free pool in a month. Even a 5-restaurant pilot needs Pro from day one. **Pilot cost: $100/month per instance × 2 instances = $200/month total.**

### 5.2 Concrete merchant-side cost at different scales

| Restaurants | Active staff | Merchant DAU/mo | Plan | Monthly cost |
|---|---|---|---|---|
| 5 | ~120 | ~2,300 | Zitadel Cloud Pro | **$100** |
| 25 | ~600 | ~11,500 | Zitadel Cloud Pro (within 25K cap) | **$100** |
| 50 | ~1,200 | ~23,000 | Zitadel Cloud Pro (near cap) | **$100–150** |
| 100 | ~2,400 | ~46,000 | Zitadel Cloud Pro + overage | **$200–400** |
| 500 | ~12,000 | ~230,000 | Zitadel Cloud Pro + significant overage | **$1,500–3,000** |
| 1,500+ | — | — | **Migrate to self-host** | **~$2,000 infra + 1 FTE** |
| 18,000 (target) | ~200,000 | — | Self-hosted, Bahrain | **~$5,000 infra + 2 FTEs ≈ $25K all-in** |

Compare this to the Auth0 path (which v1.0 recommended):

| Restaurants | Auth0 cost | Zitadel Cloud cost | Delta |
|---|---|---|---|
| 5 | $0–150 | **$100** | About tied |
| 11 | **$800** (forced to Professional) | $100 | Save $700/mo |
| 50 | $870 | $100–150 | Save $720/mo |
| 100 | $933 | $200–400 | Save $533–733/mo |
| 500 | $1,605 | $1,500–3,000 | About tied |
| 18,000 | $25K–80K (Enterprise) | Self-hosted: ~$25K all-in | Save $0–55K/mo + data sovereignty |

The crossover where Auth0's 10-organization cap forces a 5x base-price jump ($150 → $800) is the first major saving. The cumulative savings over 24 months of ramp are substantial, and the ultimate scale cost with self-host is both cheaper and data-sovereign.

---

## 6. Recommended Architecture

### 6.1 Phased deployment

```mermaid
graph LR
    P1["Phase 1<br/>Months 0-12<br/>Up to 50 restaurants"]
    P2["Phase 2<br/>Months 12-24<br/>50-500 restaurants"]
    P3["Phase 3<br/>Months 24+<br/>500-18k restaurants"]

    P1 --> P2 --> P3

    P1 -.- P1Detail["Zitadel Cloud Pro x2 instances<br/>~$200/month<br/>Zero ops load"]
    P2 -.- P2Detail["Parallel deploy self-host<br/>in AWS Bahrain<br/>Dual-write during cutover"]
    P3 -.- P3Detail["Self-hosted Zitadel<br/>AWS me-south-1 Bahrain<br/>2 FTE identity/SRE team"]

    style P1 fill:#dbeafe,stroke:#2563eb
    style P2 fill:#fef3c7,stroke:#d97706
    style P3 fill:#dcfce7,stroke:#16a34a
```

### 6.2 Phase 1 stack (0–12 months, up to 50 merchants and ~500K consumer MAUs)

| Layer | Choice |
|---|---|
| Merchant IdP | **Zitadel Cloud Pro** — merchant instance |
| Consumer IdP | **Zitadel Cloud Pro** — consumer instance |
| Application hosting | AWS **me-south-1 (Bahrain)** |
| CNIC vault | Custom service, AWS KMS + CloudHSM, VPC-isolated, write-only API |
| Auth methods | Email + password, Google SSO (both populations). Phone stored but not authenticated |
| Session | JWT, 15-min access token + rotating refresh token |
| MFA | Email-OTP or TOTP for merchant staff on password-reset and contact-change flows (SBP PSD 04/2025 compliant) |
| Monthly cost | ~$200 (Zitadel Cloud) + ~$2,000 (AWS infra for app, not identity) |

### 6.3 Phase 2 target (12–24 months, approaching 500+ merchants and 1M+ consumer MAUs)

| Layer | Choice |
|---|---|
| Merchant IdP | **Zitadel self-hosted** in AWS me-south-1 — merchant instance |
| Consumer IdP | **Zitadel self-hosted** in AWS me-south-1 — consumer instance (OR Firebase if consumer MAU explodes past 5M) |
| Team | 2 identity/SRE engineers in-house |
| Monthly cost | ~$5,000 (infra) + ~$25K (team) = ~$30K all-in |

### 6.4 Why two instances, not two organizations inside one instance

Zitadel supports both. We run two separate **Instances** because:

- **Isolation.** An incident on the consumer side (DDoS, credential stuffing campaign) cannot take POS terminals offline.
- **Independent upgrades.** We can upgrade the merchant instance on a conservative cadence (monthly changes are risky for POS) and move the consumer instance faster.
- **Independent scaling.** Consumer instance needs read-heavy capacity; merchant instance is write-heavier. Different Postgres configurations.
- **Cleaner audit scope.** When SBP auditors come for the merchant directory, they see only the merchant instance. The consumer instance isn't in scope.

### 6.5 Domain model

```mermaid
erDiagram
    ORGANIZATION ||--o{ BRANCH : "has many"
    ORGANIZATION ||--o{ ROLE : "defines"
    BRANCH ||--o{ EMPLOYEE : "employs"
    EMPLOYEE }o--|| ROLE : "assigned"
    EMPLOYEE ||--o| CNIC_TOKEN : "references"
    CONSUMER ||--o{ CONSUMER_PROFILE : "has per-restaurant"
    ORGANIZATION ||--o{ CONSUMER_PROFILE : "hosts"

    ORGANIZATION {
        uuid organization_id PK
        string legal_name
        string ntn
        string sec_p_number
        string contact_phone
        string contact_email
    }
    BRANCH {
        uuid branch_id PK
        uuid organization_id FK
        string name
        string address
        string contact_phone
        string timezone
    }
    ROLE {
        uuid role_id PK
        uuid organization_id FK
        string name
        string_array permissions
        string scope_type
    }
    EMPLOYEE {
        uuid user_id PK
        uuid organization_id FK
        uuid primary_branch_id FK
        string_array authorized_branch_ids
        string email
        string phone_e164
        string cnic_token
        uuid role_id FK
        string zitadel_user_id
    }
    CNIC_TOKEN {
        uuid token_id PK
        string cnic_last_4
        string kms_ciphertext
    }
    CONSUMER {
        uuid consumer_id PK
        string email
        string phone_e164
        string google_sub
        string zitadel_user_id
    }
    CONSUMER_PROFILE {
        uuid profile_id PK
        uuid consumer_id FK
        uuid organization_id FK
        string loyalty_tier
        string_array saved_addresses
    }
```

Key decisions encoded above:
- `CONSUMER` is global (one row per person across all restaurants). `CONSUMER_PROFILE` is per-restaurant and lazy-created on first visit.
- `EMPLOYEE` carries both a `primary_branch_id` (their home branch) and `authorized_branch_ids[]` (any additional branches they can work at — a cashier who covers two locations).
- `cnic_token` is an opaque reference. The real CNIC lives in `CNIC_TOKEN` under envelope encryption, accessed via a separate service with its own audit trail.
- `role_id` references a role defined inside the organization, so Kababjees's "Manager" and OPTP's "Manager" are separate role rows with their own permission sets — merchants can customize.

### 6.6 RBAC model

Six shipped roles for the pilot, modelled on Toast's permission taxonomy. Each role is a bundle of permission strings; merchants can clone and customize inside their organization.

| Role | Scope | Core permissions |
|---|---|---|
| **Owner** | Organization | All: billing, bank accounts, legal, all reports, staff management, menu, tax/invoice settings |
| **Manager** | Branch | POS full, open/close drawer, issue refunds, unrestricted discounts, view branch reports, edit staff (not owner), edit menu |
| **Cashier** | Branch | POS sale mode, accept payments, restricted discounts, refunds under PKR limit, drawer access during sale only |
| **Waiter** | Branch | POS table-service, open/modify own checks, split checks, tip adjustment, no refunds, no drawer |
| **Kitchen** | Branch | KDS read, update ticket state, no POS sale mode, no cash, no reports |
| **Accountant** | Organization | Read-only: daily Z reports, sales by category, tax reports, export to accounting. No POS, no staff edits |

Permissions are namespaced strings like `pos.sale`, `pos.refund`, `cash.drawer.open`, `reports.view.sales`, `staff.create`, `menu.edit`, `billing.manage`. Keep the catalog flat and composable; avoid role inheritance in v1 (Toast does not use it either).

```mermaid
graph TD
    Org[Organization<br/>Kababjees Group]
    Org --> OwnerR[Owner<br/>org-scope]
    Org --> AccR[Accountant<br/>org-scope]
    Org --> B1[Branch: Clifton]
    Org --> B2[Branch: Tariq Road]
    Org --> B3[Branch: DHA]

    B1 --> M1[Manager]
    B1 --> C1[Cashier x4]
    B1 --> W1[Waiter x6]
    B1 --> K1[Kitchen x3]

    B2 --> M2[Manager]
    B2 --> C2[Cashier x3]

    style Org fill:#e8f1ff,stroke:#2563eb
    style OwnerR fill:#fef3c7,stroke:#d97706
    style AccR fill:#fef3c7,stroke:#d97706
```

### 6.7 JWT claim structure

**Merchant access token** (issued by Zitadel merchant instance, 15-min expiry):

```json
{
  "iss": "https://auth-merchant.keenu.pk",
  "sub": "zitadel_user_id_abc",
  "aud": "https://api.keenu.pk",
  "exp": 1750000000,
  "iat": 1749996400,
  "org_id": "org_01HXABC",
  "org_slug": "kababjees",
  "primary_branch_id": "br_01HCLIFTON",
  "authorized_branch_ids": ["br_01HCLIFTON", "br_01HTARIQ"],
  "active_branch_id": "br_01HCLIFTON",
  "role": "manager",
  "perm": ["pos.sale", "pos.refund", "cash.drawer.open", "reports.view.sales", "menu.edit"],
  "mfa": "totp",
  "scope": "openid profile email"
}
```

**Consumer access token** (issued by Zitadel consumer instance, 1-hour expiry):

```json
{
  "iss": "https://auth-consumer.keenu.pk",
  "sub": "zitadel_user_id_xyz",
  "email": "ali@example.pk",
  "email_verified": true,
  "providers": ["password", "google.com"],
  "exp": 1750003600
}
```

Consumer tokens stay minimal — no organization claim, because consumers are not scoped to an organization. Per-restaurant context is resolved server-side from the request path (`/api/restaurants/kababjees/orders`) and joined against `consumer_profile`.

Branch switching for merchant users (a manager who opens their terminal at a different branch) is a silent refresh that issues a new token with a different `active_branch_id` — not a new login.

### 6.8 Auth flows

**Merchant login:**

```mermaid
sequenceDiagram
    participant U as Employee
    participant App as POS / Admin Portal
    participant Z as Zitadel Merchant
    participant API as Keenu One API
    participant DB as Merchant DB

    U->>App: Open app
    App->>Z: Redirect to Zitadel Login
    U->>Z: email + password (or Google SSO)
    Z->>Z: Show organization picker
    U->>Z: Select "Kababjees"
    Z->>Z: Enforce MFA if configured
    Z->>App: JWT with org_id, branch_ids, role, perm[]
    App->>API: GET /orders (Bearer JWT)
    API->>API: Validate JWT signature + claims
    API->>DB: Query scoped by org_id + active_branch_id
    DB->>API: Rows (branch-filtered)
    API->>App: Response
```

**Consumer first-time registration and login at Restaurant A:**

```mermaid
sequenceDiagram
    participant C as Consumer
    participant SiteA as Kababjees Website
    participant Z as Zitadel Consumer
    participant API as Keenu One API
    participant DB as Consumer DB

    C->>SiteA: Browse menu, click Checkout
    SiteA->>C: Show Sign Up / Sign In
    C->>Z: Sign Up with email + password (or Google)
    Z->>Z: Create user, issue verification email
    Z->>SiteA: JWT (zitadel_user_id)
    SiteA->>API: POST /checkout (Bearer JWT)
    API->>DB: INSERT consumer + consumer_profile (Kababjees)
    API->>SiteA: Order created
```

**Cross-restaurant SSO — same consumer at Restaurant B:**

```mermaid
sequenceDiagram
    participant C as Consumer
    participant SiteB as OPTP Website
    participant Z as Zitadel Consumer
    participant API as Keenu One API
    participant DB as Consumer DB

    C->>SiteB: Browse OPTP, click Sign In
    SiteB->>Z: Sign in with email + password (or Google)
    Z->>SiteB: Same JWT, same zitadel_user_id
    SiteB->>API: GET /me (Bearer JWT)
    API->>DB: Look up consumer by zitadel_user_id
    DB->>API: Consumer found (cons_123)
    API->>DB: consumer_profile exists for OPTP?
    DB->>API: No — lazy-create
    API->>DB: INSERT consumer_profile (OPTP, cons_123)
    API->>SiteB: Profile with saved name, addresses (from CONSUMER) and empty OPTP loyalty
```

The critical point: the consumer Zitadel instance is one user pool. Every Keenu-One-powered restaurant's website uses the same consumer Zitadel configuration, so the user's `zitadel_user_id` is identical across all restaurants. The per-restaurant profile is a Keenu One concept layered on top.

### 6.9 CNIC handling — tokenized vault pattern

Adapted from UIDAI's Aadhaar Data Vault playbook:

```mermaid
graph LR
    App[Merchant Admin Portal]
    VaultAPI[CNIC Vault API<br/>write-only from app]
    KMS[AWS KMS + CloudHSM]
    VaultDB[(CNIC Vault DB<br/>VPC-isolated)]
    MerchantDB[(Merchant DB<br/>EMPLOYEE row)]
    AuditLog[Audit Log]

    App -->|POST cnic, employee_id| VaultAPI
    VaultAPI -->|envelope encrypt| KMS
    KMS -->|ciphertext| VaultAPI
    VaultAPI -->|store ciphertext + last_4| VaultDB
    VaultAPI -->|return cnic_token| App
    App -->|write cnic_token| MerchantDB
    VaultAPI -->|log every access| AuditLog

    style VaultAPI fill:#fee2e2,stroke:#dc2626
    style KMS fill:#fee2e2,stroke:#dc2626
    style VaultDB fill:#fee2e2,stroke:#dc2626
```

Five rules for the vault:
1. The merchant DB **never** stores a raw CNIC — only `cnic_token` (UUID) and `cnic_last_4` (display).
2. The vault API is write-mostly. Reads return `XXXXX-XXXXX34-X` by default; full CNIC is a separate endpoint requiring elevated scope and is always logged.
3. Envelope encryption: each CNIC encrypted with a data key, data key wrapped by a KMS master key in CloudHSM.
4. VPC isolation: the vault service lives in its own VPC, reachable only via an internal endpoint.
5. Every detokenize call is immutably audit-logged with caller identity, timestamp, and business justification field.

---

## 7. Cost Projections

### 7.1 Pilot (15 merchants • 500 staff • 50K consumer MAUs)

| Line item | Cost / month |
|---|---|
| Zitadel Cloud Pro — merchant instance | $100 |
| Zitadel Cloud Pro — consumer instance | $100 |
| AWS me-south-1 (Bahrain) — app + DB + vault | $1,500 |
| KMS + CloudHSM (CNIC vault) | $400 |
| Email transactional (SES) | $50 |
| **Phase 1 pilot total** | **~$2,150 / mo** |

### 7.2 Growth (500 merchants • 12K staff • 1M consumer MAUs)

| Line item | Cost / month |
|---|---|
| Zitadel Cloud Pro with DAU overages (merchant) | ~$1,500–3,000 |
| Zitadel Cloud Pro with DAU overages (consumer) | ~$3,000–6,000 (or Firebase at ~$3,000 if we switch) |
| AWS infra (scaled) | $4,000 |
| KMS + HSM | $400 |
| **Growth total (all Zitadel)** | **~$9,000–14,000 / mo** |

### 7.3 Scale (18,000 merchants • 200K staff • 5M consumer MAUs)

| Scenario | Cost / month |
|---|---|
| **Path A — Self-hosted Zitadel for both:** Infra + 2 FTEs | ~$5,000 infra + ~$25K team = **~$30,000** |
| **Path B — Self-hosted Zitadel (merchant) + Firebase (consumer):** Infra + 2 FTEs + Firebase | ~$3K infra + $25K team + $16K Firebase = **~$44,000** |
| *(Alternative for comparison: Auth0 Enterprise + Firebase at scale)* | $40K–100K |

**Path A is cheapest and most data-sovereign.** Path B is a safety valve if consumer MAU explodes beyond comfortable self-host scale. We commit to Path A unless consumer MAU projections at month 12 indicate hyperscale.

---

## 8. Implementation Roadmap

### 8.1 Migration waves for the existing 18,000 Keenu POS merchants

We do not batch-migrate 18,000 merchants. Each is onboarded to Keenu One identity during their individual POS upgrade, in three waves.

| Wave | Timeline | Cohort | Approach |
|---|---|---|---|
| **1 — Pilot** | Months 0–3 | 15 merchants | White-glove manual onboarding via wizard. Owner CNIC via NADRA Verisys. Iterate on RBAC model. Zitadel Cloud. |
| **2 — Ramp** | Months 3–12 | ~500 merchants | Self-serve wizard + CSV bulk import for chains. Still on Zitadel Cloud. |
| **3 — Self-host migration** | Months 12–24 | All merchants | Stand up self-hosted Zitadel in Bahrain. Dual-write during cutover. Migrate users in org-sized batches. Same codebase = lightweight migration. |
| **4 — Scale** | Months 24+ | Remaining ~17,500 | Onboard to self-hosted Zitadel directly. No Cloud dependency. |

Consumers are never migrated en masse — they self-register on first interaction with a Keenu-One-powered restaurant.

### 8.2 Phase 1 build plan (first 12 weeks)

| Weeks | Milestone |
|---|---|
| 1–2 | Zitadel Cloud provisioning (two instances: merchant, consumer). AWS me-south-1 VPC baseline. |
| 3–4 | Merchant domain schema, CNIC vault MVP, Zitadel Organization/Project hierarchy wired up. |
| 5–6 | Consumer schema, Zitadel consumer instance configured, cross-restaurant profile logic. |
| 7–8 | RBAC middleware, JWT validation, permission enforcement library. |
| 9–10 | Merchant Admin Portal: invite staff, assign roles, manage branches. |
| 11–12 | End-to-end pilot: Restaurant A (staff login + POS) + Restaurant A (consumer signup + order). |

### 8.3 Cloud-to-self-host migration plan (Phase 2)

The migration is fundamentally different from a vendor migration because both sides run the same codebase. The high-level plan:

1. **Stand up self-hosted Zitadel** in AWS me-south-1 (Bahrain), matching the Cloud version exactly.
2. **Replicate the database** — Zitadel is event-sourced on Postgres; we can export and replay the event log into the new instance.
3. **Configure DNS cutover** — `auth-merchant.keenu.pk` and `auth-consumer.keenu.pk` flip from Cloud to self-hosted.
4. **Dual-write for 30 days** — both Cloud and self-host receive writes during a verification window.
5. **Cutover fully**, decommission Cloud.

Estimated engineering effort: **2–4 weeks** (versus 4–8 weeks for an Auth0 → Zitadel migration or similar cross-vendor move).

---

## 9. What Changed Since v1.0 (Decision History)

Version 1.0 of this document recommended Auth0 B2B for merchants + Firebase for consumers. Version 2.0 recommends Zitadel for both (two instances), starting on Cloud and migrating to self-host.

### 9.1 What we got right in v1.0

- Two separated identity directories (merchants vs consumers) — this remains correct.
- Phase 1 on managed SaaS, not self-host — this remains correct.
- Data residency target of AWS Bahrain for Phase 2 — this remains correct.

### 9.2 What we reconsidered

**Two vendors vs one vendor.** v1.0 picked Auth0 + Firebase because each vendor is best-in-class for its side. v2.0 recognizes that "best-in-class per side" undervalues the ongoing operational benefit of one SDK, one IAM model, one upgrade cycle, one contract. Zitadel is not the absolute best on either side individually, but it's strong on both and unified.

**The migration tax.** v1.0 treated Auth0-to-Zitadel as an accepted future cost (a 4–8 week vendor migration with password hash export via support ticket). v2.0 recognizes that starting on Zitadel Cloud removes this migration entirely, because Zitadel Cloud and self-hosted are the same codebase. The long-term cost saving of not doing a vendor migration is larger than the short-term DX gain from Auth0's polish.

**Pricing cliffs.** v1.0 underweighted Auth0's "growth penalty" — the $150 → $800 base-price jump at restaurant #11 when the Essentials 10-org cap is exceeded. Zitadel has no equivalent cliff.

**Data sovereignty.** v1.0 accepted Firebase's multi-region data residency as "good enough for Phase 1." v2.0 recognizes that Firebase structurally cannot deliver Bahrain-region data residency, which becomes a Phase 2 liability if Pakistan's PDPA passes with localization requirements for critical personal data.

### 9.3 What remains uncertain

**Consumer-side scale.** If Keenu One hits 5M+ consumer MAU, Firebase remains ~5x cheaper than self-hosted Zitadel at that scale (even factoring the FTE cost). We've kept this as a deferred Phase 2 decision: revisit at month 12 based on actual MAU trajectory. The consumer integration is built behind a `ConsumerIdentityProvider` abstraction so switching to Firebase later is a code change, not an architectural one.

**Zitadel adoption in Pakistani fintech.** Auth0 has more institutional familiarity in Pakistan's regulated fintech community. We're accepting moderate early-adopter risk here, mitigated by Zitadel's open-source nature (AGPL 3.0) — if Zitadel Cloud fails as a company, the software keeps running and we self-host it.

---

## 9.4 Strategy pivot: Full Zitadel for both authentication and authorization (v2.1)

During implementation, we re-evaluated the token and authorization strategy. v2.0 planned to use Zitadel's Session API for embedded login and issue our own RS256 JWTs with custom claims. v2.1 pivots to letting Zitadel handle both authentication and authorization.

**What changed:**

1. **Zitadel issues all tokens.** We no longer sign our own JWTs. The backend validates Zitadel-issued JWTs via JWKS endpoint. This removes custom JWT signing code, key management, and refresh token storage from our codebase.

2. **OIDC Authorization Code + PKCE instead of Session API.** The frontend uses `react-oidc-context` / `oidc-client-ts` to perform standard OIDC redirect flow. Zitadel's login page is branded per organization. Google SSO works out of the box with zero custom code.

3. **Zitadel project roles for RBAC.** The six merchant roles (owner, manager, cashier, waiter, kitchen, accountant) are defined as Zitadel project roles. Users receive role grants scoped to their organization. Roles appear in the JWT via the `urn:zitadel:iam:org:project:{projectId}:roles` claim.

4. **Per-org permission mapping via Zitadel org metadata + Actions.** Each organization stores its role-to-permission mapping as org metadata (e.g. `role_perms_manager → ["pos.sale","pos.refund"]`). A Zitadel Action (pre-access-token) reads the metadata and injects a `permissions` claim into the JWT. Different restaurants can customize what each role means. Managed via `PUT /api/merchant/roles/:role`.

5. **Minimal application database — 4 tables.** Our Postgres only stores what Zitadel structurally cannot model: organization business fields (slug, NTN), branches (no Zitadel location concept), employee-to-branch mapping, and per-restaurant consumer profiles. No `employees`, `consumers`, or `roles` tables.

6. **`ConsumerIdentityProvider` abstraction removed.** Committed to Zitadel for both populations. Consumer-side scale reassessment at month 12 operates at the instance level, not a code abstraction.

7. **No login/register/refresh API endpoints.** Frontend handles OIDC directly with Zitadel. Backend only validates Bearer tokens and provisions users on first authenticated API call (lazy creation).

8. **zitadel-go v3 SDK.** Official Go SDK provides token introspection, HTTP middleware, Management API (gRPC), and role checking. Total identity layer: 2 files (~90 lines).

**Why this is better:**

- **~60% less custom code** vs the original Session API + own JWT approach. No JWT signing, no refresh token DB, no roles table, no Session API wrappers, no custom HTTP clients.
- **Zero auth tables in our DB.** Permissions baked into JWT at token time = zero DB lookup per API request for authorization.
- **Battle-tested token infrastructure.** Zitadel handles issuance, refresh, revocation, key rotation, and introspection.
- **Standard OIDC.** Any OIDC-compliant library works. No proprietary lock-in.
- **Google SSO with zero code.** Configured in Zitadel console, works immediately.
- **Branded login per org.** Zitadel supports per-organization theming (logo, colors, text).
- **Per-org permission customization without code changes.** Restaurant owners update their role permissions via our API, which writes to Zitadel org metadata.

**What this costs:**

- Login is redirect-based, not fully embedded. Users briefly see a Zitadel-hosted page (branded). For POS terminals, this is a one-time experience per session.
- Permission changes require token refresh (~15 min for merchants) to take effect.
- Zitadel Action script is another piece to maintain and monitor.

---

## 10. Open Questions & Risks

| Area | Question / Risk | Recommended action |
|---|---|---|
| PDPA | Pakistan PDPA is in draft. If enacted with localization for "critical personal data," SaaS IdPs become non-compliant. | Monitor MoITT quarterly. Zitadel self-host migration de-risks this. |
| SBP designation | If Keenu One is later designated a PSO/PSP, offshore material workloads need SBP approval. | Engage SBP early during pilot; document right-to-audit clauses with Zitadel. |
| Zitadel upgrade discipline | Recent major versions (2025.4, 2025.12, 2026.2) had breaking changes. | Lock version alignment between Cloud and self-host. Database backup before every upgrade. Staged rollout on merchant instance (conservative) and consumer instance (faster). |
| Zitadel Cloud regions | Zitadel Cloud has no Bahrain or Mumbai region today. Closest is EU/CH. | Accept ~150ms latency during Phase 1. Self-host in Bahrain removes this in Phase 2. |
| AGPL 3.0 license | AGPL requires disclosure only if we modify and offer as a service. Our internal use is not "offering as a service." | Confirm with legal. Avoid forking Zitadel; use extension/plugin mechanisms. |
| Consumer-side scale | If MAU explodes past 5M, self-hosted Zitadel becomes operationally heavier than Firebase. | Revisit at month 12. Swap point is at the Zitadel instance level, not a code abstraction. |
| Phone-OTP re-add | Once we re-enable phone login in Phase 2+, BYO SMS via PTA-registered local mask (Veevotech, eocean) is required for economics and compliance. | Start PTA mask registration (4–6 weeks) in parallel with Phase 1. |
| CNIC vault review | NADRA Verisys integration requires regulated-entity status. | Confirm Keenu's existing regulated status; if none, use e-Sahulat limited Verisys for pilot. |
| Role-model evolution | Six shipped roles may not cover edge cases (host, sommelier, delivery driver). | Ship clone-and-customize from day one. Do not lock the role catalog. |

---

## 11. Summary of Decisions

1. **Two identity directories**, not one. Separate merchant and consumer user pools, interoperable via normalized email.
2. **One vendor — Zitadel — operating two isolated instances.** Captures the blast-radius isolation benefit of separation while keeping the operational surface unified.
3. **Zitadel Cloud Pro in Phase 1**, ~$200/month total for both instances.
4. **Migrate to self-hosted Zitadel in AWS me-south-1 (Bahrain) in Phase 2** — triggered by either ~500 restaurants, ~1M consumer MAU, or explicit data-residency requirement. Migration is lightweight because Cloud and self-host run the same codebase.
5. **Authentication methods in Phase 1:** email + password and Google SSO for both populations. **Phone-OTP login is out of scope for v1**; phone number is stored as a contact attribute only.
6. **Full Zitadel for auth and authz.** Zitadel issues all tokens (OIDC + PKCE). Project roles drive RBAC. No custom JWT signing. No `ConsumerIdentityProvider` abstraction — committed to Zitadel for both populations. Consumer-side scale revisited at month 12 at the instance level.
7. **Domain model:** Organization → Branch → Employee → Role (merchant side); Consumer → ConsumerProfile (per-restaurant, lazy-created) on the consumer side.
8. **Six shipped roles** (Owner, Manager, Cashier, Waiter, Kitchen, Accountant) with ~40 permission strings, clonable and customizable per merchant.
9. **CNIC handling:** tokenized, KMS-encrypted vault. Raw CNIC never touches the merchant DB.
10. **Hosting:** AWS me-south-1 (Bahrain) for application services from day one; identity follows in Phase 2.
11. **Migration of existing 18,000 Keenu POS merchants:** three waves over 24 months, tied to individual merchant POS upgrades, never a flag-day.

The single most important decision to lock in early is the **two-directory split**. Everything else — vendor choice, role catalog, migration waves — can iterate. Starting with one unified directory and splitting later is a multi-quarter rewrite; starting split and merging later is never needed.

The second most important decision is **starting on Zitadel Cloud rather than Auth0**. This removes a future 4–8 week vendor migration at the cost of accepting moderate early-adopter risk in the Pakistani market — a tradeoff we think is clearly correct given Zitadel's open-source license as a fallback.
