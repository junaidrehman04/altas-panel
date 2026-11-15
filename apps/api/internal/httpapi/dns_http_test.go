package httpapi_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDNSMutationsRequireAdmin(t *testing.T) {
	handler, _ := newTestApp(t, "development")
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	admin := signedInClient(t, srv.URL)

	req, err := http.NewRequest(http.MethodPut, srv.URL+"/api/dns/nameservers", strings.NewReader(`{
		"name":"Default","primary_ns":"ns1.example.com","secondary_ns":"ns2.example.com",
		"primary_ipv4":"203.0.113.10","secondary_ipv4":"203.0.113.11","default_ttl":300,"enabled":true
	}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("anon put status %d", res.StatusCode)
	}

	req, err = http.NewRequest(http.MethodPut, srv.URL+"/api/dns/nameservers", strings.NewReader(`{
		"name":"Default","primary_ns":"ns1.example.com","secondary_ns":"ns2.example.com",
		"primary_ipv4":"203.0.113.10","secondary_ipv4":"203.0.113.11","default_ttl":300,"enabled":true
	}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	res, err = admin.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("admin nameserver put %d", res.StatusCode)
	}

	res, data := postJSON(t, admin, srv.URL+"/api/domains", map[string]any{
		"name": "example.com", "seed_apex_ipv4": "203.0.113.10",
	})
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("create domain %d %s", res.StatusCode, data)
	}
	var domain map[string]any
	if err := json.Unmarshal(data, &domain); err != nil {
		t.Fatal(err)
	}
	id, _ := domain["id"].(string)
	if id == "" {
		t.Fatal("missing domain id")
	}

	res, data = getJSON(t, admin, srv.URL+"/api/domains/"+id+"/records")
	if res.StatusCode != http.StatusOK {
		t.Fatalf("list records %d %s", res.StatusCode, data)
	}
	var payload struct {
		Records []map[string]any `json:"records"`
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		t.Fatal(err)
	}
	if len(payload.Records) < 2 {
		t.Fatalf("expected seeded records, got %d", len(payload.Records))
	}

	res, data = getJSON(t, admin, srv.URL+"/api/dns/status")
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status %d %s", res.StatusCode, data)
	}
}
