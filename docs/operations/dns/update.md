# DNSUpdate

Set the DNS resolvers of an interface.

Writes a netplan file of the interface's own, such as
/etc/netplan/osapi-dns-eth0.yaml for eth0, under the netplan definition that
matches the interface, and applies it. A definition that matches several
interfaces, such as cloud-init's all for en\*, gives each of them the resolvers.
An empty list writes nothing for that list, so the interface keeps what DHCP
gives it. override_dhcp drops the servers and domains DHCP gives, and then an
empty list keeps the interface's current ones in the file; an interface with no
resolvers yet starts from none. On the families with NetworkManager, the
resolvers go in the profile of osapi of the interface, such as osapi-eth0 in
/etc/NetworkManager/system-connections/osapi-eth0.nmconnection for eth0, as
ipv4.dns, ipv6.dns and ipv4.dns-search, and override_dhcp sets ignore-auto-dns.
NetworkManager takes no DNS of a family that the profile does not configure: a
server of that family is refused, and the search domains go on IPv6 when IPv4
has no config. In a container it reports skipped.

## Usage

```go
step := o.DNSUpdate("web-01", input)
```

## Parameters

| Parameter | Type                   | Description                                                   |
| --------- | ---------------------- | ------------------------------------------------------------- |
| `target`  | `string`               | Target host: `_any`, `_all`, a hostname, or a label selector. |
| `input`   | `osapi.DNSUpdateInput` | Refer to `DNSUpdateInput` below.                              |

### DNSUpdateInput

| Field           | Type       | Description                                                                                                                            |
| --------------- | ---------- | -------------------------------------------------------------------------------------------------------------------------------------- |
| `InterfaceName` | `string`   | The interface_name of the path: the interface, such as eth0, or a fact such as @fact.interface.primary. It names the item in the path. |
| `OverrideDHCP`  | `bool`     | Use only these servers: drop the ones DHCP gives.                                                                                      |
| `RescueAfter`   | `string`   | How long the change stays pending before the rescue rolls it back, from 15s to 10m, such as 2m; agent.pending.rescue_after when empty. |
| `SearchDomains` | `[]string` | The search domains; the interface's own when absent.                                                                                   |
| `Servers`       | `[]string` | The DNS servers, IPv4 or IPv6; the interface's own when absent.                                                                        |

## Result

Each host answers with one `osapi.DnsResult` row. A list answers with one row
for each item.

```go
var row osapi.DnsResult
err := report.Decode("update-dns", &row)
```

| Field           | Type              | Description                                                                                                                                                                                                                                                                                                                                                          |
| --------------- | ----------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Changed`       | `bool`            | Whether the host changed.                                                                                                                                                                                                                                                                                                                                            |
| `Error`         | `string`          | Error message if the agent failed.                                                                                                                                                                                                                                                                                                                                   |
| `Hostname`      | `string`          | Hostname of the agent that produced this result.                                                                                                                                                                                                                                                                                                                     |
| `InterfaceName` | `string`          | The interface.                                                                                                                                                                                                                                                                                                                                                       |
| `Status`        | `types.RowStatus` | What happened on the host. ok: it ran and succeeded. failed: it ran and did not succeed. skipped: the OS family of the host does not support it. not_found: a read found no item, which is not a failure. timeout: the host did not answer, so nobody knows if it ran. pending: a change that can cut the host off ran, and waits for the confirm of the controller. |

## Permissions

The token must have the `dns:write` permission. The step sends
`PUT /api/node/{hostname}/dns/{interface_name}`.

## Example

Refer to
[`examples/operations/dns-update.go`](https://github.com/osapi-io/osapi-orchestrator/blob/main/examples/operations/dns-update.go).
