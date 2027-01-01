# PackageDelete

Remove a package.

Removes the package: with apt-get remove on the Debian family, zypper remove on
SUSE, and dnf remove on Fedora and the RHEL family. A package that is not
installed does not change and reports changed: false. A package that the host
needs for its services or its network is refused: NetworkManager, netplan.io,
network-manager, systemd. packages is each package that the removal changed, its
dependencies too, as for an install.

## Usage

```go
step := o.PackageDelete("web-01", name)
```

## Parameters

| Parameter | Type     | Description                                                   |
| --------- | -------- | ------------------------------------------------------------- |
| `target`  | `string` | Target host: `_any`, `_all`, a hostname, or a label selector. |
| `name`    | `string` | The name of the item.                                         |

## Result

Each host answers with one `osapi.PackageResult` row. A list answers with one
row for each item.

```go
var row osapi.PackageResult
err := report.Decode("delete-package", &row)
```

| Field      | Type              | Description                                                                                                                                                                                                                                                                                                                                                          |
| ---------- | ----------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Changed`  | `bool`            | Whether the host changed.                                                                                                                                                                                                                                                                                                                                            |
| `Error`    | `string`          | Error message if the agent failed.                                                                                                                                                                                                                                                                                                                                   |
| `Hostname` | `string`          | Hostname of the agent that produced this result.                                                                                                                                                                                                                                                                                                                     |
| `Name`     | `string`          | The package.                                                                                                                                                                                                                                                                                                                                                         |
| `Packages` | `[]Change`        | Each package that the write installed, removed or moved to another version, its dependencies too.                                                                                                                                                                                                                                                                    |
| `Status`   | `types.RowStatus` | What happened on the host. ok: it ran and succeeded. failed: it ran and did not succeed. skipped: the OS family of the host does not support it. not_found: a read found no item, which is not a failure. timeout: the host did not answer, so nobody knows if it ran. pending: a change that can cut the host off ran, and waits for the confirm of the controller. |

## Permissions

The token must have the `package:write` permission. The step sends
`DELETE /api/node/{hostname}/package/{name}`.

## Example

Refer to
[`examples/operations/package.go`](https://github.com/osapi-io/osapi-orchestrator/blob/main/examples/operations/package.go).
