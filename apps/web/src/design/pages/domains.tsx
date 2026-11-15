import { useCallback, useEffect, useMemo, useState } from "react"
import { ApiError, api } from "../../lib/api"
import { useAuth } from "../../lib/auth"
import type { DnsRecord, DnsStatus, Domain, NameserverSet } from "../../lib/domains"
import { RECORD_TYPES } from "../../lib/domains"
import { Badge, Icon, Panel, SourceTag, Spinner, Stat, Tabs } from "../ui"

type Tab = "domains" | "dns" | "nameservers"

export function DomainsPage({ initialTab }: { initialTab?: string }) {
  const { user } = useAuth()
  const admin = !!user?.is_admin
  const [tab, setTab] = useState<Tab>(() => (["domains", "dns", "nameservers"] as const).find((t) => t === initialTab) ?? "domains")
  const [domains, setDomains] = useState<Domain[]>([])
  const [records, setRecords] = useState<DnsRecord[]>([])
  const [nameservers, setNameservers] = useState<NameserverSet[]>([])
  const [status, setStatus] = useState<DnsStatus | null>(null)
  const [selectedId, setSelectedId] = useState("")
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [notice, setNotice] = useState<string | null>(null)
  const [pending, setPending] = useState(false)

  const [addOpen, setAddOpen] = useState(false)
  const [recordOpen, setRecordOpen] = useState(false)
  const [editing, setEditing] = useState<DnsRecord | null>(null)
  const [nsDraft, setNsDraft] = useState<Partial<NameserverSet> | null>(null)

  const selected = useMemo(() => domains.find((d) => d.id === selectedId) ?? domains[0] ?? null, [domains, selectedId])

  const reload = useCallback(async (keepSelection?: string) => {
    setLoading(true)
    setError(null)
    try {
      const [d, ns, st] = await Promise.all([
        api<{ domains: Domain[] }>("/api/domains"),
        api<{ nameservers: NameserverSet[] }>("/api/dns/nameservers"),
        api<DnsStatus>("/api/dns/status"),
      ])
      setDomains(d.domains ?? [])
      setNameservers(ns.nameservers ?? [])
      setStatus(st)
      const current = keepSelection || selectedId
      const pick = current && d.domains?.some((x) => x.id === current) ? current : d.domains?.[0]?.id ?? ""
      setSelectedId(pick)
      if (pick) {
        const rec = await api<{ records: DnsRecord[] }>(`/api/domains/${pick}/records`)
        setRecords(rec.records ?? [])
      } else {
        setRecords([])
      }
      setNsDraft((prev) => {
        if (ns.nameservers?.[0]) {
          if (prev?.id && ns.nameservers.some((x) => x.id === prev.id)) return prev
          return ns.nameservers[0]
        }
        return prev ?? {
          name: "Default",
          primary_ns: "ns1.example.com",
          secondary_ns: "ns2.example.com",
          primary_ipv4: "",
          primary_ipv6: "",
          secondary_ipv4: "",
          secondary_ipv6: "",
          soa_mbox: "hostmaster",
          default_ttl: 300,
          enabled: true,
        }
      })
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "Could not load domains.")
    } finally {
      setLoading(false)
    }
  }, [selectedId])

  useEffect(() => { void reload() }, []) // initial load only

  async function selectDomain(id: string) {
    setSelectedId(id)
    try {
      const rec = await api<{ records: DnsRecord[] }>(`/api/domains/${id}/records`)
      setRecords(rec.records ?? [])
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "Could not load records.")
    }
  }

  async function run(label: string, fn: () => Promise<void>) {
    setPending(true)
    setError(null)
    setNotice(null)
    try {
      await fn()
      setNotice(label)
      await reload()
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "Request failed.")
    } finally {
      setPending(false)
    }
  }

  return (
    <div className="page">
      <Tabs
        label="Domain sections"
        value={tab}
        onChange={setTab}
        items={[
          { value: "domains", label: "Domains", badge: domains.length || undefined },
          { value: "dns", label: "DNS" },
          { value: "nameservers", label: "Nameservers" },
        ]}
      />
      {(error || notice) && (
        <div className={`notice ${error ? "danger" : ""}`} style={{ marginBottom: 12 }}>
          <Icon name={error ? "warning" : "check"} size={14} />
          <span>{error ?? notice}</span>
        </div>
      )}
      {!admin && <p className="note" style={{ marginBottom: 12 }}><Icon name="info" size={14} /> Domain and DNS changes are limited to the panel admin. You can still browse zones.</p>}

      {tab === "domains" && (
        <>
          <div className="stat-strip">
            <Stat label="Domains" value={loading && !domains.length ? "—" : String(domains.length)} context="Managed zone apexes" source="measured" />
            <Stat label="DNS records" value={status ? String(status.record_count) : "—"} context="Across all zones" />
            <Stat label="DNS service" value={status?.unit_active ? "Active" : status?.enabled ? "Enabled" : "Off"} context={status?.note || status?.listening_hint} source={status?.unit_active ? "live" : "unavailable"} />
            <Stat label="CoreDNS" value={status?.binary_found ? "Present" : "Missing"} context={status?.binary || "Binary path unset"} />
          </div>
          <Panel
            title="Managed domains"
            definition="Each domain is an authoritative zone published when CoreDNS is enabled."
            state={loading && !domains.length ? "loading" : domains.length ? "ready" : "empty"}
            stateTitle="No domains yet"
            stateText={admin ? "Add a domain after configuring nameservers. NS and optional apex records are seeded automatically." : "Ask an admin to add the first domain."}
            meta={<SourceTag kind="measured" detail="SQLite" />}
            actions={admin ? <button className="btn btn-primary btn-sm" disabled={pending || !nameservers.length} onClick={() => setAddOpen(true)}><Icon name="layers" size={13} />Add domain</button> : undefined}
            minHeight={280}
          >
            <div className="table-wrap">
              <table className="table compact">
                <thead><tr><th>Domain</th><th>Status</th><th className="num">Records</th><th>Notes</th><th /></tr></thead>
                <tbody>
                  {domains.map((d) => (
                    <tr key={d.id}>
                      <td><button className="linkish mono" onClick={() => { void selectDomain(d.id); setTab("dns") }}><b>{d.name}</b></button></td>
                      <td><Badge tone={d.status === "active" ? "ok" : "muted"}>{d.status}</Badge></td>
                      <td className="num mono">{d.record_count ?? 0}</td>
                      <td><small>{d.notes || "—"}</small></td>
                      <td className="num">
                        {admin && (
                          <button className="btn btn-sm" disabled={pending} onClick={() => void run("Domain removed", async () => {
                            await api(`/api/domains/${d.id}`, { method: "DELETE" })
                          })}>Delete</button>
                        )}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </Panel>
        </>
      )}

      {tab === "dns" && (
        <Panel
          title={selected ? `DNS · ${selected.name}` : "DNS records"}
          definition="Resource records for the selected zone. Changes are written to SQLite and exported to CoreDNS zone files."
          state={loading ? "loading" : !selected ? "empty" : "ready"}
          stateTitle="Select a domain"
          stateText="Add a domain first, then manage its records here."
          meta={<SourceTag kind="measured" />}
          actions={
            <div style={{ display: "flex", gap: 8, alignItems: "center" }}>
              <select className="input" value={selected?.id ?? ""} onChange={(e) => void selectDomain(e.target.value)} aria-label="Domain" style={{ minWidth: 180 }}>
                {domains.map((d) => <option key={d.id} value={d.id}>{d.name}</option>)}
              </select>
              {admin && selected && <button className="btn btn-primary btn-sm" disabled={pending} onClick={() => { setEditing(null); setRecordOpen(true) }}><Icon name="layers" size={13} />Add record</button>}
            </div>
          }
          minHeight={320}
        >
          <div className="table-wrap">
            <table className="table compact">
              <thead><tr><th>Type</th><th>Name</th><th>Content</th><th className="num">TTL</th><th className="num">Priority</th><th /><th /></tr></thead>
              <tbody>
                {records.map((r) => (
                  <tr key={r.id}>
                    <td><Badge tone="info">{r.type}</Badge></td>
                    <td className="mono">{r.name}</td>
                    <td className="mono" style={{ maxWidth: 360, overflow: "hidden", textOverflow: "ellipsis" }}>{r.content}</td>
                    <td className="num mono">{r.ttl}</td>
                    <td className="num mono">{r.type === "MX" || r.type === "SRV" ? r.priority : "—"}</td>
                    <td>{r.enabled ? <Badge tone="ok">on</Badge> : <Badge tone="muted">off</Badge>}</td>
                    <td className="num">
                      {admin && (
                        <div style={{ display: "flex", gap: 6, justifyContent: "flex-end" }}>
                          <button className="btn btn-sm" onClick={() => { setEditing(r); setRecordOpen(true) }}>Edit</button>
                          <button className="btn btn-sm" disabled={pending} onClick={() => void run("Record deleted", async () => {
                            await api(`/api/domains/${r.domain_id}/records/${r.id}`, { method: "DELETE" })
                          })}>Delete</button>
                        </div>
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </Panel>
      )}

      {tab === "nameservers" && (
        <>
          <div className="stat-strip">
            <Stat label="Service" value={status?.enabled ? "Enabled" : "Disabled"} context={status?.unit || "altas-dns"} source={status?.unit_active ? "live" : "unavailable"} />
            <Stat label="Unit" value={status?.unit_active ? "Active" : "Inactive"} context={status?.listening_hint} />
            <Stat label="Apply" value={status?.apply_error ? "Error" : "OK"} context={status?.apply_error || "Last export succeeded or not yet run"} source={status?.apply_error ? "unavailable" : "measured"} />
          </div>
          {status?.note && <p className="note" style={{ marginBottom: 12 }}><Icon name="info" size={14} />{status.note}</p>}
          <div className="grid g-12">
            <Panel className="span-8" title="Custom nameservers" definition="NS1/NS2 hostnames and glue IPs used for new zones and registrar instructions." state={nsDraft ? "ready" : "loading"} minHeight={360}
              actions={admin ? <button className="btn btn-primary btn-sm" disabled={pending || !nsDraft} onClick={() => void run("Nameservers saved", async () => {
                if (!nsDraft) return
                await api("/api/dns/nameservers", {
                  method: "PUT",
                  body: JSON.stringify({
                    id: nsDraft.id || "",
                    name: nsDraft.name,
                    primary_ns: nsDraft.primary_ns,
                    secondary_ns: nsDraft.secondary_ns,
                    primary_ipv4: nsDraft.primary_ipv4,
                    primary_ipv6: nsDraft.primary_ipv6,
                    secondary_ipv4: nsDraft.secondary_ipv4,
                    secondary_ipv6: nsDraft.secondary_ipv6,
                    soa_mbox: nsDraft.soa_mbox,
                    default_ttl: nsDraft.default_ttl,
                    enabled: true,
                  }),
                })
              })}>{pending ? <Spinner size={13} /> : null}Save</button> : undefined}
            >
              {nsDraft && (
                <div className="form-grid">
                  <Field label="Profile name"><input className="input" disabled={!admin} value={nsDraft.name ?? ""} onChange={(e) => setNsDraft({ ...nsDraft, name: e.target.value })} /></Field>
                  <Field label="Primary NS"><input className="input mono" disabled={!admin} value={nsDraft.primary_ns ?? ""} onChange={(e) => setNsDraft({ ...nsDraft, primary_ns: e.target.value })} placeholder="ns1.example.com" /></Field>
                  <Field label="Secondary NS"><input className="input mono" disabled={!admin} value={nsDraft.secondary_ns ?? ""} onChange={(e) => setNsDraft({ ...nsDraft, secondary_ns: e.target.value })} placeholder="ns2.example.com" /></Field>
                  <Field label="Primary IPv4"><input className="input mono" disabled={!admin} value={nsDraft.primary_ipv4 ?? ""} onChange={(e) => setNsDraft({ ...nsDraft, primary_ipv4: e.target.value })} /></Field>
                  <Field label="Primary IPv6"><input className="input mono" disabled={!admin} value={nsDraft.primary_ipv6 ?? ""} onChange={(e) => setNsDraft({ ...nsDraft, primary_ipv6: e.target.value })} /></Field>
                  <Field label="Secondary IPv4"><input className="input mono" disabled={!admin} value={nsDraft.secondary_ipv4 ?? ""} onChange={(e) => setNsDraft({ ...nsDraft, secondary_ipv4: e.target.value })} /></Field>
                  <Field label="Secondary IPv6"><input className="input mono" disabled={!admin} value={nsDraft.secondary_ipv6 ?? ""} onChange={(e) => setNsDraft({ ...nsDraft, secondary_ipv6: e.target.value })} /></Field>
                  <Field label="SOA mailbox"><input className="input mono" disabled={!admin} value={nsDraft.soa_mbox ?? ""} onChange={(e) => setNsDraft({ ...nsDraft, soa_mbox: e.target.value })} /></Field>
                  <Field label="Default TTL"><input className="input mono" type="number" disabled={!admin} value={nsDraft.default_ttl ?? 300} onChange={(e) => setNsDraft({ ...nsDraft, default_ttl: Number(e.target.value) || 300 })} /></Field>
                </div>
              )}
            </Panel>
            <Panel className="span-4" title="Authoritative DNS" definition="Live CoreDNS on UDP/TCP 53. Requires a host systemd install and a CoreDNS binary." state="ready" minHeight={360}>
              <div style={{ display: "grid", gap: 10 }}>
                <p className="note">Binary: <code className="mono">{status?.binary ?? "—"}</code></p>
                <p className="note">Root: <code className="mono">{status?.root ?? "—"}</code></p>
                {admin && (
                  <div style={{ display: "flex", flexWrap: "wrap", gap: 8 }}>
                    {!status?.enabled ? (
                      <button className="btn btn-primary" disabled={pending} onClick={() => void run("DNS enabled", async () => { await api("/api/dns/service/enable", { method: "POST", body: "{}" }) })}>Enable DNS</button>
                    ) : (
                      <button className="btn" disabled={pending} onClick={() => void run("DNS disabled", async () => { await api("/api/dns/service/disable", { method: "POST", body: "{}" }) })}>Disable DNS</button>
                    )}
                    <button className="btn" disabled={pending} onClick={() => void run("Zones reloaded", async () => { await api("/api/dns/service/reload", { method: "POST", body: "{}" }) })}>Reload zones</button>
                  </div>
                )}
                {nameservers[0] && (
                  <div className="panel-foot" style={{ display: "block", whiteSpace: "normal" }}>
                    At your registrar, set nameservers to{" "}
                    <code className="mono">{nameservers[0].primary_ns}</code> and{" "}
                    <code className="mono">{nameservers[0].secondary_ns}</code>
                    {nameservers[0].primary_ipv4 ? <> (glue {nameservers[0].primary_ipv4}{nameservers[0].secondary_ipv4 ? ` / ${nameservers[0].secondary_ipv4}` : ""})</> : null}.
                  </div>
                )}
              </div>
            </Panel>
          </div>
        </>
      )}

      {addOpen && <AddDomainDialog nameservers={nameservers} onClose={() => setAddOpen(false)} onSave={(body) => void run("Domain added", async () => {
        await api("/api/domains", { method: "POST", body: JSON.stringify(body) })
        setAddOpen(false)
      })} />}
      {recordOpen && selected && (
        <RecordDialog
          record={editing}
          domain={selected.name}
          onClose={() => { setRecordOpen(false); setEditing(null) }}
          onSave={(body) => void run(editing ? "Record updated" : "Record added", async () => {
            if (editing) {
              await api(`/api/domains/${selected.id}/records/${editing.id}`, { method: "PATCH", body: JSON.stringify(body) })
            } else {
              await api(`/api/domains/${selected.id}/records`, { method: "POST", body: JSON.stringify(body) })
            }
            setRecordOpen(false)
            setEditing(null)
          })}
        />
      )}
    </div>
  )
}

function Field({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <label className="field">
      <span>{label}</span>
      {children}
    </label>
  )
}

function AddDomainDialog({ nameservers, onClose, onSave }: {
  nameservers: NameserverSet[]
  onClose: () => void
  onSave: (body: { name: string; nameserver_set_id: string; seed_apex_ipv4?: string; notes?: string }) => void
}) {
  const [name, setName] = useState("")
  const [ns, setNs] = useState(nameservers[0]?.id ?? "")
  const [ipv4, setIpv4] = useState("")
  const [notes, setNotes] = useState("")
  return (
    <div className="dialog-backdrop" onMouseDown={onClose}>
      <div className="dialog" role="dialog" aria-modal="true" onMouseDown={(e) => e.stopPropagation()}>
        <div className="dialog-head">
          <span className="dialog-icon primary"><Icon name="layers" size={18} /></span>
          <h2>Add domain</h2>
          <button className="icon-btn ghost" aria-label="Close" onClick={onClose}><Icon name="x" /></button>
        </div>
        <div className="dialog-body">
          <Field label="Domain name"><input className="input mono" autoFocus value={name} onChange={(e) => setName(e.target.value)} placeholder="example.com" /></Field>
          <Field label="Nameserver set">
            <select className="input" value={ns} onChange={(e) => setNs(e.target.value)}>
              {nameservers.map((n) => <option key={n.id} value={n.id}>{n.name} · {n.primary_ns}</option>)}
            </select>
          </Field>
          <Field label="Optional apex A"><input className="input mono" value={ipv4} onChange={(e) => setIpv4(e.target.value)} placeholder="Server IPv4" /></Field>
          <Field label="Notes"><input className="input" value={notes} onChange={(e) => setNotes(e.target.value)} /></Field>
        </div>
        <div className="dialog-foot">
          <button className="btn" onClick={onClose}>Cancel</button>
          <button className="btn btn-primary" disabled={!name.trim() || !ns} onClick={() => onSave({ name: name.trim(), nameserver_set_id: ns, seed_apex_ipv4: ipv4.trim() || undefined, notes: notes.trim() || undefined })}>Create</button>
        </div>
      </div>
    </div>
  )
}

function RecordDialog({ record, domain, onClose, onSave }: {
  record: DnsRecord | null
  domain: string
  onClose: () => void
  onSave: (body: { name: string; type: string; content: string; ttl: number; priority: number; enabled: boolean }) => void
}) {
  const [name, setName] = useState(record?.name ?? "@")
  const [type, setType] = useState(record?.type ?? "A")
  const [content, setContent] = useState(record?.content?.replace(/\.$/, "") ?? "")
  const [ttl, setTtl] = useState(record?.ttl ?? 300)
  const [priority, setPriority] = useState(record?.priority ?? 10)
  const [enabled, setEnabled] = useState(record?.enabled ?? true)
  return (
    <div className="dialog-backdrop" onMouseDown={onClose}>
      <div className="dialog" role="dialog" aria-modal="true" onMouseDown={(e) => e.stopPropagation()}>
        <div className="dialog-head">
          <span className="dialog-icon primary"><Icon name="layers" size={18} /></span>
          <h2>{record ? "Edit record" : "Add record"} · {domain}</h2>
          <button className="icon-btn ghost" aria-label="Close" onClick={onClose}><Icon name="x" /></button>
        </div>
        <div className="dialog-body">
          <Field label="Type">
            <select className="input" value={type} onChange={(e) => setType(e.target.value)}>
              {RECORD_TYPES.map((t) => <option key={t} value={t}>{t}</option>)}
            </select>
          </Field>
          <Field label="Name"><input className="input mono" value={name} onChange={(e) => setName(e.target.value)} placeholder="@ or www" /></Field>
          <Field label="Content"><input className="input mono" value={content} onChange={(e) => setContent(e.target.value)} placeholder={type === "SRV" ? "weight port target" : "Value"} /></Field>
          <Field label="TTL"><input className="input mono" type="number" value={ttl} onChange={(e) => setTtl(Number(e.target.value) || 300)} /></Field>
          {(type === "MX" || type === "SRV") && (
            <Field label="Priority"><input className="input mono" type="number" value={priority} onChange={(e) => setPriority(Number(e.target.value) || 0)} /></Field>
          )}
          <label className="check"><input type="checkbox" checked={enabled} onChange={(e) => setEnabled(e.target.checked)} /> Enabled</label>
        </div>
        <div className="dialog-foot">
          <button className="btn" onClick={onClose}>Cancel</button>
          <button className="btn btn-primary" disabled={!content.trim()} onClick={() => onSave({ name, type, content: content.trim(), ttl, priority, enabled })}>Save</button>
        </div>
      </div>
    </div>
  )
}
