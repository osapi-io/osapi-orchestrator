# PackageCreate

Install a package.

Installs the package, at the version when one is given: with apt-get install on
the Debian family, zypper install on SUSE, and dnf install on Fedora and the
RHEL family. The version is the one that list gives, such as 2.2.1-1.fc42, and a
version below the installed one installs too. A package that is installed, at
that version when one is given, does not change and reports changed: false. The
package that installs has the name that the call gives: zypper takes it as a
name with --name, and an install that leaves no package of that name, such as an
install of a name that a package of another name provides, fails and names both.
zypper and dnf do not wait for a lock that another process holds: the install
then fails at once, and says that the package manager is busy. packages is each
package that the install changed, its dependencies too: its name, its
architecture, and its version before and after, from a read of the package
database before and after the install.

## Usage

```go
step := o.PackageCreate("web-01", input)
```

## Parameters

| Parameter | Type                       | Description                                                   |
| --------- | -------------------------- | ------------------------------------------------------------- |
| `target`  | `string`                   | Target host: `_any`, `_all`, a hostname, or a label selector. |
| `input`   | `osapi.PackageCreateInput` | Refer to `PackageCreateInput` below.                          |

### PackageCreateInput

| Field     | Type     | Description                                                             |
| --------- | -------- | ----------------------------------------------------------------------- |
| `Name`    | `string` | The package to install, such as curl.                                   |
| `Version` | `string` | The version to install, such as 8.5.0-2ubuntu10; the newest when empty. |

## Result

Each host answers with one `osapi.PackageResult` row. A list answers with one
row for each item.

```go
var row osapi.PackageResult
err := report.Decode("create-package", &row)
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
`POST /api/node/{hostname}/package`.

## Example

Refer to
[`examples/operations/package.go`](https://github.com/osapi-io/osapi-orchestrator/blob/main/examples/operations/package.go).
