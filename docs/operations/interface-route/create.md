# InterfaceRouteCreate

Add a static route to an interface.

Adds the route to the interface's netplan file, such as
/etc/netplan/osapi-osapi0-routes.yaml for osapi0, under a netplan definition
that is the interface's own, and applies it. A route osapi already has, the
same, does not change; one to the same destination by another gateway or metric
is refused: update changes it. A default route is refused: the interface
behavior sets the gateway. A gateway that is in no network of the interface is
refused, because the host adds no route through it: give the interface an
address in that network first. An interface the host does not have is not found.
An interface that a match defines, such as cloud-init's all for en\*, is
refused, because the route would go on each interface the match takes. On the
families with NetworkManager, the route goes in the profile of osapi of the
interface, such as osapi-osapi0 in
/etc/NetworkManager/system-connections/osapi-osapi0.nmconnection for osapi0, as
an item of ipv4.routes or ipv6.routes. In a container it reports skipped.

## Usage

```go
step := o.InterfaceRouteCreate("web-01", input)
```

## Parameters

| Parameter | Type                              | Description                                                   |
| --------- | --------------------------------- | ------------------------------------------------------------- |
| `target`  | `string`                          | Target host: `_any`, `_all`, a hostname, or a label selector. |
| `input`   | `osapi.InterfaceRouteCreateInput` | Refer to `InterfaceRouteCreateInput` below.                   |

### InterfaceRouteCreateInput

| Field         | Type     | Description                                                                                                                            |
| ------------- | -------- | -------------------------------------------------------------------------------------------------------------------------------------- |
| `Name`        | `string` | The name of the path: the interface, such as eth0, or a fact such as @fact.interface.primary. It names the item in the path.           |
| `Destination` | `string` | Where the route goes, in CIDR notation, such as 203.0.113.0/24; not a default route. A network that is not a default route.            |
| `Metric`      | `int`    | The metric, from 0 to 4294967295; none when it is 0.                                                                                   |
| `RescueAfter` | `string` | How long the change stays pending before the rescue rolls it back, from 15s to 10m, such as 2m; agent.pending.rescue_after when empty. |
| `Via`         | `string` | The gateway, an address of the destination's family, such as 192.0.2.1.                                                                |

## Result

Each host answers with one `osapi.InterfaceRouteResult` row. A list answers with
one row for each item.

```go
var row osapi.InterfaceRouteResult
err := report.Decode("create-interface-route", &row)
```

| Field         | Type              | Description                                                                                                                                                                                                                                                                                                                                                          |
| ------------- | ----------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Changed`     | `bool`            | Whether the host changed.                                                                                                                                                                                                                                                                                                                                            |
| `Destination` | `string`          | The destination of the route.                                                                                                                                                                                                                                                                                                                                        |
| `Error`       | `string`          | Error message if the agent failed.                                                                                                                                                                                                                                                                                                                                   |
| `Hostname`    | `string`          | Hostname of the agent that produced this result.                                                                                                                                                                                                                                                                                                                     |
| `Status`      | `types.RowStatus` | What happened on the host. ok: it ran and succeeded. failed: it ran and did not succeed. skipped: the OS family of the host does not support it. not_found: a read found no item, which is not a failure. timeout: the host did not answer, so nobody knows if it ran. pending: a change that can cut the host off ran, and waits for the confirm of the controller. |

## Permissions

The token must have the `interface:write` permission. The step sends
`POST /api/node/{hostname}/interface/{name}/route`.

## Example

Refer to
[`examples/operations/route.go`](https://github.com/osapi-io/osapi-orchestrator/blob/main/examples/operations/route.go).
