# DNSGet

Get the DNS resolvers of an interface.

Reads the servers and the search domains of the interface: resolvectl, or nmcli
on a host with NetworkManager and no systemd-resolved, with resolv.conf on a
host that has no resolvers per interface, such as a container.

## Usage

```go
step := o.DNSGet("web-01", interfaceName)
```

## Parameters

| Parameter       | Type     | Description                                                   |
| --------------- | -------- | ------------------------------------------------------------- |
| `target`        | `string` | Target host: `_any`, `_all`, a hostname, or a label selector. |
| `interfaceName` | `string` | The name of the network interface.                            |

## Result

Each host answers with one `osapi.DnsEntry` row. A list answers with one row for
each item.

```go
var row osapi.DnsEntry
err := report.Decode("get-dns", &row)
```

| Field           | Type              | Description                                                                                                                                                                                                                                                                                                                                                          |
| --------------- | ----------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Error`         | `string`          | Error message if the agent failed.                                                                                                                                                                                                                                                                                                                                   |
| `Hostname`      | `string`          | Hostname of the agent that produced this result.                                                                                                                                                                                                                                                                                                                     |
| `SearchDomains` | `[]string`        | The search domains.                                                                                                                                                                                                                                                                                                                                                  |
| `Servers`       | `[]string`        | The DNS servers.                                                                                                                                                                                                                                                                                                                                                     |
| `Status`        | `types.RowStatus` | What happened on the host. ok: it ran and succeeded. failed: it ran and did not succeed. skipped: the OS family of the host does not support it. not_found: a read found no item, which is not a failure. timeout: the host did not answer, so nobody knows if it ran. pending: a change that can cut the host off ran, and waits for the confirm of the controller. |
| `Warnings`      | `[]string`        | The parts of the read that failed, when the host was read in part.                                                                                                                                                                                                                                                                                                   |

## Permissions

The token must have the `dns:read` permission. The step sends
`GET /api/node/{hostname}/dns/{interface_name}`.

## Example

Refer to
[`examples/operations/dns-update.go`](https://github.com/osapi-io/osapi-orchestrator/blob/main/examples/operations/dns-update.go).
