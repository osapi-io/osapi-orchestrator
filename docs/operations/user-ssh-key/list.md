# UserSSHKeyList

List the authorized SSH keys of a user.

Reads ~/.ssh/authorized_keys of the user, and gives the type, the SHA256
fingerprint, the comment and the options of each key, with the value of a
command= or an environment= option removed. Root reads the file of a user whose
home is in /home, such as /home/osapitest, in the privileged step keys, which
gives only the public keys, so a file that only the user can read has its keys
here. The step refuses root and each user with uid 0. For each other user, the
agent reads the file through gohai, not as root, so a file that only the user
can read has no keys there, and each key it reads carries a warning that says
so. A user with no file has no keys. A user that the host does not have is not
found.

## Usage

```go
step := o.UserSSHKeyList("web-01", name, params)
```

## Parameters

| Parameter | Type                         | Description                                                   |
| --------- | ---------------------------- | ------------------------------------------------------------- |
| `target`  | `string`                     | Target host: `_any`, `_all`, a hostname, or a label selector. |
| `name`    | `string`                     | The name of the item.                                         |
| `params`  | `osapi.UserSSHKeyListParams` | Refer to `UserSSHKeyListParams` below.                        |

### UserSSHKeyListParams

| Field    | Type   | Description                                                                                                                                                                                     |
| -------- | ------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `NoWait` | `bool` | NoWait is the no_wait of the query: do not wait for the host: answer 202 at once, with the job ID. osapi client job get reads the result. The target is one host. The zero value leaves it out. |
| `Limit`  | `int`  | Limit is the limit of the query: the most items for each host; 100 when it is not set. The zero value leaves it out.                                                                            |

## Result

Each host answers with one `osapi.UserSshkeyKey` row. A list answers with one
row for each item.

```go
var row osapi.UserSshkeyKey
err := report.Decode("list-user-ssh-key", &row)
```

| Field         | Type              | Description                                                                                                                                                                                                                                                                                                                                                          |
| ------------- | ----------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Comment`     | `string`          | The comment after the key, such as alice@laptop.                                                                                                                                                                                                                                                                                                                     |
| `Error`       | `string`          | Error message if the agent failed.                                                                                                                                                                                                                                                                                                                                   |
| `Fingerprint` | `string`          | The SHA256 fingerprint of the key.                                                                                                                                                                                                                                                                                                                                   |
| `Hostname`    | `string`          | Hostname of the agent that produced this result.                                                                                                                                                                                                                                                                                                                     |
| `Options`     | `string`          | The options before the key, such as from="192.0.2.0/24".                                                                                                                                                                                                                                                                                                             |
| `Status`      | `types.RowStatus` | What happened on the host. ok: it ran and succeeded. failed: it ran and did not succeed. skipped: the OS family of the host does not support it. not_found: a read found no item, which is not a failure. timeout: the host did not answer, so nobody knows if it ran. pending: a change that can cut the host off ran, and waits for the confirm of the controller. |
| `Truncated`   | `bool`            | True when the host had more items that match than the limit: give a match, or a larger limit.                                                                                                                                                                                                                                                                        |
| `Type`        | `string`          | The key type, such as ssh-ed25519.                                                                                                                                                                                                                                                                                                                                   |
| `Warnings`    | `[]string`        | What the read could not see, such as a file that only its user can read.                                                                                                                                                                                                                                                                                             |

## Permissions

The token must have the `user:read` permission. The step sends
`GET /api/node/{hostname}/user/{name}/sshkey`.

## Example

Refer to
[`examples/operations/user.go`](https://github.com/osapi-io/osapi-orchestrator/blob/main/examples/operations/user.go).
