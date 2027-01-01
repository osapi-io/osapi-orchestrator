# InterfaceList

List the network interfaces of the host.

Reads each interface but the loopback, in the order of its index: /sys/class/net
and ip. dhcp4 is true when a route of the interface has proto dhcp, and primary
when it has the default route.

## Usage

```go
step := o.InterfaceList("web-01", params)
```

## Parameters

| Parameter | Type                        | Description                                                   |
| --------- | --------------------------- | ------------------------------------------------------------- |
| `target`  | `string`                    | Target host: `_any`, `_all`, a hostname, or a label selector. |
| `params`  | `osapi.InterfaceListParams` | Refer to `InterfaceListParams` below.                         |

### InterfaceListParams

| Field    | Type     | Description                                                                                                                                                                                     |
| -------- | -------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `NoWait` | `bool`   | NoWait is the no_wait of the query: do not wait for the host: answer 202 at once, with the job ID. osapi client job get reads the result. The target is one host. The zero value leaves it out. |
| `Match`  | `string` | Match is the match of the query: only the items whose name matches this pattern, such as nginx\*. The zero value leaves it out.                                                                 |
| `Limit`  | `int`    | Limit is the limit of the query: the most items for each host; 100 when it is not set. The zero value leaves it out.                                                                            |

## Result

Each host answers with one `osapi.InterfaceEntry` row. A list answers with one
row for each item.

```go
var row osapi.InterfaceEntry
err := report.Decode("list-interface", &row)
```

| Field       | Type              | Description                                                                                                                                                                                                                                                                                                                                                          |
| ----------- | ----------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Addresses` | `[]string`        | Each of its addresses, in CIDR notation.                                                                                                                                                                                                                                                                                                                             |
| `DHCP4`     | `bool`            | Whether DHCP gave it an IPv4 address: a route of it has proto dhcp.                                                                                                                                                                                                                                                                                                  |
| `Error`     | `string`          | Error message if the agent failed.                                                                                                                                                                                                                                                                                                                                   |
| `Hostname`  | `string`          | Hostname of the agent that produced this result.                                                                                                                                                                                                                                                                                                                     |
| `IPv4`      | `string`          | Its first IPv4 address that is not link-local.                                                                                                                                                                                                                                                                                                                       |
| `IPv6`      | `string`          | Its first IPv6 address that is not link-local.                                                                                                                                                                                                                                                                                                                       |
| `MAC`       | `string`          | Its MAC address; empty for one without, such as lo.                                                                                                                                                                                                                                                                                                                  |
| `MTU`       | `int`             | Its MTU.                                                                                                                                                                                                                                                                                                                                                             |
| `Name`      | `string`          | The interface.                                                                                                                                                                                                                                                                                                                                                       |
| `Primary`   | `bool`            | Whether it has the default route.                                                                                                                                                                                                                                                                                                                                    |
| `State`     | `string`          | up or down.                                                                                                                                                                                                                                                                                                                                                          |
| `Status`    | `types.RowStatus` | What happened on the host. ok: it ran and succeeded. failed: it ran and did not succeed. skipped: the OS family of the host does not support it. not_found: a read found no item, which is not a failure. timeout: the host did not answer, so nobody knows if it ran. pending: a change that can cut the host off ran, and waits for the confirm of the controller. |
| `Truncated` | `bool`            | True when the host had more items that match than the limit: give a match, or a larger limit.                                                                                                                                                                                                                                                                        |
| `Warnings`  | `[]string`        | The parts of the read that failed, when the host was read in part.                                                                                                                                                                                                                                                                                                   |

## Permissions

The token must have the `interface:read` permission. The step sends
`GET /api/node/{hostname}/interface`.

## Example

Refer to
[`examples/operations/interface.go`](https://github.com/osapi-io/osapi-orchestrator/blob/main/examples/operations/interface.go).
