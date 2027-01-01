# DNSDelete

Drop the DNS resolvers osapi set on an interface.

Removes the interface's netplan file and applies what is left. On the families
with NetworkManager, drops the resolvers from the profile of osapi of the
interface, and removes the profile when it has no other part. An interface osapi
set nothing on does not change.

## Usage

```go
step := o.DNSDelete("web-01", osapi.DNSDeleteInput{InterfaceName: "eth0"})
```

## Parameters

| Parameter | Type                   | Description                                                   |
| --------- | ---------------------- | ------------------------------------------------------------- |
| `target`  | `string`               | Target host: `_any`, `_all`, a hostname, or a label selector. |
| `input`   | `osapi.DNSDeleteInput` | Refer to `DNSDeleteInput` below.                              |

### DNSDeleteInput

| Field           | Type     | Description                                                                                                                            |
| --------------- | -------- | -------------------------------------------------------------------------------------------------------------------------------------- |
| `InterfaceName` | `string` | The interface_name of the path: the interface, such as eth0, or a fact such as @fact.interface.primary. It names the item in the path. |
| `RescueAfter`   | `string` | How long the change stays pending before the rescue rolls it back, from 15s to 10m, such as 2m; agent.pending.rescue_after when empty. |

## Result

Each host answers with one `osapi.DnsResult` row. A list answers with one row
for each item.

```go
var row osapi.DnsResult
err := report.Decode("delete-dns", &row)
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
`DELETE /api/node/{hostname}/dns/{interface_name}`.

## Example

Refer to
[`examples/operations/dns-update.go`](https://github.com/osapi-io/osapi-orchestrator/blob/main/examples/operations/dns-update.go).
