package traffic

import "testing"

func TestTenantOwnershipScopesExchangeAndStreamReads(t *testing.T) {
	tr, _ := openTraffic(t)
	tr.SetTenantID("alpha")
	tr.record(newFlow("alpha.example", "GET", "/", nil, []byte("alpha")))
	alphaID := onlyExchangeID(t, tr)
	tr.SetTenantID("beta")
	tr.record(newFlow("beta.example", "GET", "/", nil, []byte("beta")))
	if n, err := tr.Count(); err != nil || n != 1 {
		t.Fatalf("beta count = %d, %v; want one isolated row", n, err)
	}
	if _, err := tr.Meta(alphaID); err == nil {
		t.Fatal("beta read returned alpha exchange")
	}
	tr.SetTenantID("alpha")
	if n, err := tr.Count(); err != nil || n != 1 {
		t.Fatalf("alpha count = %d, %v; want one isolated row", n, err)
	}
	if _, _, err := tr.Get(alphaID); err != nil {
		t.Fatalf("alpha could not read its exchange: %v", err)
	}
}

func TestTenantColumnsBackfillLegacySchema(t *testing.T) {
	tr, _ := openTraffic(t)
	for _, table := range []string{"exchanges", "stream_messages", "raw_tcp_streams", "raw_udp_datagrams"} {
		var n int
		if err := tr.DB().QueryRow(`SELECT COUNT(*) FROM pragma_table_info(?) WHERE name='tenant_id'`, table).Scan(&n); err != nil {
			t.Fatalf("%s tenant column: %v", table, err)
		}
		if n != 1 {
			t.Fatalf("%s missing tenant_id", table)
		}
	}
}
