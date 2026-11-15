export type NameserverSet = {
  id: string
  name: string
  primary_ns: string
  secondary_ns: string
  primary_ipv4: string
  primary_ipv6: string
  secondary_ipv4: string
  secondary_ipv6: string
  soa_mbox: string
  default_ttl: number
  enabled: boolean
  created_at: string
  updated_at: string
}

export type Domain = {
  id: string
  name: string
  nameserver_set_id: string
  status: string
  notes: string
  record_count?: number
  created_at: string
  updated_at: string
}

export type DnsRecord = {
  id: string
  domain_id: string
  name: string
  type: string
  content: string
  ttl: number
  priority: number
  enabled: boolean
  created_at: string
  updated_at: string
}

export type DnsStatus = {
  enabled: boolean
  unit_active: boolean
  unit: string
  root: string
  binary: string
  binary_found: boolean
  listening_hint: string
  apply_error?: string
  domain_count: number
  record_count: number
  note?: string
}

export const RECORD_TYPES = ["A", "AAAA", "CNAME", "MX", "TXT", "NS", "SRV", "CAA"] as const
