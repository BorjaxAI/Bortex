package server

import "testing"

func TestTenantClaimIsExplicitAndRoundTrips(t *testing.T) {
	key := []byte("0123456789abcdef0123456789abcdef")
	tok, err := signJWTVersionForTenant(key, 7, "tenant-acme")
	if err != nil {
		t.Fatal(err)
	}
	claims, ok := parseSessionJWT(tok, key)
	if !ok {
		t.Fatal("tenant token was not accepted")
	}
	if claims.TenantID != "tenant-acme" {
		t.Fatalf("tenant_id = %q, want tenant-acme", claims.TenantID)
	}
}

func TestLegacyTokenHasNoImplicitTenantClaim(t *testing.T) {
	key := []byte("0123456789abcdef0123456789abcdef")
	tok, err := signJWTVersion(key, 7)
	if err != nil {
		t.Fatal(err)
	}
	claims, ok := parseSessionJWT(tok, key)
	if !ok {
		t.Fatal("legacy token was not accepted")
	}
	if claims.TenantID != "" {
		t.Fatalf("legacy tenant_id = %q, want empty", claims.TenantID)
	}
}
