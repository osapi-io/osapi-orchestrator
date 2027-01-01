# UserCreate

Add a user.

Adds the user with useradd, with its home directory unless no_home is set, and
sets its password with chpasswd when one is given, in a privileged step that
runs as root. A group that gives root to its members, such as sudo, wheel or
docker, is refused, and the step refuses the user root, the ID 0, the ID of such
a group and a home outside /home. The controller hashes the password, so the job
and NATS have only the hash. A user that the host has already does not change
and reports changed: false. When chpasswd fails, the user is removed again with
userdel, so a second run adds it with its password. Its home directory goes with
it only when useradd made it, so a home that was there before stays.

## Usage

```go
step := o.UserCreate("web-01", input)
```

## Parameters

| Parameter | Type                    | Description                                                   |
| --------- | ----------------------- | ------------------------------------------------------------- |
| `target`  | `string`                | Target host: `_any`, `_all`, a hostname, or a label selector. |
| `input`   | `osapi.UserCreateInput` | Refer to `UserCreateInput` below.                             |

### UserCreateInput

| Field      | Type       | Description                                                                                                                       |
| ---------- | ---------- | --------------------------------------------------------------------------------------------------------------------------------- |
| `GID`      | `int`      | Its primary group ID; a group of its own when it is 0.                                                                            |
| `Groups`   | `[]string` | The groups it is a member of, besides its primary group.                                                                          |
| `Home`     | `string`   | Its home directory; /home/<name> when empty.                                                                                      |
| `Name`     | `string`   | The user to add, such as alice.                                                                                                   |
| `NoHome`   | `bool`     | Do not make its home directory, such as for the user of a service.                                                                |
| `Password` | `string`   | Its password, which osapi hashes on the controller; none when empty. A secret: a reference, secret://<vault>/<key>, or the value. |
| `Shell`    | `string`   | Its login shell, such as /bin/bash; the system's default when empty.                                                              |
| `System`   | `bool`     | Add it as a system user, with an ID from the system range.                                                                        |
| `UID`      | `int`      | Its numeric user ID; the system assigns one when it is 0.                                                                         |

## Result

Each host answers with one `osapi.UserResult` row. A list answers with one row
for each item.

```go
var row osapi.UserResult
err := report.Decode("create-user", &row)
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
`POST /api/node/{hostname}/user`.

## Example

Refer to
[`examples/operations/user.go`](https://github.com/osapi-io/osapi-orchestrator/blob/main/examples/operations/user.go).
