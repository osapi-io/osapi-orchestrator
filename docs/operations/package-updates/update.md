# PackageUpdatesUpdate

Refresh the package index.

Gets the index again: with apt-get update on the Debian family, with zypper
refresh on SUSE, and with dnf makecache --refresh on Fedora and the RHEL family.
It reports changed: true when the metadata of a repository changed: a Release
file under /var/lib/apt/lists, or a repomd.xml under /var/cache/zypp/raw or
/var/cache/libdnf5. It reports changed: false when each repository was
unchanged. zypper and dnf do not wait for a lock that another process holds: the
refresh then fails at once, and says that the package manager is busy.

## Usage

```go
step := o.PackageUpdatesUpdate("web-01")
```

## Parameters

| Parameter | Type     | Description                                                   |
| --------- | -------- | ------------------------------------------------------------- |
| `target`  | `string` | Target host: `_any`, `_all`, a hostname, or a label selector. |

## Result

Each host answers with one `osapi.PackageUpdatesResult` row. A list answers with
one row for each item.

```go
var row osapi.PackageUpdatesResult
err := report.Decode("update-package-updates", &row)
```

| Field      | Type              | Description                                                                                                                                                                                                                                                                                                                                                          |
| ---------- | ----------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Changed`  | `bool`            | Whether the refresh got new index data.                                                                                                                                                                                                                                                                                                                              |
| `Error`    | `string`          | Error message if the agent failed.                                                                                                                                                                                                                                                                                                                                   |
| `Hostname` | `string`          | Hostname of the agent that produced this result.                                                                                                                                                                                                                                                                                                                     |
| `Status`   | `types.RowStatus` | What happened on the host. ok: it ran and succeeded. failed: it ran and did not succeed. skipped: the OS family of the host does not support it. not_found: a read found no item, which is not a failure. timeout: the host did not answer, so nobody knows if it ran. pending: a change that can cut the host off ran, and waits for the confirm of the controller. |

## Permissions

The token must have the `package:write` permission. The step sends
`PUT /api/node/{hostname}/package/updates`.

## Example

Refer to
[`examples/operations/package.go`](https://github.com/osapi-io/osapi-orchestrator/blob/main/examples/operations/package.go).
