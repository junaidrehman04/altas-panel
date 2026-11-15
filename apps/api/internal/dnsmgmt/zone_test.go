package dnsmgmt

import (
	"strings"
	"testing"
)

func TestRenderZoneIncludesSOAAndRecords(t *testing.T) {
	domain := Domain{Name: "example.com", Status: "active"}
	ns := NameserverSet{
		PrimaryNS:   "ns1.example.com",
		SecondaryNS: "ns2.example.com",
		SOAMbox:     "hostmaster.example.com",
		DefaultTTL:  300,
	}
	records := []Record{
		{Name: "@", Type: "NS", Content: "ns1.example.com.", TTL: 300, Enabled: true},
		{Name: "@", Type: "A", Content: "203.0.113.10", TTL: 300, Enabled: true},
		{Name: "www", Type: "CNAME", Content: "example.com.", TTL: 300, Enabled: true},
		{Name: "@", Type: "MX", Content: "mail.example.com.", TTL: 300, Priority: 10, Enabled: true},
		{Name: "@", Type: "TXT", Content: `v=spf1 -all`, TTL: 300, Enabled: true},
	}
	out := RenderZone(domain, records, ns, 1700000000)
	for _, want := range []string{
		"$ORIGIN example.com.",
		"IN SOA ns1.example.com. hostmaster.example.com. 1700000000",
		"@ 300 IN A 203.0.113.10",
		"www 300 IN CNAME example.com.",
		"@ 300 IN MX 10 mail.example.com.",
		`@ 300 IN TXT "v=spf1 -all"`,
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("zone missing %q\n%s", want, out)
		}
	}
}

func TestRenderZoneSkipsDisabledDomain(t *testing.T) {
	domain := Domain{Name: "example.com", Status: "disabled"}
	ns := NameserverSet{PrimaryNS: "ns1.example.com", SOAMbox: "hostmaster.example.com", DefaultTTL: 300}
	records := []Record{{Name: "@", Type: "A", Content: "203.0.113.10", TTL: 300, Enabled: true}}
	out := RenderZone(domain, records, ns, 1)
	if strings.Contains(out, "IN A") {
		t.Fatalf("disabled domain should not emit A records:\n%s", out)
	}
}

func TestRenderCorefilePerZone(t *testing.T) {
	domains := []Domain{
		{Name: "a.example", Status: "active"},
		{Name: "b.example", Status: "disabled"},
	}
	out := RenderCorefile(domains, "/var/lib/altas/dns")
	if !strings.Contains(out, "a.example:53") {
		t.Fatalf("missing active zone block:\n%s", out)
	}
	if strings.Contains(out, "b.example:53") {
		t.Fatalf("disabled zone should be omitted:\n%s", out)
	}
	if !strings.Contains(out, "file /var/lib/altas/dns/zones/a.example.zone") {
		t.Fatalf("missing zone file path:\n%s", out)
	}
}

func TestValidateRecordTypes(t *testing.T) {
	if _, err := validateFQDN("example.com", true); err != nil {
		t.Fatal(err)
	}
	if _, err := validateFQDN("bad..name", true); err == nil {
		t.Fatal("expected bad name error")
	}
	content, prio, err := validateContent("MX", "mail.example.com", 10)
	if err != nil || content != "mail.example.com." || prio != 10 {
		t.Fatalf("mx: %v %q %d", err, content, prio)
	}
	if _, _, err := validateContent("A", "not-an-ip", 0); err == nil {
		t.Fatal("expected A validation error")
	}
}
