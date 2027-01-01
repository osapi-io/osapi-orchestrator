# GroupCreate

Add a group.

Adds the group with groupadd, with the ID when one is given, in a privileged
step that runs as root. A group that gives root to its members, such as sudo,
wheel or docker, is refused, and the step refuses the ID 0 and the ID of such a
group. A group that the host has already does not change and reports changed:
false, whatever its ID.

## Usage

```go
step := o.GroupCreate("web-01", input)
```

## Parameters

| Parameter | Type                     | Description                                                   |
| --------- | ------------------------ | ------------------------------------------------------------- |
| `target`  | `string`                 | Target host: `_any`, `_all`, a hostname, or a label selector. |
| `input`   | `osapi.GroupCreateInput` | Refer to `GroupCreateInput` below.                            |

### GroupCreateInput

| Field    | Type     | Description                                                                                                                                                                         |
| -------- | -------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `GID`    | `int`    | Its numeric group ID; the system assigns one when it is 0.                                                                                                                          |
| `Name`   | `string` | The group to add, such as developers. It is not a group that gives root to its members: docker, disk, shadow, root, lxd, libvirt, sudo, wheel, admin, incus, incus-admin, microk8s. |
| `System` | `bool`   | Add it as a system group, with an ID from the system range.                                                                                                                         |

## Result

Each host answers with one `osapi.GroupResult` row. A list answers with one row
for each item.

```go
var row osapi.GroupResult
err := report.Decode("create-group", &row)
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
`POST /api/node/{hostname}/group`.

## Example

Refer to
[`examples/operations/group.go`](https://github.com/osapi-io/osapi-orchestrator/blob/main/examples/operations/group.go).
