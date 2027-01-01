# HostnameUpdate

Set the hostname of the host.

Sets the static hostname with hostnamectl set-hostname, as root in the
privileged step set, which keeps it after a reboot. A host that already has the
name does not change and reports changed: false. In a container the runtime owns
the hostname, so there it reports skipped. A name is for one host: the
controller refuses a name that is the hostname or the machine ID of a different
admitted machine, online or offline, and a target of more than one host. A host
that a person renamed to such a name is renamed back by its machine ID.

## Usage

```go
step := o.HostnameUpdate("web-01", input)
```

## Parameters

| Parameter | Type                        | Description                                                   |
| --------- | --------------------------- | ------------------------------------------------------------- |
| `target`  | `string`                    | Target host: `_any`, `_all`, a hostname, or a label selector. |
| `input`   | `osapi.HostnameUpdateInput` | Refer to `HostnameUpdateInput` below.                         |

### HostnameUpdateInput

| Field  | Type     | Description                                                                                                                                                                                                                                                                |
| ------ | -------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Name` | `string` | The hostname to set, such as web-01. Each label, between the dots, has 1 to 63 letters, digits and dashes, and does not start or end with a dash. It is not the hostname or the machine ID of a different admitted machine, online or offline, and the target is one host. |

## Result

Each host answers with one `osapi.HostnameResult` row. A list answers with one
row for each item.

```go
var row osapi.HostnameResult
err := report.Decode("update-hostname", &row)
```

| Field      | Type              | Description                                                                                                                                                                                                                                                                                                                                                          |
| ---------- | ----------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Changed`  | `bool`            | Whether the host changed.                                                                                                                                                                                                                                                                                                                                            |
| `Error`    | `string`          | Error message if the agent failed.                                                                                                                                                                                                                                                                                                                                   |
| `Hostname` | `string`          | Hostname of the agent that produced this result.                                                                                                                                                                                                                                                                                                                     |
| `Name`     | `string`          | The hostname of the host.                                                                                                                                                                                                                                                                                                                                            |
| `Status`   | `types.RowStatus` | What happened on the host. ok: it ran and succeeded. failed: it ran and did not succeed. skipped: the OS family of the host does not support it. not_found: a read found no item, which is not a failure. timeout: the host did not answer, so nobody knows if it ran. pending: a change that can cut the host off ran, and waits for the confirm of the controller. |

## Permissions

The token must have the `hostname:write` permission. The step sends
`PUT /api/node/{hostname}/hostname`.

## Example

Refer to
[`examples/features/host-status.go`](https://github.com/osapi-io/osapi-orchestrator/blob/main/examples/features/host-status.go).
