# GroupDelete

Remove a group.

Removes the group with groupdel, in a privileged step that runs as root. A group
that gives root to its members is refused, and the step refuses a group with the
ID 0. A group that the host does not have does not change and reports changed:
false.

## Usage

```go
step := o.GroupDelete("web-01", name)
```

## Parameters

| Parameter | Type     | Description                                                   |
| --------- | -------- | ------------------------------------------------------------- |
| `target`  | `string` | Target host: `_any`, `_all`, a hostname, or a label selector. |
| `name`    | `string` | The name of the item.                                         |

## Result

Each host answers with one `osapi.GroupResult` row. A list answers with one row
for each item.

```go
var row osapi.GroupResult
err := report.Decode("delete-group", &row)
```

| Field      | Type              | Description                                                                                                                                                                                                                                                                                                                                                          |
| ---------- | ----------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Changed`  | `bool`            | Whether the host changed.                                                                                                                                                                                                                                                                                                                                            |
| `Error`    | `string`          | Error message if the agent failed.                                                                                                                                                                                                                                                                                                                                   |
| `Hostname` | `string`          | Hostname of the agent that produced this result.                                                                                                                                                                                                                                                                                                                     |
| `Name`     | `string`          | The group.                                                                                                                                                                                                                                                                                                                                                           |
| `Status`   | `types.RowStatus` | What happened on the host. ok: it ran and succeeded. failed: it ran and did not succeed. skipped: the OS family of the host does not support it. not_found: a read found no item, which is not a failure. timeout: the host did not answer, so nobody knows if it ran. pending: a change that can cut the host off ran, and waits for the confirm of the controller. |

## Permissions

The token must have the `group:write` permission. The step sends
`DELETE /api/node/{hostname}/group/{name}`.

## Example

Refer to
[`examples/operations/group.go`](https://github.com/osapi-io/osapi-orchestrator/blob/main/examples/operations/group.go).
