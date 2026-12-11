package traffic

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"testing"

	mproxy "github.com/lqqyt2423/go-mitmproxy/proxy"
)

func TestTenantScopesTrafficLookups(t *testing.T) {
	dir := t.TempDir()
	a, err := OpenForTenant(dir, "127.0.0.1:0", "tenant-a")
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	a.record(newFlow("shared.example", "GET", "/probe", nil, []byte("tenant-a response")))

	var gz bytes.Buffer
	zw := gzip.NewWriter(&gz)
	_, _ = zw.Write([]byte("tenant-b decoded response"))
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	a.SetTenantID("tenant-b")
	a.record(newFlow("shared.example", "GET", "/probe", nil, gz.Bytes(), func(f *mproxy.Flow) {
		f.Response.Header.Set("Content-Encoding", "gzip")
	}))
	var idB string
	if err := a.DB().QueryRow(`SELECT id FROM exchanges WHERE tenant_id=?`, a.TenantID()).Scan(&idB); err != nil {
		t.Fatal(err)
	}
	a.SetTenantID("tenant-a")

	var idA string
	if err := a.DB().QueryRow(`SELECT id FROM exchanges WHERE tenant_id=?`, a.TenantID()).Scan(&idA); err != nil {
		t.Fatal(err)
	}

	rows, err := a.query("shared.example", "", "", 0, 10)
	if err != nil || len(rows) != 1 || rows[0].ID != idA {
		t.Fatalf("tenant query = %#v, %v; want only %q", rows, err, idA)
	}
	if ok, err := a.ExchangeExists(context.Background(), idB); err != nil || ok {
		t.Fatalf("ExchangeExists(cross-tenant) = %v, %v; want false, nil", ok, err)
	}
	if err := a.ReadEvidence(context.Background(), []string{idB}, func(EvidenceExchange) error { return nil }); err == nil {
		t.Fatal("ReadEvidence unexpectedly returned another tenant's exchange")
	}

	wantHash := sha256.Sum256([]byte("tenant-a response"))
	_, _, gotHash, ok, err := a.LatestProbeResponse("shared.example", "/probe", 0)
	if err != nil || !ok || gotHash != hex.EncodeToString(wantHash[:]) {
		t.Fatalf("LatestProbeResponse = hash %q, ok %v, err %v; want tenant-a body", gotHash, ok, err)
	}
	if _, _, decodedOK := a.decodedResponse(idB); decodedOK {
		t.Fatal("decodedResponse unexpectedly read another tenant's body")
	}
	a.SetTenantID("tenant-b")
	if _, decoded, decodedOK := a.decodedResponse(idB); !decodedOK || string(decoded) != "tenant-b decoded response" {
		t.Fatalf("tenant-b decodedResponse = %q, ok %v", decoded, decodedOK)
	}

	if _, err := a.DB().Exec(`INSERT INTO exchange_rewrites(exchange_id,seq,phase,outcome) VALUES(?,?,?,?)`, idB, 0, "request", "applied"); err != nil {
		t.Fatal(err)
	}
	a.SetTenantID("tenant-a")
	if rewritten, _, err := a.RewriteInfo(idB); err != nil || rewritten {
		t.Fatalf("cross-tenant RewriteInfo = %v, %v; want false, nil", rewritten, err)
	}
	a.SetTenantID("tenant-b")
	if rewritten, _, err := a.RewriteInfo(idB); err != nil || !rewritten {
		t.Fatalf("owner RewriteInfo = %v, %v; want true, nil", rewritten, err)
	}
}
