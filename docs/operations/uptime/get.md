# UptimeGet

Get the uptime of the host.

Reads how long the host has run since it booted, from /proc/uptime. The uptime
is in days, hours and minutes, and in seconds. A read in part, such as a boot
time that the agent cannot read, keeps the uptime and gives the parts that
failed as warnings.

## Usage

```go
step := o.UptimeGet("web-01")
```

## Parameters

| Parameter | Type     | Description                                                   |
| --------- | -------- | ------------------------------------------------------------- |
| `target`  | `string` | Target host: `_any`, `_all`, a hostname, or a label selector. |

## Result

Each host answers with one `osapi.UptimeEntry` row. A list answers with one row
for each item.

```go
var row osapi.UptimeEntry
err := report.Decode("get-uptime", &row)
```

| Field      | Type              | Description                                                                                                                                                                                                                                                                                                                                                          |
| ---------- | ----------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Error`    | `string`          | Error message if the agent failed.                                                                                                                                                                                                                                                                                                                                   |
| `Hostname` | `string`          | Hostname of the agent that produced this result.                                                                                                                                                                                                                                                                                                                     |
| `Seconds`  | `int`             | How long the host has run, in seconds.                                                                                                                                                                                                                                                                                                                               |
| `Status`   | `types.RowStatus` | What happened on the host. ok: it ran and succeeded. failed: it ran and did not succeed. skipped: the OS family of the host does not support it. not_found: a read found no item, which is not a failure. timeout: the host did not answer, so nobody knows if it ran. pending: a change that can cut the host off ran, and waits for the confirm of the controller. |
| `Uptime`   | `string`          | How long the host has run, in days, hours and minutes.                                                                                                                                                                                                                                                                                                               |
| `Warnings` | `[]string`        | The parts of the read that failed, when the host was read in part.                                                                                                                                                                                                                                                                                                   |

## Permissions

The token must have the `uptime:read` permission. The step sends
`GET /api/node/{hostname}/uptime`.

## Example

Refer to
[`examples/features/parallel.go`](https://github.com/osapi-io/osapi-orchestrator/blob/main/examples/features/parallel.go).
