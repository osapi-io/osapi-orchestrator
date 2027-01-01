# NodeFileGet

Show whether a deployed file holds what osapi wrote.

Compares the file on the host with the record that osapi keeps of what it
deployed: in-sync when they agree, drifted when something changed the file,
missing when no file is at the path, and unmanaged when a file is there that
osapi did not deploy or undeployed. A deployed path that is a directory is
refused.

## Usage

```go
step := o.NodeFileGet("web-01", path)
```

## Parameters

| Parameter | Type     | Description                                                   |
| --------- | -------- | ------------------------------------------------------------- |
| `target`  | `string` | Target host: `_any`, `_all`, a hostname, or a label selector. |
| `path`    | `string` | The path of the file on the host.                             |

## Result

Each host answers with one `osapi.FileStatus` row. A list answers with one row
for each item.

```go
var row osapi.FileStatus
err := report.Decode("get-node-file", &row)
```

| Field      | Type              | Description                                                                                                                                                                                                                                                                                                                                                          |
| ---------- | ----------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Error`    | `string`          | Error message if the agent failed.                                                                                                                                                                                                                                                                                                                                   |
| `Hostname` | `string`          | Hostname of the agent that produced this result.                                                                                                                                                                                                                                                                                                                     |
| `Path`     | `string`          | Absolute path of the file.                                                                                                                                                                                                                                                                                                                                           |
| `SHA256`   | `string`          | SHA-256 of the file on the host, when it is there.                                                                                                                                                                                                                                                                                                                   |
| `State`    | `string`          | in-sync, drifted, missing, unmanaged, or pending while a change waits for the controller's confirm.                                                                                                                                                                                                                                                                  |
| `Status`   | `types.RowStatus` | What happened on the host. ok: it ran and succeeded. failed: it ran and did not succeed. skipped: the OS family of the host does not support it. not_found: a read found no item, which is not a failure. timeout: the host did not answer, so nobody knows if it ran. pending: a change that can cut the host off ran, and waits for the confirm of the controller. |

## Permissions

The token must have the `file:read` permission. The step sends
`GET /api/node/{hostname}/file`.

## Example

Refer to
[`examples/operations/file-deploy.go`](https://github.com/osapi-io/osapi-orchestrator/blob/main/examples/operations/file-deploy.go).
