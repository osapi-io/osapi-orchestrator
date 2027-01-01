# ScheduleCreate

Deploy a schedule.

Gets the object from the object store: one command line. Checks the calendar
with systemd-analyze calendar. Writes /etc/systemd/system/osapi-backup.service
for backup, a oneshot unit that runs the command as the user (root when none is
given), and osapi-backup.timer, which starts it at the times of the calendar,
and at the next boot for a time that the host missed. Then it enables and starts
the timer. The first word of the command is an absolute path, and systemd runs
the command with no shell: a command that needs one starts with /bin/sh -c. Each
% and $ is written twice, so systemd runs the characters. A ; word, a \\ and a
quote with no end are refused, by the controller for a raw object and by the
host for a template. An object of content type template, or content_type
template, is rendered with the agent's facts and the vars. A unit that has the
content does not change. A unit that osapi did not deploy, or that the service
behavior deployed, is refused. A schedule runs as its user, root included, so
only admin can deploy one.

## Usage

```go
step := o.ScheduleCreate("web-01", input)
```

## Parameters

| Parameter | Type                        | Description                                                   |
| --------- | --------------------------- | ------------------------------------------------------------- |
| `target`  | `string`                    | Target host: `_any`, `_all`, a hostname, or a label selector. |
| `input`   | `osapi.ScheduleCreateInput` | Refer to `ScheduleCreateInput` below.                         |

### ScheduleCreateInput

| Field         | Type                | Description                                                                                                                                                                         |
| ------------- | ------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `ContentType` | `types.ContentType` | ContentType is how a deploy treats a file: raw writes its bytes as they are; template renders it with Go text/template and the agent's facts.                                       |
| `Limits`      | `types.Limits`      | Limits is the property limits.                                                                                                                                                      |
| `Name`        | `string`            | The schedule, and the name of its units, such as backup for osapi-backup.timer.                                                                                                     |
| `Object`      | `string`            | The object that holds the command, from osapi client file upload. The object exists, and a raw one is one command line that starts with an absolute path, with no \\ and no ; word. |
| `Schedule`    | `string`            | A calendar of systemd OnCalendar=, such as *-*-\* 02:00:00, Mon..Fri 08:00 or daily.                                                                                                |
| `User`        | `string`            | The user the command runs as; root when empty.                                                                                                                                      |
| `Vars`        | `map[string]string` | The vars of a template, as key=value; a key or a value has no line breaks.                                                                                                          |

## Result

Each host answers with one `osapi.ScheduleResult` row. A list answers with one
row for each item.

```go
var row osapi.ScheduleResult
err := report.Decode("create-schedule", &row)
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
`POST /api/node/{hostname}/schedule`.

## Example

Refer to
[`examples/operations/schedule.go`](https://github.com/osapi-io/osapi-orchestrator/blob/main/examples/operations/schedule.go).
