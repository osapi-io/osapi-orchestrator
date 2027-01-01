# ServiceList

List the services of the host.

Lists each service of the host, with its state, whether it starts at boot and
its description, through gohai. A service that systemd has not loaded, such as
one that is stopped and disabled, has the state dead. A service that osapi
deployed shows by the name it was deployed with, not its unit's osapi- name, and
is managed.

## Usage

```go
step := o.ServiceList("web-01", params)
```

## Parameters

| Parameter | Type                      | Description                                                   |
| --------- | ------------------------- | ------------------------------------------------------------- |
| `target`  | `string`                  | Target host: `_any`, `_all`, a hostname, or a label selector. |
| `params`  | `osapi.ServiceListParams` | Refer to `ServiceListParams` below.                           |

### ServiceListParams

| Field    | Type     | Description                                                                                                                                                                                     |
| -------- | -------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `NoWait` | `bool`   | NoWait is the no_wait of the query: do not wait for the host: answer 202 at once, with the job ID. osapi client job get reads the result. The target is one host. The zero value leaves it out. |
| `Match`  | `string` | Match is the match of the query: only the items whose name matches this pattern, such as nginx\*. The zero value leaves it out.                                                                 |
| `Limit`  | `int`    | Limit is the limit of the query: the most items for each host; 100 when it is not set. The zero value leaves it out.                                                                            |

## Result

Each host answers with one `osapi.ServiceEntry` row. A list answers with one row
for each item.

```go
var row osapi.ServiceEntry
err := report.Decode("list-service", &row)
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
`GET /api/node/{hostname}/service`.

## Example

Refer to
[`examples/operations/service.go`](https://github.com/osapi-io/osapi-orchestrator/blob/main/examples/operations/service.go).
