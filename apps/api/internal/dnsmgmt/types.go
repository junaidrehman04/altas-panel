package dnsmgmt

import "time"

// NameserverSet is a custom NS1/NS2 profile with glue addresses.
type NameserverSet struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	PrimaryNS     string    `json:"primary_ns"`
	SecondaryNS   string    `json:"secondary_ns"`
	PrimaryIPv4   string    `json:"primary_ipv4"`
	PrimaryIPv6   string    `json:"primary_ipv6"`
	SecondaryIPv4 string    `json:"secondary_ipv4"`
	SecondaryIPv6 string    `json:"secondary_ipv6"`
	SOAMbox       string    `json:"soa_mbox"`
	DefaultTTL    int       `json:"default_ttl"`
	Enabled       bool      `json:"enabled"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// Domain is a managed zone apex.
type Domain struct {
	ID              string    `json:"id"`
	Name            string    `json:"name"`
	NameserverSetID string    `json:"nameserver_set_id"`
	Status          string    `json:"status"`
	Notes           string    `json:"notes"`
	RecordCount     int       `json:"record_count,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// Record is one DNS resource record inside a domain zone.
type Record struct {
	ID        string    `json:"id"`
	DomainID  string    `json:"domain_id"`
	Name      string    `json:"name"`
	Type      string    `json:"type"`
	Content   string    `json:"content"`
	TTL       int       `json:"ttl"`
	Priority  int       `json:"priority"`
	Enabled   bool      `json:"enabled"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ServiceStatus describes the live CoreDNS unit and last apply result.
type ServiceStatus struct {
	Enabled       bool   `json:"enabled"`
	UnitActive    bool   `json:"unit_active"`
	Unit          string `json:"unit"`
	Root          string `json:"root"`
	Binary        string `json:"binary"`
	BinaryFound   bool   `json:"binary_found"`
	ListeningHint string `json:"listening_hint"`
	ApplyError    string `json:"apply_error,omitempty"`
	DomainCount   int    `json:"domain_count"`
	RecordCount   int    `json:"record_count"`
	Note          string `json:"note,omitempty"`
}
