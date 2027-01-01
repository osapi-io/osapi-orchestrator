# ProcessList

List the processes of the host.

Lists each process with its user, state, CPU and memory, its command line and
when it started, through gohai, from /proc. A process that stops while the list
is read is not in it.

## Usage

```go
step := o.ProcessList("web-01", params)
```

## Parameters

| Parameter | Type                      | Description                                                   |
| --------- | ------------------------- | ------------------------------------------------------------- |
| `target`  | `string`                  | Target host: `_any`, `_all`, a hostname, or a label selector. |
| `params`  | `osapi.ProcessListParams` | Refer to `ProcessListParams` below.                           |

### ProcessListParams

| Field    | Type     | Description                                                                                                                                                                                     |
| -------- | -------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `NoWait` | `bool`   | NoWait is the no_wait of the query: do not wait for the host: answer 202 at once, with the job ID. osapi client job get reads the result. The target is one host. The zero value leaves it out. |
| `Match`  | `string` | Match is the match of the query: only the items whose name matches this pattern, such as nginx\*. The zero value leaves it out.                                                                 |
| `Limit`  | `int`    | Limit is the limit of the query: the most items for each host; 100 when it is not set. The zero value leaves it out.                                                                            |

## Result

Each host answers with one `osapi.ProcessEntry` row. A list answers with one row
for each item.

```go
var row osapi.ProcessEntry
err := report.Decode("list-process", &row)
```

| Field        | Type              | Description                                                                                                                                                                                                                                                                                                                                                          |
| ------------ | ----------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Command`    | `string`          | Its full command line.                                                                                                                                                                                                                                                                                                                                               |
| `CPUPercent` | `float64`         | Its CPU time as a percent of the time since it started.                                                                                                                                                                                                                                                                                                              |
| `Error`      | `string`          | Error message if the agent failed.                                                                                                                                                                                                                                                                                                                                   |
| `Hostname`   | `string`          | Hostname of the agent that produced this result.                                                                                                                                                                                                                                                                                                                     |
| `MemPercent` | `float64`         | Its resident memory as a percent of the host's memory.                                                                                                                                                                                                                                                                                                               |
| `MemRSS`     | `int64`           | Its resident memory in bytes.                                                                                                                                                                                                                                                                                                                                        |
| `Name`       | `string`          | The name of the process.                                                                                                                                                                                                                                                                                                                                             |
| `PID`        | `int`             | The process ID.                                                                                                                                                                                                                                                                                                                                                      |
| `StartTime`  | `string`          | When it started, in RFC 3339.                                                                                                                                                                                                                                                                                                                                        |
| `State`      | `string`          | Its state, such as running or sleep.                                                                                                                                                                                                                                                                                                                                 |
| `Status`     | `types.RowStatus` | What happened on the host. ok: it ran and succeeded. failed: it ran and did not succeed. skipped: the OS family of the host does not support it. not_found: a read found no item, which is not a failure. timeout: the host did not answer, so nobody knows if it ran. pending: a change that can cut the host off ran, and waits for the confirm of the controller. |
| `Truncated`  | `bool`            | True when the host had more items that match than the limit: give a match, or a larger limit.                                                                                                                                                                                                                                                                        |
| `User`       | `string`          | The user that runs it.                                                                                                                                                                                                                                                                                                                                               |

## Permissions

The token must have the `process:read` permission. The step sends
`GET /api/node/{hostname}/process`.

## Example

Refer to
[`examples/operations/process.go`](https://github.com/osapi-io/osapi-orchestrator/blob/main/examples/operations/process.go).
