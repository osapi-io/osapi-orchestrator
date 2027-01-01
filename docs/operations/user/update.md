# UserUpdate

Change a user.

Changes what the input gives and the user does not have already, with usermod:
its shell, its home, which usermod moves the files to, its groups, which replace
the groups it has, and whether it is locked. A privileged step runs usermod as
root, and refuses the user root, each user and group whose ID is 0 and a home
outside /home. A group that gives root to its members is refused. The same
values report changed: false. A user that the host does not have is not found.

## Usage

```go
step := o.UserUpdate("web-01", input)
```

## Parameters

| Parameter | Type                    | Description                                                   |
| --------- | ----------------------- | ------------------------------------------------------------- |
| `target`  | `string`                | Target host: `_any`, `_all`, a hostname, or a label selector. |
| `input`   | `osapi.UserUpdateInput` | Refer to `UserUpdateInput` below.                             |

### UserUpdateInput

| Field    | Type         | Description                                                                                                      |
| -------- | ------------ | ---------------------------------------------------------------------------------------------------------------- |
| `Name`   | `string`     | The name of the path: the user to remove, with its home directory, such as alice. It names the item in the path. |
| `Groups` | `[]string`   | The groups it is a member of, which replace the groups it has.                                                   |
| `Home`   | `string`     | Its home directory, which usermod moves the files to.                                                            |
| `Lock`   | `types.Lock` | Lock is whether a user account refuses logins with its password.                                                 |
| `Shell`  | `string`     | Its login shell, such as /bin/bash.                                                                              |

## Result

Each host answers with one `osapi.UserResult` row. A list answers with one row
for each item.

```go
var row osapi.UserResult
err := report.Decode("update-user", &row)
```

| Field      | Type              | Description                                                                                                                                                                                                                                                                                                                                                          |
| ---------- | ----------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Changed`  | `bool`            | Whether the host changed.                                                                                                                                                                                                                                                                                                                                            |
| `Error`    | `string`          | Error message if the agent failed.                                                                                                                                                                                                                                                                                                                                   |
| `Hostname` | `string`          | Hostname of the agent that produced this result.                                                                                                                                                                                                                                                                                                                     |
| `Name`     | `string`          | The user.                                                                                                                                                                                                                                                                                                                                                            |
| `Status`   | `types.RowStatus` | What happened on the host. ok: it ran and succeeded. failed: it ran and did not succeed. skipped: the OS family of the host does not support it. not_found: a read found no item, which is not a failure. timeout: the host did not answer, so nobody knows if it ran. pending: a change that can cut the host off ran, and waits for the confirm of the controller. |

## Permissions

The token must have the `user:write` permission. The step sends
`PUT /api/node/{hostname}/user/{name}`.

## Example

Refer to
[`examples/operations/user.go`](https://github.com/osapi-io/osapi-orchestrator/blob/main/examples/operations/user.go).
