# ServiceGet

Get one service.

Reads one service from the same list, by its name with .service or without it,
or a socket unit by its name with .socket. A service that osapi deployed reads
by the name it was deployed with, such as app, as its writes take it, or by its
unit's name, osapi-app. A service that systemd has not loaded is in the list
too, with the state dead and its description. A service that the host does not
have is not found.

## Usage

```go
step := o.ServiceGet("web-01", name)
```

## Parameters

| Parameter | Type     | Description                                                   |
| --------- | -------- | ------------------------------------------------------------- |
| `target`  | `string` | Target host: `_any`, `_all`, a hostname, or a label selector. |
| `name`    | `string` | The name of the item.                                         |

## Result

Each host answers with one `osapi.ServiceEntry` row. A list answers with one row
for each item.

```go
var row osapi.ServiceEntry
err := report.Decode("get-service", &row)
```

| Field         | Type              | Description                                                                                                                                                                                                                                                                                                                                                          |
| ------------- | ----------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Behavior`    | `string`          | The behavior that deployed it: service, or a behavior that deploys units through service, such as schedule.                                                                                                                                                                                                                                                          |
| `Description` | `string`          | The Description= of its unit.                                                                                                                                                                                                                                                                                                                                        |
| `Enabled`     | `bool`            | Whether it starts at boot: the state of its unit file.                                                                                                                                                                                                                                                                                                               |
| `Error`       | `string`          | Error message if the agent failed.                                                                                                                                                                                                                                                                                                                                   |
| `Hostname`    | `string`          | Hostname of the agent that produced this result.                                                                                                                                                                                                                                                                                                                     |
| `Kind`        | `string`          | The type of the unit: service, socket for a unit that systemd starts when a client connects, or timer for a unit that starts its service at the times of a calendar.                                                                                                                                                                                                 |
| `Limits`      | `types.Limits`    | Limits is the property limits.                                                                                                                                                                                                                                                                                                                                       |
| `Managed`     | `bool`            | Whether service deployed it, so its writes and actions act on it.                                                                                                                                                                                                                                                                                                    |
| `Name`        | `string`          | The service, without .service or .socket.                                                                                                                                                                                                                                                                                                                            |
| `State`       | `string`          | What systemd says it does now, such as running, exited or dead.                                                                                                                                                                                                                                                                                                      |
| `Status`      | `types.RowStatus` | What happened on the host. ok: it ran and succeeded. failed: it ran and did not succeed. skipped: the OS family of the host does not support it. not_found: a read found no item, which is not a failure. timeout: the host did not answer, so nobody knows if it ran. pending: a change that can cut the host off ran, and waits for the confirm of the controller. |
| `Truncated`   | `bool`            | True when the host had more items that match than the limit: give a match, or a larger limit.                                                                                                                                                                                                                                                                        |

## Permissions

The token must have the `service:read` permission. The step sends
`GET /api/node/{hostname}/service/{name}`.

## Example

Refer to
[`examples/operations/service.go`](https://github.com/osapi-io/osapi-orchestrator/blob/main/examples/operations/service.go).
