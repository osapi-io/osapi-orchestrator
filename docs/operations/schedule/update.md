# ScheduleUpdate

Deploy a schedule that osapi deployed again.

Writes the units of the schedule again, with the fields that the request gives
and the schedule's own for the rest, and restarts the timer when a unit changed,
so the timer uses the new calendar. A unit that has the content does not change.
A schedule that osapi did not deploy is not found.

## Usage

```go
step := o.ScheduleUpdate("web-01", input)
```

## Parameters

| Parameter | Type                        | Description                                                   |
| --------- | --------------------------- | ------------------------------------------------------------- |
| `target`  | `string`                    | Target host: `_any`, `_all`, a hostname, or a label selector. |
| `input`   | `osapi.ScheduleUpdateInput` | Refer to `ScheduleUpdateInput` below.                         |

### ScheduleUpdateInput

| Field         | Type                | Description                                                                                                                                                                 |
| ------------- | ------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Name`        | `string`            | The name of the path: the schedule, such as backup. It names the item in the path.                                                                                          |
| `ContentType` | `types.ContentType` | ContentType is how a deploy treats a file: raw writes its bytes as they are; template renders it with Go text/template and the agent's facts.                               |
| `Limits`      | `types.Limits`      | Limits is the property limits.                                                                                                                                              |
| `Object`      | `string`            | The object of the command; the schedule's own when empty. The object exists, and a raw one is one command line that starts with an absolute path, with no \\ and no ; word. |
| `Schedule`    | `string`            | A new calendar; the schedule's own when empty.                                                                                                                              |
| `User`        | `string`            | The user the command runs as; the schedule's own when empty.                                                                                                                |
| `Vars`        | `map[string]string` | The vars of a template, as key=value; a key or a value has no line breaks.                                                                                                  |

## Result

Each host answers with one `osapi.ScheduleResult` row. A list answers with one
row for each item.

```go
var row osapi.ScheduleResult
err := report.Decode("update-schedule", &row)
```

| Field      | Type              | Description                                                                                                                                                                                                                                                                                                                                                          |
| ---------- | ----------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Changed`  | `bool`            | Whether the host changed.                                                                                                                                                                                                                                                                                                                                            |
| `Error`    | `string`          | Error message if the agent failed.                                                                                                                                                                                                                                                                                                                                   |
| `Hostname` | `string`          | Hostname of the agent that produced this result.                                                                                                                                                                                                                                                                                                                     |
| `Limits`   | `types.Limits`    | Limits is the property limits.                                                                                                                                                                                                                                                                                                                                       |
| `Name`     | `string`          | The schedule.                                                                                                                                                                                                                                                                                                                                                        |
| `Status`   | `types.RowStatus` | What happened on the host. ok: it ran and succeeded. failed: it ran and did not succeed. skipped: the OS family of the host does not support it. not_found: a read found no item, which is not a failure. timeout: the host did not answer, so nobody knows if it ran. pending: a change that can cut the host off ran, and waits for the confirm of the controller. |

## Permissions

The token must have the `schedule:write` permission. The step sends
`PUT /api/node/{hostname}/schedule/{name}`.

## Example

Refer to
[`examples/operations/schedule.go`](https://github.com/osapi-io/osapi-orchestrator/blob/main/examples/operations/schedule.go).
