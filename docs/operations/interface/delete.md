# InterfaceDelete

Drop the config osapi has of a network interface.

Removes the interface's netplan file and applies what is left. netplan apply
leaves the link of a dummy, so delete then deletes the link with ip link delete.
On the families with NetworkManager, drops the config part from the profile of
osapi of the interface. A profile with no other part goes, and NetworkManager
removes the dummy that it made. An interface osapi does not configure does not
change.

## Usage

```go
step := o.InterfaceDelete("web-01", osapi.InterfaceDeleteInput{Name: "eth1"})
```

## Parameters

| Parameter | Type                         | Description                                                   |
| --------- | ---------------------------- | ------------------------------------------------------------- |
| `target`  | `string`                     | Target host: `_any`, `_all`, a hostname, or a label selector. |
| `input`   | `osapi.InterfaceDeleteInput` | Refer to `InterfaceDeleteInput` below.                        |

### InterfaceDeleteInput

| Field         | Type     | Description                                                                                                                            |
| ------------- | -------- | -------------------------------------------------------------------------------------------------------------------------------------- |
| `Name`        | `string` | The name of the path: the interface, such as eth0, or a fact such as @fact.interface.primary. It names the item in the path.           |
| `RescueAfter` | `string` | How long the change stays pending before the rescue rolls it back, from 15s to 10m, such as 2m; agent.pending.rescue_after when empty. |

## Result

Each host answers with one `osapi.InterfaceResult` row. A list answers with one
row for each item.

```go
var row osapi.InterfaceResult
err := report.Decode("delete-interface", &row)
```

| Field      | Type              | Description                                                                                                                                                                                                                                                                                                                                                          |
| ---------- | ----------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Changed`  | `bool`            | Whether the host changed.                                                                                                                                                                                                                                                                                                                                            |
| `Error`    | `string`          | Error message if the agent failed.                                                                                                                                                                                                                                                                                                                                   |
| `Hostname` | `string`          | Hostname of the agent that produced this result.                                                                                                                                                                                                                                                                                                                     |
| `Name`     | `string`          | The interface.                                                                                                                                                                                                                                                                                                                                                       |
| `Status`   | `types.RowStatus` | What happened on the host. ok: it ran and succeeded. failed: it ran and did not succeed. skipped: the OS family of the host does not support it. not_found: a read found no item, which is not a failure. timeout: the host did not answer, so nobody knows if it ran. pending: a change that can cut the host off ran, and waits for the confirm of the controller. |

## Permissions

The token must have the `interface:write` permission. The step sends
`DELETE /api/node/{hostname}/interface/{name}`.

## Example

Refer to
[`examples/operations/interface.go`](https://github.com/osapi-io/osapi-orchestrator/blob/main/examples/operations/interface.go).
