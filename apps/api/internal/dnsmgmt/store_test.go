package dnsmgmt

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/junaidrehman04/altas/apps/api/internal/db"
)

func TestStoreDomainAndRecords(t *testing.T) {
	sqlDB, err := db.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	store := NewStore(sqlDB)
	ctx := context.Background()

	ns, err := store.UpsertNameserverSet(ctx, "", NameserverInput{
		Name: "Default", PrimaryNS: "ns1.example.com", SecondaryNS: "ns2.example.com",
		PrimaryIPv4: "203.0.113.10", SecondaryIPv4: "203.0.113.11", DefaultTTL: 300, Enabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	domain, err := store.CreateDomain(ctx, DomainInput{
		Name: "example.com", NameserverSetID: ns.ID, Status: "active", SeedApexIPv4: "203.0.113.10",
	})
	if err != nil {
		t.Fatal(err)
	}
	if domain.RecordCount < 2 {
		t.Fatalf("expected seeded records, got %d", domain.RecordCount)
	}

	rec, err := store.CreateRecord(ctx, domain.ID, RecordInput{
		Name: "www", Type: "A", Content: "203.0.113.20", TTL: 120,
	})
	if err != nil {
		t.Fatal(err)
	}
	if rec.Type != "A" || rec.Content != "203.0.113.20" {
		t.Fatalf("unexpected record: %+v", rec)
	}

	list, err := store.ListRecords(ctx, domain.ID)
	if err != nil || len(list) < 3 {
		t.Fatalf("list records: %v len=%d", err, len(list))
	}

	root := filepath.Join(t.TempDir(), "dns")
	engine, err := NewEngine(root, "altas-dns", filepath.Join(root, "missing-coredns"))
	if err != nil {
		t.Fatal(err)
	}
	svc := NewService(sqlDB, engine)
	if err := svc.Apply(ctx); err != nil {
		t.Fatal(err)
	}
	zonePath := filepath.Join(root, "zones", "example.com.zone")
	if _, err := os.Stat(zonePath); err != nil {
		t.Fatalf("zone file missing: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "Corefile")); err != nil {
		t.Fatalf("Corefile missing: %v", err)
	}
}
