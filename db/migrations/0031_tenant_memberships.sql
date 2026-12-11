-- Explicit user-to-tenant authorization.  Authentication identifies a user;
-- provisioning (or an operator) must separately grant that user a tenant.
-- In particular, this table is not populated from an IdP email or username.
CREATE TABLE IF NOT EXISTS tenant_memberships (
    user_id    BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    tenant_id  BIGINT NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    role       TEXT NOT NULL DEFAULT 'member'
               CONSTRAINT tenant_memberships_role_valid
               CHECK (role IN ('owner', 'admin', 'member', 'viewer')),
    active     BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT tenant_memberships_pk PRIMARY KEY (user_id, tenant_id)
);

CREATE INDEX IF NOT EXISTS idx_tenant_memberships_tenant
    ON tenant_memberships (tenant_id) WHERE active;
CREATE INDEX IF NOT EXISTS idx_tenant_memberships_user
    ON tenant_memberships (user_id) WHERE active;
DROP TRIGGER IF EXISTS trg_tenant_memberships_upd ON tenant_memberships;
CREATE TRIGGER trg_tenant_memberships_upd BEFORE UPDATE ON tenant_memberships
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
