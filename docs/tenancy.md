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

The traffic recorder now persists `tenant_id` on exchanges, stream messages, raw TCP
streams, and raw UDP datagrams, and scopes reads to the configured tenant. This is a
deployment-scoped boundary: one process currently serves one `ARTEX_TENANT_ID`. A
future multi-tenant process must move tenant context from process configuration to the
authenticated request and pass it explicitly to every traffic query; a mutable
per-request recorder tenant would be unsafe.
