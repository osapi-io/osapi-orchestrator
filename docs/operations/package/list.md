# PackageList

List the packages installed on the host.

Lists each installed package with its version: dpkg on the Debian family, and
rpm on the other Linux families. A read in part keeps each package that it read
and gives each the parts that failed as warnings; a read with no package fails.

## Usage

```go
step := o.PackageList("web-01", params)
```

## Parameters

| Parameter | Type                      | Description                                                   |
| --------- | ------------------------- | ------------------------------------------------------------- |
| `target`  | `string`                  | Target host: `_any`, `_all`, a hostname, or a label selector. |
| `params`  | `osapi.PackageListParams` | Refer to `PackageListParams` below.                           |

### PackageListParams

| Field    | Type     | Description                                                                                                                                                                                     |
| -------- | -------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `NoWait` | `bool`   | NoWait is the no_wait of the query: do not wait for the host: answer 202 at once, with the job ID. osapi client job get reads the result. The target is one host. The zero value leaves it out. |
| `Match`  | `string` | Match is the match of the query: only the items whose name matches this pattern, such as nginx\*. The zero value leaves it out.                                                                 |
| `Limit`  | `int`    | Limit is the limit of the query: the most items for each host; 100 when it is not set. The zero value leaves it out.                                                                            |

## Result

Each host answers with one `osapi.PackageInstalled` row. A list answers with one
row for each item.

```go
var row osapi.PackageInstalled
err := report.Decode("list-package", &row)
```

| Field          | Type              | Description                                                                                                                                                                                                                                                                                                                                                          |
| -------------- | ----------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Architecture` | `string`          | The architecture it is built for, such as amd64.                                                                                                                                                                                                                                                                                                                     |
| `Description`  | `string`          | Its one-line summary.                                                                                                                                                                                                                                                                                                                                                |
| `Error`        | `string`          | Error message if the agent failed.                                                                                                                                                                                                                                                                                                                                   |
| `Hostname`     | `string`          | Hostname of the agent that produced this result.                                                                                                                                                                                                                                                                                                                     |
| `Manager`      | `string`          | The package database that has it: dpkg or rpm.                                                                                                                                                                                                                                                                                                                       |
| `Name`         | `string`          | The package.                                                                                                                                                                                                                                                                                                                                                         |
| `Size`         | `int64`           | Its installed size in bytes.                                                                                                                                                                                                                                                                                                                                         |
| `Status`       | `types.RowStatus` | What happened on the host. ok: it ran and succeeded. failed: it ran and did not succeed. skipped: the OS family of the host does not support it. not_found: a read found no item, which is not a failure. timeout: the host did not answer, so nobody knows if it ran. pending: a change that can cut the host off ran, and waits for the confirm of the controller. |
| `Truncated`    | `bool`            | True when the host had more items that match than the limit: give a match, or a larger limit.                                                                                                                                                                                                                                                                        |
| `Version`      | `string`          | The installed version.                                                                                                                                                                                                                                                                                                                                               |
| `Warnings`     | `[]string`        | The parts of the read that failed, when the host was read in part.                                                                                                                                                                                                                                                                                                   |

## Permissions

The token must have the `package:read` permission. The step sends
`GET /api/node/{hostname}/package`.

## Example

Refer to
[`examples/operations/package.go`](https://github.com/osapi-io/osapi-orchestrator/blob/main/examples/operations/package.go).
