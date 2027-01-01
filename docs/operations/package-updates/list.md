# PackageUpdatesList

List the packages the index has newer versions of.

Lists each package with its installed version and the version the index has:
with apt list --upgradable on the Debian family, with zypper list-updates on
SUSE, and with dnf repoquery --upgrades on Fedora and the RHEL family. It reads
the index that the host has. Refresh the index first for what the repositories
have now.

## Usage

```go
step := o.PackageUpdatesList("web-01", params)
```

## Parameters

| Parameter | Type                             | Description                                                   |
| --------- | -------------------------------- | ------------------------------------------------------------- |
| `target`  | `string`                         | Target host: `_any`, `_all`, a hostname, or a label selector. |
| `params`  | `osapi.PackageUpdatesListParams` | Refer to `PackageUpdatesListParams` below.                    |

### PackageUpdatesListParams

| Field    | Type     | Description                                                                                                                                                                                     |
| -------- | -------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `NoWait` | `bool`   | NoWait is the no_wait of the query: do not wait for the host: answer 202 at once, with the job ID. osapi client job get reads the result. The target is one host. The zero value leaves it out. |
| `Match`  | `string` | Match is the match of the query: only the items whose name matches this pattern, such as nginx\*. The zero value leaves it out.                                                                 |
| `Limit`  | `int`    | Limit is the limit of the query: the most items for each host; 100 when it is not set. The zero value leaves it out.                                                                            |

## Result

Each host answers with one `osapi.PackageUpdatesAvailable` row. A list answers
with one row for each item.

```go
var row osapi.PackageUpdatesAvailable
err := report.Decode("list-package-updates", &row)
```

| Field            | Type              | Description                                                                                                                                                                                                                                                                                                                                                          |
| ---------------- | ----------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `CurrentVersion` | `string`          | The installed version.                                                                                                                                                                                                                                                                                                                                               |
| `Error`          | `string`          | Error message if the agent failed.                                                                                                                                                                                                                                                                                                                                   |
| `Hostname`       | `string`          | Hostname of the agent that produced this result.                                                                                                                                                                                                                                                                                                                     |
| `Name`           | `string`          | The package.                                                                                                                                                                                                                                                                                                                                                         |
| `NewVersion`     | `string`          | The version the index has.                                                                                                                                                                                                                                                                                                                                           |
| `Status`         | `types.RowStatus` | What happened on the host. ok: it ran and succeeded. failed: it ran and did not succeed. skipped: the OS family of the host does not support it. not_found: a read found no item, which is not a failure. timeout: the host did not answer, so nobody knows if it ran. pending: a change that can cut the host off ran, and waits for the confirm of the controller. |
| `Truncated`      | `bool`            | True when the host had more items that match than the limit: give a match, or a larger limit.                                                                                                                                                                                                                                                                        |

## Permissions

The token must have the `package:read` permission. The step sends
`GET /api/node/{hostname}/package/updates`.

## Example

Refer to
[`examples/operations/package.go`](https://github.com/osapi-io/osapi-orchestrator/blob/main/examples/operations/package.go).
