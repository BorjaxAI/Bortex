# Tenant identity (first slice)

Migration `0030_tenants.sql` adds an independent tenant registry and seeds the
`default` tenant. The registry is storage only: the current login remains the
single break-glass `ARTEX` account, and users are not assigned to tenants yet.

Deployments may set `ARTEX_TENANT_ID` to an explicit tenant key (for example,
`default`). New login JWTs then carry that value as the `tenant_id` claim.
When it is unset, tokens deliberately carry no tenant claim for backwards
compatibility. The server does not derive a tenant from a username, email, or
external identity-provider subject. User-to-tenant provisioning and IdP claim
validation must be implemented before tenant isolation is enabled.
