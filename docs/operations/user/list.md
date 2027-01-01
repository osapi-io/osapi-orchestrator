# UserList

List the users of the host.

Lists each user with its IDs, home, shell, groups and whether it is locked,
through gohai: from /etc/passwd, /etc/group and /etc/shadow. The agent cannot
read /etc/shadow, so a read step reads whether each user is locked as root, and
returns only that. A user whose locked state is still unknown gets a warning
that says so. The groups are those that list the user as a member, besides its
primary group. A read in part, such as of a file that the agent cannot read,
keeps each user that it read and gives each the parts that failed as warnings; a
read with no user fails.

## Usage

```go
step := o.UserList("web-01", params)
```

## Parameters

| Parameter | Type                   | Description                                                   |
| --------- | ---------------------- | ------------------------------------------------------------- |
| `target`  | `string`               | Target host: `_any`, `_all`, a hostname, or a label selector. |
| `params`  | `osapi.UserListParams` | Refer to `UserListParams` below.                              |

### UserListParams

| Field    | Type     | Description                                                                                                                                                                                     |
| -------- | -------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `NoWait` | `bool`   | NoWait is the no_wait of the query: do not wait for the host: answer 202 at once, with the job ID. osapi client job get reads the result. The target is one host. The zero value leaves it out. |
| `Match`  | `string` | Match is the match of the query: only the items whose name matches this pattern, such as nginx\*. The zero value leaves it out.                                                                 |
| `Limit`  | `int`    | Limit is the limit of the query: the most items for each host; 100 when it is not set. The zero value leaves it out.                                                                            |

## Result

Each host answers with one `osapi.UserAccount` row. A list answers with one row
for each item.

```go
var row osapi.UserAccount
err := report.Decode("list-user", &row)
```

| Field       | Type              | Description                                                                                                                                                                                                                                                                                                                                                          |
| ----------- | ----------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Error`     | `string`          | Error message if the agent failed.                                                                                                                                                                                                                                                                                                                                   |
| `GID`       | `int`             | Its primary group ID.                                                                                                                                                                                                                                                                                                                                                |
| `Groups`    | `[]string`        | The groups it is a member of, besides its primary group.                                                                                                                                                                                                                                                                                                             |
| `Home`      | `string`          | Its home directory.                                                                                                                                                                                                                                                                                                                                                  |
| `Hostname`  | `string`          | Hostname of the agent that produced this result.                                                                                                                                                                                                                                                                                                                     |
| `Locked`    | `bool`            | Whether a login with its password is refused.                                                                                                                                                                                                                                                                                                                        |
| `Name`      | `string`          | The user.                                                                                                                                                                                                                                                                                                                                                            |
| `Shell`     | `string`          | Its login shell.                                                                                                                                                                                                                                                                                                                                                     |
| `Status`    | `types.RowStatus` | What happened on the host. ok: it ran and succeeded. failed: it ran and did not succeed. skipped: the OS family of the host does not support it. not_found: a read found no item, which is not a failure. timeout: the host did not answer, so nobody knows if it ran. pending: a change that can cut the host off ran, and waits for the confirm of the controller. |
| `Truncated` | `bool`            | True when the host had more items that match than the limit: give a match, or a larger limit.                                                                                                                                                                                                                                                                        |
| `UID`       | `int`             | Its numeric user ID.                                                                                                                                                                                                                                                                                                                                                 |
| `Warnings`  | `[]string`        | The parts of the read that failed, when the host was read in part.                                                                                                                                                                                                                                                                                                   |

## Permissions

The token must have the `user:read` permission. The step sends
`GET /api/node/{hostname}/user`.

## Example

Refer to
[`examples/operations/user.go`](https://github.com/osapi-io/osapi-orchestrator/blob/main/examples/operations/user.go).
