# GroupList

List the groups of the host.

Lists each group with its ID and its members, by name, from /etc/group through
gohai, on every platform. The members are the users that /etc/group names; a
user whose primary group it is is not listed again. A read in part, such as of a
file that the agent cannot read, keeps each group that it read and gives each
the parts that failed as warnings; a read with no group fails.

## Usage

```go
step := o.GroupList("web-01", params)
```

## Parameters

| Parameter | Type                    | Description                                                   |
| --------- | ----------------------- | ------------------------------------------------------------- |
| `target`  | `string`                | Target host: `_any`, `_all`, a hostname, or a label selector. |
| `params`  | `osapi.GroupListParams` | Refer to `GroupListParams` below.                             |

### GroupListParams

| Field    | Type     | Description                                                                                                                                                                                     |
| -------- | -------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `NoWait` | `bool`   | NoWait is the no_wait of the query: do not wait for the host: answer 202 at once, with the job ID. osapi client job get reads the result. The target is one host. The zero value leaves it out. |
| `Match`  | `string` | Match is the match of the query: only the items whose name matches this pattern, such as nginx\*. The zero value leaves it out.                                                                 |
| `Limit`  | `int`    | Limit is the limit of the query: the most items for each host; 100 when it is not set. The zero value leaves it out.                                                                            |

## Result

Each host answers with one `osapi.GroupAccount` row. A list answers with one row
for each item.

```go
var row osapi.GroupAccount
err := report.Decode("list-group", &row)
```

| Field       | Type              | Description                                                                                                                                                                                                                                                                                                                                                          |
| ----------- | ----------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Error`     | `string`          | Error message if the agent failed.                                                                                                                                                                                                                                                                                                                                   |
| `GID`       | `int`             | Its numeric group ID.                                                                                                                                                                                                                                                                                                                                                |
| `Hostname`  | `string`          | Hostname of the agent that produced this result.                                                                                                                                                                                                                                                                                                                     |
| `Members`   | `[]string`        | The users it has as members, besides those whose primary group it is.                                                                                                                                                                                                                                                                                                |
| `Name`      | `string`          | The group.                                                                                                                                                                                                                                                                                                                                                           |
| `Status`    | `types.RowStatus` | What happened on the host. ok: it ran and succeeded. failed: it ran and did not succeed. skipped: the OS family of the host does not support it. not_found: a read found no item, which is not a failure. timeout: the host did not answer, so nobody knows if it ran. pending: a change that can cut the host off ran, and waits for the confirm of the controller. |
| `Truncated` | `bool`            | True when the host had more items that match than the limit: give a match, or a larger limit.                                                                                                                                                                                                                                                                        |
| `Warnings`  | `[]string`        | The parts of the read that failed, when the host was read in part.                                                                                                                                                                                                                                                                                                   |

## Permissions

The token must have the `group:read` permission. The step sends
`GET /api/node/{hostname}/group`.

## Example

Refer to
[`examples/operations/group.go`](https://github.com/osapi-io/osapi-orchestrator/blob/main/examples/operations/group.go).
