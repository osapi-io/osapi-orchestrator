# InterfaceRouteList

List the routes of an interface.

Reads the routes of the main table that go out of the interface, with ip route.
proto says where a route came from, such as dhcp, kernel or static. An interface
with no routes has none; one the host does not have is not found.

## Usage

```go
step := o.InterfaceRouteList("web-01", name, params)
```

## Parameters

| Parameter | Type                             | Description                                                   |
| --------- | -------------------------------- | ------------------------------------------------------------- |
| `target`  | `string`                         | Target host: `_any`, `_all`, a hostname, or a label selector. |
| `name`    | `string`                         | The name of the item.                                         |
| `params`  | `osapi.InterfaceRouteListParams` | Refer to `InterfaceRouteListParams` below.                    |

### InterfaceRouteListParams

| Field    | Type   | Description                                                                                                                                                                                     |
| -------- | ------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `NoWait` | `bool` | NoWait is the no_wait of the query: do not wait for the host: answer 202 at once, with the job ID. osapi client job get reads the result. The target is one host. The zero value leaves it out. |
| `Limit`  | `int`  | Limit is the limit of the query: the most items for each host; 100 when it is not set. The zero value leaves it out.                                                                            |

## Result

Each host answers with one `osapi.InterfaceRouteEntry` row. A list answers with
one row for each item.

```go
var row osapi.InterfaceRouteEntry
err := report.Decode("list-interface-route", &row)
```

| Field         | Type              | Description                                                                                                                                                                                                                                                                                                                                                          |
| ------------- | ----------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Destination` | `string`          | The destination in CIDR notation, or default.                                                                                                                                                                                                                                                                                                                        |
| `Error`       | `string`          | Error message if the agent failed.                                                                                                                                                                                                                                                                                                                                   |
| `Family`      | `string`          | inet or inet6.                                                                                                                                                                                                                                                                                                                                                       |
| `Gateway`     | `string`          | The gateway; empty for a route on the link.                                                                                                                                                                                                                                                                                                                          |
| `Hostname`    | `string`          | Hostname of the agent that produced this result.                                                                                                                                                                                                                                                                                                                     |
| `Interface`   | `string`          | The interface the route goes out of.                                                                                                                                                                                                                                                                                                                                 |
| `Metric`      | `int`             | The metric; 0 when the kernel gives none.                                                                                                                                                                                                                                                                                                                            |
| `Proto`       | `string`          | Where the route came from, such as kernel, dhcp or static.                                                                                                                                                                                                                                                                                                           |
| `Scope`       | `string`          | The scope, such as link; empty for a global route.                                                                                                                                                                                                                                                                                                                   |
| `Status`      | `types.RowStatus` | What happened on the host. ok: it ran and succeeded. failed: it ran and did not succeed. skipped: the OS family of the host does not support it. not_found: a read found no item, which is not a failure. timeout: the host did not answer, so nobody knows if it ran. pending: a change that can cut the host off ran, and waits for the confirm of the controller. |
| `Truncated`   | `bool`            | True when the host had more items that match than the limit: give a match, or a larger limit.                                                                                                                                                                                                                                                                        |
| `Warnings`    | `[]string`        | The parts of the read that failed, when the host was read in part.                                                                                                                                                                                                                                                                                                   |

## Permissions

The token must have the `interface:read` permission. The step sends
`GET /api/node/{hostname}/interface/{name}/route`.

## Example

Refer to
[`examples/operations/route.go`](https://github.com/osapi-io/osapi-orchestrator/blob/main/examples/operations/route.go).
