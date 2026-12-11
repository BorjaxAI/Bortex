package db

import "testing"

func TestTenantMembershipAuthorizationIsExplicitAndPure(t *testing.T) {
	ms := []TenantMembership{{UserID: 7, TenantID: 11, Role: TenantRoleAdmin, Active: true}}
	if !AuthorizeTenant(ms, 11, TenantRoleViewer) || !AuthorizeTenant(ms, 11, TenantRoleAdmin) {
		t.Fatal("active membership should authorize lower and equal roles")
	}
	if AuthorizeTenant(ms, 12, TenantRoleViewer) || AuthorizeTenant(ms, 11, TenantRoleOwner) {
		t.Fatal("membership must not authorize another tenant or a higher role")
	}
	ms[0].Active = false
	if AuthorizeTenant(ms, 11, TenantRoleViewer) {
		t.Fatal("inactive membership authorized a tenant")
	}
}

func TestTenantMembershipRequiresExplicitProvisioning(t *testing.T) {
	_, d := openScratch(t, "tenant_memberships")
	u, err := d.CreateUser(NewUser{Username: "member"})
	if err != nil {
		t.Fatal(err)
	}
	tenant, err := d.CreateTenant("acme-membership", "Acme")
	if err != nil {
		t.Fatal(err)
	}
	// The legacy ARTEX account and a newly-created user have no tenant access
	// until this explicit provisioning call is made.
	legacy, err := d.GetUserByUsername("ARTEX")
	if err != nil || legacy == nil {
		t.Fatalf("legacy user: %v", err)
	}
	for _, uid := range []int64{legacy.ID, u.ID} {
		m, e := d.GetTenantMembership(uid, tenant.ID)
		if e != nil {
			t.Fatal(e)
		}
		if m != nil {
			t.Fatalf("user %d unexpectedly received membership %+v", uid, m)
		}
	}
	m, err := d.UpsertTenantMembership(u.ID, tenant.ID, TenantRoleMember)
	if err != nil || m == nil {
		t.Fatalf("provision membership: %+v, %v", m, err)
	}
	if !AuthorizeTenant([]TenantMembership{*m}, tenant.ID, TenantRoleViewer) {
		t.Fatal("provisioned member cannot view tenant")
	}
	if ok, err := d.SetTenantMembershipActive(u.ID, tenant.ID, false); err != nil || !ok {
		t.Fatalf("deactivate: %v, %v", ok, err)
	}
	m, err = d.GetTenantMembership(u.ID, tenant.ID)
	if err != nil || m == nil || m.Active {
		t.Fatalf("membership after deactivate: %+v, %v", m, err)
	}
}
