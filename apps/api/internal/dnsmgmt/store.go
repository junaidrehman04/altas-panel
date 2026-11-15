package dnsmgmt

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
)

func newID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b[:])
}

// Store persists domains, records, and nameserver sets in SQLite.
type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) ListNameserverSets(ctx context.Context) ([]NameserverSet, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, name, primary_ns, secondary_ns, primary_ipv4, primary_ipv6,
		       secondary_ipv4, secondary_ipv6, soa_mbox, default_ttl, enabled, created_at, updated_at
		FROM dns_nameserver_sets
		ORDER BY created_at ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []NameserverSet
	for rows.Next() {
		ns, err := scanNS(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, ns)
	}
	return out, rows.Err()
}

func (s *Store) GetNameserverSet(ctx context.Context, id string) (NameserverSet, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT id, name, primary_ns, secondary_ns, primary_ipv4, primary_ipv6,
		       secondary_ipv4, secondary_ipv6, soa_mbox, default_ttl, enabled, created_at, updated_at
		FROM dns_nameserver_sets WHERE id = ?`, id)
	ns, err := scanNS(row)
	if errors.Is(err, sql.ErrNoRows) {
		return NameserverSet{}, ErrNotFound
	}
	return ns, err
}

func (s *Store) ActiveNameserverSet(ctx context.Context) (NameserverSet, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT id, name, primary_ns, secondary_ns, primary_ipv4, primary_ipv6,
		       secondary_ipv4, secondary_ipv6, soa_mbox, default_ttl, enabled, created_at, updated_at
		FROM dns_nameserver_sets WHERE enabled = 1
		ORDER BY updated_at DESC LIMIT 1`)
	ns, err := scanNS(row)
	if errors.Is(err, sql.ErrNoRows) {
		return NameserverSet{}, ErrNotFound
	}
	return ns, err
}

type NameserverInput struct {
	Name          string
	PrimaryNS     string
	SecondaryNS   string
	PrimaryIPv4   string
	PrimaryIPv6   string
	SecondaryIPv4 string
	SecondaryIPv6 string
	SOAMbox       string
	DefaultTTL    int
	Enabled       bool
}

func (s *Store) UpsertNameserverSet(ctx context.Context, id string, in NameserverInput) (NameserverSet, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		name = "Default"
	}
	if len(name) > 80 {
		return NameserverSet{}, fmt.Errorf("%w: name too long", ErrValidation)
	}
	primary, err := validateFQDN(in.PrimaryNS, true)
	if err != nil {
		return NameserverSet{}, fmt.Errorf("primary_ns: %w", err)
	}
	secondary, err := validateFQDN(in.SecondaryNS, true)
	if err != nil {
		return NameserverSet{}, fmt.Errorf("secondary_ns: %w", err)
	}
	if primary == secondary {
		return NameserverSet{}, fmt.Errorf("%w: primary and secondary NS must differ", ErrValidation)
	}
	p4, err := validateOptionalIP("ipv4", in.PrimaryIPv4)
	if err != nil {
		return NameserverSet{}, err
	}
	p6, err := validateOptionalIP("ipv6", in.PrimaryIPv6)
	if err != nil {
		return NameserverSet{}, err
	}
	s4, err := validateOptionalIP("ipv4", in.SecondaryIPv4)
	if err != nil {
		return NameserverSet{}, err
	}
	s6, err := validateOptionalIP("ipv6", in.SecondaryIPv6)
	if err != nil {
		return NameserverSet{}, err
	}
	if p4 == "" && p6 == "" {
		return NameserverSet{}, fmt.Errorf("%w: primary NS needs at least one glue IP", ErrValidation)
	}
	mbox, err := validateSOAMbox(in.SOAMbox)
	if err != nil {
		return NameserverSet{}, err
	}
	ttl, err := validateTTL(in.DefaultTTL)
	if err != nil {
		return NameserverSet{}, err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	if id == "" {
		id = newID()
		_, err = s.db.ExecContext(ctx, `
			INSERT INTO dns_nameserver_sets (
				id, name, primary_ns, secondary_ns, primary_ipv4, primary_ipv6,
				secondary_ipv4, secondary_ipv6, soa_mbox, default_ttl, enabled, created_at, updated_at
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			id, name, primary, secondary, p4, p6, s4, s6, mbox, ttl, boolInt(in.Enabled), now, now)
	} else {
		res, err2 := s.db.ExecContext(ctx, `
			UPDATE dns_nameserver_sets SET
				name = ?, primary_ns = ?, secondary_ns = ?, primary_ipv4 = ?, primary_ipv6 = ?,
				secondary_ipv4 = ?, secondary_ipv6 = ?, soa_mbox = ?, default_ttl = ?, enabled = ?, updated_at = ?
			WHERE id = ?`,
			name, primary, secondary, p4, p6, s4, s6, mbox, ttl, boolInt(in.Enabled), now, id)
		if err2 != nil {
			return NameserverSet{}, err2
		}
		n, _ := res.RowsAffected()
		if n == 0 {
			return NameserverSet{}, ErrNotFound
		}
		err = nil
	}
	if err != nil {
		return NameserverSet{}, err
	}
	return s.GetNameserverSet(ctx, id)
}

func (s *Store) ListDomains(ctx context.Context) ([]Domain, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT d.id, d.name, d.nameserver_set_id, d.status, d.notes, d.created_at, d.updated_at,
		       (SELECT COUNT(*) FROM dns_records r WHERE r.domain_id = d.id) AS record_count
		FROM domains d
		ORDER BY d.name ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Domain
	for rows.Next() {
		d, err := scanDomain(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func (s *Store) GetDomain(ctx context.Context, id string) (Domain, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT d.id, d.name, d.nameserver_set_id, d.status, d.notes, d.created_at, d.updated_at,
		       (SELECT COUNT(*) FROM dns_records r WHERE r.domain_id = d.id) AS record_count
		FROM domains d WHERE d.id = ?`, id)
	d, err := scanDomain(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Domain{}, ErrNotFound
	}
	return d, err
}

type DomainInput struct {
	Name            string
	NameserverSetID string
	Status          string
	Notes           string
	SeedApexIPv4    string
	SeedApexIPv6    string
}

func (s *Store) CreateDomain(ctx context.Context, in DomainInput) (Domain, error) {
	name, err := validateFQDN(in.Name, true)
	if err != nil {
		return Domain{}, err
	}
	status, err := normalizeStatus(in.Status)
	if err != nil {
		return Domain{}, err
	}
	notes := strings.TrimSpace(in.Notes)
	if len(notes) > 500 || strings.ContainsAny(notes, "\r\n\x00") {
		return Domain{}, fmt.Errorf("%w: notes", ErrValidation)
	}
	nsID := strings.TrimSpace(in.NameserverSetID)
	ns, err := s.resolveNSSet(ctx, nsID)
	if err != nil {
		return Domain{}, err
	}
	now := time.Now().UTC()
	nowStr := now.Format(time.RFC3339)
	id := newID()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Domain{}, err
	}
	defer func() { _ = tx.Rollback() }()

	_, err = tx.ExecContext(ctx, `
		INSERT INTO domains (id, name, nameserver_set_id, status, notes, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`, id, name, ns.ID, status, notes, nowStr, nowStr)
	if err != nil {
		if isUnique(err) {
			return Domain{}, fmt.Errorf("%w: domain already exists", ErrConflict)
		}
		return Domain{}, err
	}
	seeds := defaultRecords(id, name, ns, in.SeedApexIPv4, in.SeedApexIPv6, nowStr)
	for _, rec := range seeds {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO dns_records (id, domain_id, name, type, content, ttl, priority, enabled, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, 1, ?, ?)`,
			rec.ID, rec.DomainID, rec.Name, rec.Type, rec.Content, rec.TTL, rec.Priority, nowStr, nowStr); err != nil {
			return Domain{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return Domain{}, err
	}
	return s.GetDomain(ctx, id)
}

func (s *Store) UpdateDomain(ctx context.Context, id string, in DomainInput) (Domain, error) {
	status, err := normalizeStatus(in.Status)
	if err != nil {
		return Domain{}, err
	}
	notes := strings.TrimSpace(in.Notes)
	if len(notes) > 500 || strings.ContainsAny(notes, "\r\n\x00") {
		return Domain{}, fmt.Errorf("%w: notes", ErrValidation)
	}
	ns, err := s.resolveNSSet(ctx, in.NameserverSetID)
	if err != nil {
		return Domain{}, err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := s.db.ExecContext(ctx, `
		UPDATE domains SET nameserver_set_id = ?, status = ?, notes = ?, updated_at = ?
		WHERE id = ?`, ns.ID, status, notes, now, id)
	if err != nil {
		return Domain{}, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return Domain{}, ErrNotFound
	}
	return s.GetDomain(ctx, id)
}

func (s *Store) DeleteDomain(ctx context.Context, id string) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM domains WHERE id = ?`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) ListRecords(ctx context.Context, domainID string) ([]Record, error) {
	if _, err := s.GetDomain(ctx, domainID); err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, domain_id, name, type, content, ttl, priority, enabled, created_at, updated_at
		FROM dns_records WHERE domain_id = ?
		ORDER BY type ASC, name ASC, priority ASC, content ASC`, domainID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Record
	for rows.Next() {
		rec, err := scanRecord(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, rec)
	}
	return out, rows.Err()
}

type RecordInput struct {
	Name     string
	Type     string
	Content  string
	TTL      int
	Priority int
	Enabled  *bool
}

func (s *Store) CreateRecord(ctx context.Context, domainID string, in RecordInput) (Record, error) {
	if _, err := s.GetDomain(ctx, domainID); err != nil {
		return Record{}, err
	}
	rec, err := normalizeRecord(domainID, "", in)
	if err != nil {
		return Record{}, err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	rec.ID = newID()
	rec.CreatedAt = time.Now().UTC()
	rec.UpdatedAt = rec.CreatedAt
	_, err = s.db.ExecContext(ctx, `
		INSERT INTO dns_records (id, domain_id, name, type, content, ttl, priority, enabled, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		rec.ID, rec.DomainID, rec.Name, rec.Type, rec.Content, rec.TTL, rec.Priority, boolInt(rec.Enabled), now, now)
	if err != nil {
		if isUnique(err) {
			return Record{}, fmt.Errorf("%w: duplicate record", ErrConflict)
		}
		return Record{}, err
	}
	return s.GetRecord(ctx, domainID, rec.ID)
}

func (s *Store) UpdateRecord(ctx context.Context, domainID, recordID string, in RecordInput) (Record, error) {
	existing, err := s.GetRecord(ctx, domainID, recordID)
	if err != nil {
		return Record{}, err
	}
	if in.Name == "" {
		in.Name = existing.Name
	}
	if in.Type == "" {
		in.Type = existing.Type
	}
	if in.Content == "" {
		in.Content = existing.Content
	}
	if in.TTL == 0 {
		in.TTL = existing.TTL
	}
	if in.Enabled == nil {
		v := existing.Enabled
		in.Enabled = &v
	}
	if in.Type == "MX" || in.Type == "SRV" {
		// keep priority from input (0 is valid)
	} else {
		in.Priority = 0
	}
	rec, err := normalizeRecord(domainID, recordID, in)
	if err != nil {
		return Record{}, err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	_, err = s.db.ExecContext(ctx, `
		UPDATE dns_records SET name = ?, type = ?, content = ?, ttl = ?, priority = ?, enabled = ?, updated_at = ?
		WHERE id = ? AND domain_id = ?`,
		rec.Name, rec.Type, rec.Content, rec.TTL, rec.Priority, boolInt(rec.Enabled), now, recordID, domainID)
	if err != nil {
		if isUnique(err) {
			return Record{}, fmt.Errorf("%w: duplicate record", ErrConflict)
		}
		return Record{}, err
	}
	return s.GetRecord(ctx, domainID, recordID)
}

func (s *Store) DeleteRecord(ctx context.Context, domainID, recordID string) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM dns_records WHERE id = ? AND domain_id = ?`, recordID, domainID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) GetRecord(ctx context.Context, domainID, recordID string) (Record, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT id, domain_id, name, type, content, ttl, priority, enabled, created_at, updated_at
		FROM dns_records WHERE id = ? AND domain_id = ?`, recordID, domainID)
	rec, err := scanRecord(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Record{}, ErrNotFound
	}
	return rec, err
}

func (s *Store) Counts(ctx context.Context) (domains, records int, err error) {
	err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM domains`).Scan(&domains)
	if err != nil {
		return 0, 0, err
	}
	err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM dns_records`).Scan(&records)
	return domains, records, err
}

func (s *Store) ExportSnapshot(ctx context.Context) ([]Domain, map[string][]Record, map[string]NameserverSet, error) {
	domains, err := s.ListDomains(ctx)
	if err != nil {
		return nil, nil, nil, err
	}
	sets, err := s.ListNameserverSets(ctx)
	if err != nil {
		return nil, nil, nil, err
	}
	nsByID := map[string]NameserverSet{}
	for _, ns := range sets {
		nsByID[ns.ID] = ns
	}
	recs := map[string][]Record{}
	for _, d := range domains {
		list, err := s.ListRecords(ctx, d.ID)
		if err != nil {
			return nil, nil, nil, err
		}
		recs[d.ID] = list
	}
	return domains, recs, nsByID, nil
}

func (s *Store) resolveNSSet(ctx context.Context, id string) (NameserverSet, error) {
	if id == "" {
		ns, err := s.ActiveNameserverSet(ctx)
		if err != nil {
			return NameserverSet{}, fmt.Errorf("%w: configure nameservers first", ErrValidation)
		}
		return ns, nil
	}
	return s.GetNameserverSet(ctx, id)
}

func defaultRecords(domainID, apex string, ns NameserverSet, ipv4, ipv6, now string) []Record {
	ttl := ns.DefaultTTL
	if ttl <= 0 {
		ttl = 300
	}
	out := []Record{
		{ID: newID(), DomainID: domainID, Name: "@", Type: "NS", Content: ns.PrimaryNS + ".", TTL: ttl, Enabled: true},
		{ID: newID(), DomainID: domainID, Name: "@", Type: "NS", Content: ns.SecondaryNS + ".", TTL: ttl, Enabled: true},
	}
	_ = apex
	_ = now
	if ip, err := validateOptionalIP("ipv4", ipv4); err == nil && ip != "" {
		out = append(out, Record{ID: newID(), DomainID: domainID, Name: "@", Type: "A", Content: ip, TTL: ttl, Enabled: true})
	}
	if ip, err := validateOptionalIP("ipv6", ipv6); err == nil && ip != "" {
		out = append(out, Record{ID: newID(), DomainID: domainID, Name: "@", Type: "AAAA", Content: ip, TTL: ttl, Enabled: true})
	}
	// Glue for NS hostnames when they are under this apex
	out = append(out, glueRecords(domainID, apex, ns, ttl)...)
	return out
}

func glueRecords(domainID, apex string, ns NameserverSet, ttl int) []Record {
	var out []Record
	add := func(host, ipv4, ipv6 string) {
		host = strings.TrimSuffix(strings.ToLower(host), ".")
		apex = strings.ToLower(apex)
		if !strings.HasSuffix(host, "."+apex) && host != apex {
			return
		}
		rel := "@"
		if host != apex {
			rel = strings.TrimSuffix(host, "."+apex)
		}
		if ipv4 != "" {
			out = append(out, Record{ID: newID(), DomainID: domainID, Name: rel, Type: "A", Content: ipv4, TTL: ttl, Enabled: true})
		}
		if ipv6 != "" {
			out = append(out, Record{ID: newID(), DomainID: domainID, Name: rel, Type: "AAAA", Content: ipv6, TTL: ttl, Enabled: true})
		}
	}
	add(ns.PrimaryNS, ns.PrimaryIPv4, ns.PrimaryIPv6)
	add(ns.SecondaryNS, ns.SecondaryIPv4, ns.SecondaryIPv6)
	return out
}

func normalizeRecord(domainID, id string, in RecordInput) (Record, error) {
	name, err := validateRelativeName(in.Name)
	if err != nil {
		return Record{}, err
	}
	typ, err := validateRecordType(in.Type)
	if err != nil {
		return Record{}, err
	}
	content, prio, err := validateContent(typ, in.Content, in.Priority)
	if err != nil {
		return Record{}, err
	}
	ttl, err := validateTTL(in.TTL)
	if err != nil {
		return Record{}, err
	}
	enabled := true
	if in.Enabled != nil {
		enabled = *in.Enabled
	}
	return Record{
		ID:       id,
		DomainID: domainID,
		Name:     name,
		Type:     typ,
		Content:  content,
		TTL:      ttl,
		Priority: prio,
		Enabled:  enabled,
	}, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanNS(row rowScanner) (NameserverSet, error) {
	var ns NameserverSet
	var enabled int
	var created, updated string
	err := row.Scan(&ns.ID, &ns.Name, &ns.PrimaryNS, &ns.SecondaryNS, &ns.PrimaryIPv4, &ns.PrimaryIPv6,
		&ns.SecondaryIPv4, &ns.SecondaryIPv6, &ns.SOAMbox, &ns.DefaultTTL, &enabled, &created, &updated)
	if err != nil {
		return NameserverSet{}, err
	}
	ns.Enabled = enabled == 1
	ns.CreatedAt, _ = time.Parse(time.RFC3339, created)
	ns.UpdatedAt, _ = time.Parse(time.RFC3339, updated)
	return ns, nil
}

func scanDomain(row rowScanner) (Domain, error) {
	var d Domain
	var created, updated string
	err := row.Scan(&d.ID, &d.Name, &d.NameserverSetID, &d.Status, &d.Notes, &created, &updated, &d.RecordCount)
	if err != nil {
		return Domain{}, err
	}
	d.CreatedAt, _ = time.Parse(time.RFC3339, created)
	d.UpdatedAt, _ = time.Parse(time.RFC3339, updated)
	return d, nil
}

func scanRecord(row rowScanner) (Record, error) {
	var r Record
	var enabled int
	var created, updated string
	err := row.Scan(&r.ID, &r.DomainID, &r.Name, &r.Type, &r.Content, &r.TTL, &r.Priority, &enabled, &created, &updated)
	if err != nil {
		return Record{}, err
	}
	r.Enabled = enabled == 1
	r.CreatedAt, _ = time.Parse(time.RFC3339, created)
	r.UpdatedAt, _ = time.Parse(time.RFC3339, updated)
	return r, nil
}

func boolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}

func isUnique(err error) bool {
	return err != nil && strings.Contains(strings.ToLower(err.Error()), "unique")
}
