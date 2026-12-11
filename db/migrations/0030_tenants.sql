-- Tenant registry (first tenancy slice).
--
-- This is intentionally independent of users and authentication. Migration
-- 0029 stores users and provider identities, but login still uses the legacy
-- single ARTEX account; there is not yet enough information to infer a user's
-- tenant from an external identity provider. A later migration can add the
-- user-to-tenant relationship once provisioning owns that decision.
CREATE TABLE IF NOT EXISTS tenants (
    id         BIGSERIAL PRIMARY KEY,
    tenant_key TEXT NOT NULL
               CONSTRAINT tenants_key_nonblank CHECK (btrim(tenant_key) <> '')
               CONSTRAINT tenants_key_limits CHECK (length(tenant_key) <= 128 AND tenant_key !~ '[[:cntrl:]]'),
    name       TEXT NOT NULL DEFAULT '',
    active     BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT tenants_key_unique UNIQUE (tenant_key)
);

CREATE INDEX IF NOT EXISTS idx_tenants_active ON tenants (active) WHERE active;
DROP TRIGGER IF EXISTS trg_tenants_upd ON tenants;
CREATE TRIGGER trg_tenants_upd BEFORE UPDATE ON tenants
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- The built-in operator has a stable registry entry for deployments that want
-- to configure ARTEX_TENANT_ID=default. It does not assign users to tenants.
INSERT INTO tenants (tenant_key, name)
VALUES ('default', 'Default tenant')
ON CONFLICT (tenant_key) DO NOTHING;
