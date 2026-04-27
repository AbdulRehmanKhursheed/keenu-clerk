CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Organizations (restaurants/chains) — business fields Zitadel doesn't store
CREATE TABLE organizations (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    zitadel_org_id  TEXT NOT NULL UNIQUE,
    slug            TEXT NOT NULL UNIQUE,
    legal_name      TEXT NOT NULL,
    ntn             TEXT,
    contact_phone   TEXT,
    contact_email   TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Branches within an organization — Zitadel has no location concept
CREATE TABLE branches (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    name            TEXT NOT NULL,
    address         TEXT,
    contact_phone   TEXT,
    timezone        TEXT NOT NULL DEFAULT 'Asia/Karachi',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_branches_org ON branches(organization_id);

-- Employee branch assignments — only stores what Zitadel can't: branch mapping
-- User data (email, name, role, active) comes from Zitadel JWT/API
CREATE TABLE employee_branches (
    zitadel_user_id   TEXT PRIMARY KEY,
    organization_id   UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    primary_branch_id UUID NOT NULL REFERENCES branches(id),
    authorized_branch_ids UUID[] NOT NULL DEFAULT '{}',
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_employee_branches_org ON employee_branches(organization_id);
CREATE INDEX idx_employee_branches_branch ON employee_branches(primary_branch_id);

-- Per-restaurant consumer profiles (lazy-created on first visit)
-- Consumer identity (email, name, phone) comes from Zitadel JWT/API
CREATE TABLE consumer_profiles (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    zitadel_user_id TEXT NOT NULL,
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    loyalty_tier    TEXT NOT NULL DEFAULT 'none',
    saved_addresses JSONB NOT NULL DEFAULT '[]',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(zitadel_user_id, organization_id)
);

CREATE INDEX idx_consumer_profiles_user ON consumer_profiles(zitadel_user_id);
CREATE INDEX idx_consumer_profiles_org ON consumer_profiles(organization_id);
