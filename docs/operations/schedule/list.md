# ScheduleList

List the schedules that osapi deployed.

Lists each timer unit, such as /etc/systemd/system/osapi-backup.timer, that a
schedule deployed, with its object, its calendar and its user. A unit that osapi
did not deploy, or that the service behavior deployed, is not listed.

## Usage

```go
step := o.ScheduleList("web-01", params)
```

## Parameters

| Parameter | Type                       | Description                                                   |
| --------- | -------------------------- | ------------------------------------------------------------- |
| `target`  | `string`                   | Target host: `_any`, `_all`, a hostname, or a label selector. |
| `params`  | `osapi.ScheduleListParams` | Refer to `ScheduleListParams` below.                          |

### ScheduleListParams

| Field    | Type     | Description                                                                                                                                                                                     |
| -------- | -------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `NoWait` | `bool`   | NoWait is the no_wait of the query: do not wait for the host: answer 202 at once, with the job ID. osapi client job get reads the result. The target is one host. The zero value leaves it out. |
| `Match`  | `string` | Match is the match of the query: only the items whose name matches this pattern, such as nginx\*. The zero value leaves it out.                                                                 |
| `Limit`  | `int`    | Limit is the limit of the query: the most items for each host; 100 when it is not set. The zero value leaves it out.                                                                            |

## Result

Each host answers with one `osapi.ScheduleEntry` row. A list answers with one
row for each item.

```go
var row osapi.ScheduleEntry
err := report.Decode("list-schedule", &row)
```

| Field       | Type              | Description                                                                                                                                                                                                                                                                                                                                                          |
| ----------- | ----------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Error`     | `string`          | Error message if the agent failed.                                                                                                                                                                                                                                                                                                                                   |
| `Hostname`  | `string`          | Hostname of the agent that produced this result.                                                                                                                                                                                                                                                                                                                     |
| `Limits`    | `types.Limits`    | Limits is the property limits.                                                                                                                                                                                                                                                                                                                                       |
| `Name`      | `string`          | The schedule.                                                                                                                                                                                                                                                                                                                                                        |
| `Object`    | `string`          | The object of its command.                                                                                                                                                                                                                                                                                                                                           |
| `Schedule`  | `string`          | Its calendar, as systemd OnCalendar= takes it.                                                                                                                                                                                                                                                                                                                       |
| `Status`    | `types.RowStatus` | What happened on the host. ok: it ran and succeeded. failed: it ran and did not succeed. skipped: the OS family of the host does not support it. not_found: a read found no item, which is not a failure. timeout: the host did not answer, so nobody knows if it ran. pending: a change that can cut the host off ran, and waits for the confirm of the controller. |
| `Truncated` | `bool`            | True when the host had more items that match than the limit: give a match, or a larger limit.                                                                                                                                                                                                                                                                        |
| `User`      | `string`          | The user its command runs as.                                                                                                                                                                                                                                                                                                                                        |

## Permissions

The token must have the `schedule:read` permission. The step sends
`GET /api/node/{hostname}/schedule`.

## Example

Refer to
[`examples/operations/schedule.go`](https://github.com/osapi-io/osapi-orchestrator/blob/main/examples/operations/schedule.go).
