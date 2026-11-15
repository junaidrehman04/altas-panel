# Domains & authoritative DNS

Altas stores domains, DNS records, and custom nameserver profiles in SQLite. When an admin enables authoritative DNS, the panel exports RFC1035 zone files and a CoreDNS `Corefile` under `ALTAS_DNS_ROOT`, then reloads the `altas-dns` systemd unit.

## Source of truth

| Table | Role |
| --- | --- |
| `dns_nameserver_sets` | NS1/NS2 hostnames, glue IPs, SOA mailbox, default TTL |
| `domains` | Zone apex FQDNs linked to a nameserver set |
| `dns_records` | A, AAAA, CNAME, MX, TXT, NS, SRV, CAA |

Mutations are admin-only. Any signed-in user can read.

## Live engine

- Binary: CoreDNS (`ALTAS_DNS_BIN`, default `/usr/local/lib/altas/coredns`)
- Unit: `altas-dns` (shipped disabled by the installer)
- Capabilities: `CAP_NET_BIND_SERVICE` for UDP/TCP 53
- Apply path: DB → atomic zone/`Corefile` write via path jail → `systemctl reload` (or start)

Compose and source-dev installs can manage zones in SQLite. Live `:53` stays unavailable until a host install provides CoreDNS and the unit.

## Security

- Zone paths stay inside `ALTAS_DNS_ROOT` (`security.OpenJail`)
- Record validation rejects control characters and unsafe names
- `systemctl` is allowlisted; shell wrappers are refused
- Installer sudoers/polkit allow the `altas` user to manage only `altas-panel` and `altas-dns`

## Operator flow

1. Configure NS1/NS2 + glue under **Domains → Nameservers**
2. Add domains (seeds NS and optional apex A)
3. Edit DNS records
4. Place CoreDNS at `ALTAS_DNS_BIN`, open firewall UDP/TCP 53
5. Enable DNS in the panel
6. At the registrar, point the domain at the custom nameservers
