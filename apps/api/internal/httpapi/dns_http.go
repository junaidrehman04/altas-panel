package httpapi

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/junaidrehman04/altas/apps/api/internal/dnsmgmt"
)

func (h *handler) requireSession(w http.ResponseWriter, r *http.Request) bool {
	if _, err := h.currentUser(r); err != nil {
		h.writeAuthError(w, err)
		return false
	}
	return true
}

func (h *handler) dnsStatus(w http.ResponseWriter, r *http.Request) {
	if !h.requireSession(w, r) {
		return
	}
	st, err := h.dns.Status(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Could not read DNS status."})
		return
	}
	writeJSON(w, http.StatusOK, st)
}

func (h *handler) listNameservers(w http.ResponseWriter, r *http.Request) {
	if !h.requireSession(w, r) {
		return
	}
	list, err := h.dns.Store().ListNameserverSets(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Could not list nameservers."})
		return
	}
	if list == nil {
		list = []dnsmgmt.NameserverSet{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"nameservers": list})
}

func (h *handler) putNameservers(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireAdmin(w, r); !ok {
		return
	}
	var body struct {
		ID            string `json:"id"`
		Name          string `json:"name"`
		PrimaryNS     string `json:"primary_ns"`
		SecondaryNS   string `json:"secondary_ns"`
		PrimaryIPv4   string `json:"primary_ipv4"`
		PrimaryIPv6   string `json:"primary_ipv6"`
		SecondaryIPv4 string `json:"secondary_ipv4"`
		SecondaryIPv6 string `json:"secondary_ipv6"`
		SOAMbox       string `json:"soa_mbox"`
		DefaultTTL    int    `json:"default_ttl"`
		Enabled       *bool  `json:"enabled"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	enabled := true
	if body.Enabled != nil {
		enabled = *body.Enabled
	}
	ns, err := h.dns.Store().UpsertNameserverSet(r.Context(), body.ID, dnsmgmt.NameserverInput{
		Name:          body.Name,
		PrimaryNS:     body.PrimaryNS,
		SecondaryNS:   body.SecondaryNS,
		PrimaryIPv4:   body.PrimaryIPv4,
		PrimaryIPv6:   body.PrimaryIPv6,
		SecondaryIPv4: body.SecondaryIPv4,
		SecondaryIPv6: body.SecondaryIPv6,
		SOAMbox:       body.SOAMbox,
		DefaultTTL:    body.DefaultTTL,
		Enabled:       enabled,
	})
	if err != nil {
		h.writeDNSError(w, err)
		return
	}
	h.dns.AfterMutate(r.Context())
	writeJSON(w, http.StatusOK, ns)
}

func (h *handler) dnsEnable(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireAdmin(w, r); !ok {
		return
	}
	if !decodeJSON(w, r, &struct{}{}) {
		return
	}
	st, err := h.dns.Enable(r.Context())
	if err != nil {
		h.writeDNSError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, st)
}

func (h *handler) dnsDisable(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireAdmin(w, r); !ok {
		return
	}
	if !decodeJSON(w, r, &struct{}{}) {
		return
	}
	st, err := h.dns.Disable(r.Context())
	if err != nil {
		h.writeDNSError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, st)
}

func (h *handler) dnsReload(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireAdmin(w, r); !ok {
		return
	}
	if !decodeJSON(w, r, &struct{}{}) {
		return
	}
	st, err := h.dns.Reload(r.Context())
	if err != nil {
		h.writeDNSError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, st)
}

func (h *handler) listDomains(w http.ResponseWriter, r *http.Request) {
	if !h.requireSession(w, r) {
		return
	}
	list, err := h.dns.Store().ListDomains(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Could not list domains."})
		return
	}
	if list == nil {
		list = []dnsmgmt.Domain{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"domains": list})
}

func (h *handler) createDomain(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireAdmin(w, r); !ok {
		return
	}
	var body struct {
		Name            string `json:"name"`
		NameserverSetID string `json:"nameserver_set_id"`
		Status          string `json:"status"`
		Notes           string `json:"notes"`
		SeedApexIPv4    string `json:"seed_apex_ipv4"`
		SeedApexIPv6    string `json:"seed_apex_ipv6"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	d, err := h.dns.Store().CreateDomain(r.Context(), dnsmgmt.DomainInput{
		Name:            body.Name,
		NameserverSetID: body.NameserverSetID,
		Status:          body.Status,
		Notes:           body.Notes,
		SeedApexIPv4:    body.SeedApexIPv4,
		SeedApexIPv6:    body.SeedApexIPv6,
	})
	if err != nil {
		h.writeDNSError(w, err)
		return
	}
	h.dns.AfterMutate(r.Context())
	writeJSON(w, http.StatusCreated, d)
}

func (h *handler) getDomain(w http.ResponseWriter, r *http.Request) {
	if !h.requireSession(w, r) {
		return
	}
	d, err := h.dns.Store().GetDomain(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		h.writeDNSError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, d)
}

func (h *handler) patchDomain(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireAdmin(w, r); !ok {
		return
	}
	var body struct {
		NameserverSetID string `json:"nameserver_set_id"`
		Status          string `json:"status"`
		Notes           string `json:"notes"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	d, err := h.dns.Store().UpdateDomain(r.Context(), chi.URLParam(r, "id"), dnsmgmt.DomainInput{
		NameserverSetID: body.NameserverSetID,
		Status:          body.Status,
		Notes:           body.Notes,
	})
	if err != nil {
		h.writeDNSError(w, err)
		return
	}
	h.dns.AfterMutate(r.Context())
	writeJSON(w, http.StatusOK, d)
}

func (h *handler) deleteDomain(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireAdmin(w, r); !ok {
		return
	}
	if err := h.dns.Store().DeleteDomain(r.Context(), chi.URLParam(r, "id")); err != nil {
		h.writeDNSError(w, err)
		return
	}
	h.dns.AfterMutate(r.Context())
	w.WriteHeader(http.StatusNoContent)
}

func (h *handler) listRecords(w http.ResponseWriter, r *http.Request) {
	if !h.requireSession(w, r) {
		return
	}
	list, err := h.dns.Store().ListRecords(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		h.writeDNSError(w, err)
		return
	}
	if list == nil {
		list = []dnsmgmt.Record{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"records": list})
}

func (h *handler) createRecord(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireAdmin(w, r); !ok {
		return
	}
	var body struct {
		Name     string `json:"name"`
		Type     string `json:"type"`
		Content  string `json:"content"`
		TTL      int    `json:"ttl"`
		Priority int    `json:"priority"`
		Enabled  *bool  `json:"enabled"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	rec, err := h.dns.Store().CreateRecord(r.Context(), chi.URLParam(r, "id"), dnsmgmt.RecordInput{
		Name: body.Name, Type: body.Type, Content: body.Content, TTL: body.TTL, Priority: body.Priority, Enabled: body.Enabled,
	})
	if err != nil {
		h.writeDNSError(w, err)
		return
	}
	h.dns.AfterMutate(r.Context())
	writeJSON(w, http.StatusCreated, rec)
}

func (h *handler) patchRecord(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireAdmin(w, r); !ok {
		return
	}
	var body struct {
		Name     string `json:"name"`
		Type     string `json:"type"`
		Content  string `json:"content"`
		TTL      int    `json:"ttl"`
		Priority int    `json:"priority"`
		Enabled  *bool  `json:"enabled"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	rec, err := h.dns.Store().UpdateRecord(r.Context(), chi.URLParam(r, "id"), chi.URLParam(r, "rid"), dnsmgmt.RecordInput{
		Name: body.Name, Type: body.Type, Content: body.Content, TTL: body.TTL, Priority: body.Priority, Enabled: body.Enabled,
	})
	if err != nil {
		h.writeDNSError(w, err)
		return
	}
	h.dns.AfterMutate(r.Context())
	writeJSON(w, http.StatusOK, rec)
}

func (h *handler) deleteRecord(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireAdmin(w, r); !ok {
		return
	}
	if err := h.dns.Store().DeleteRecord(r.Context(), chi.URLParam(r, "id"), chi.URLParam(r, "rid")); err != nil {
		h.writeDNSError(w, err)
		return
	}
	h.dns.AfterMutate(r.Context())
	w.WriteHeader(http.StatusNoContent)
}

func (h *handler) writeDNSError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, dnsmgmt.ErrValidation):
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
	case errors.Is(err, dnsmgmt.ErrNotFound):
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Not found."})
	case errors.Is(err, dnsmgmt.ErrConflict):
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
	default:
		h.log.Printf("dns: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "DNS operation failed."})
	}
}
