# NodeFileDelete

Remove a file that osapi deployed.

Removes the file and keeps its record, marked undeployed, so status reports
missing. A path that osapi did not deploy, or deleted already, does not change
and reports changed: false. A path of osapi, and a path outside the write
allowlist, are refused, as update refuses them. The object stays in the object
store.

## Usage

```go
step := o.NodeFileDelete("web-01", input)
```

## Parameters

| Parameter | Type                        | Description                                                   |
| --------- | --------------------------- | ------------------------------------------------------------- |
| `target`  | `string`                    | Target host: `_any`, `_all`, a hostname, or a label selector. |
| `input`   | `osapi.NodeFileDeleteInput` | Refer to `NodeFileDeleteInput` below.                         |

### NodeFileDeleteInput

| Field  | Type     | Description                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           |
| ------ | -------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Path` | `string` | Absolute path of the file on the host. It is absolute and clean: no . or .. part, no // and no / at its end. It is not a path of osapi, or below one: /usr/local/bin/osapi, /etc/osapi, /var/lib/osapi, /run/osapi, the AppArmor profile /etc/apparmor.d/osapi-agent, and each unit of systemd that starts with osapi-. It is in the write allowlist of file, behaviors.file.writes, or below a path of it: by default /etc/**, /opt/**, /srv/**, /usr/local/etc/**, /usr/local/share/**, /var/lib/**, /var/www/\*\*. |

## Result

Each host answers with one `osapi.FileDeleteResult` row. A list answers with one
row for each item.

```go
var row osapi.FileDeleteResult
err := report.Decode("delete-node-file", &row)
```

| Field      | Type              | Description                                                                                                                                                                                                                                                                                                                                                          |
| ---------- | ----------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Changed`  | `bool`            | Whether the host changed.                                                                                                                                                                                                                                                                                                                                            |
| `Error`    | `string`          | Error message if the agent failed.                                                                                                                                                                                                                                                                                                                                   |
| `Hostname` | `string`          | Hostname of the agent that produced this result.                                                                                                                                                                                                                                                                                                                     |
| `Path`     | `string`          | Absolute path of the file.                                                                                                                                                                                                                                                                                                                                           |
| `Status`   | `types.RowStatus` | What happened on the host. ok: it ran and succeeded. failed: it ran and did not succeed. skipped: the OS family of the host does not support it. not_found: a read found no item, which is not a failure. timeout: the host did not answer, so nobody knows if it ran. pending: a change that can cut the host off ran, and waits for the confirm of the controller. |

## Permissions

The token must have the `file:write` permission. The step sends
`DELETE /api/node/{hostname}/file`.

## Example

Refer to
[`examples/operations/file-deploy.go`](https://github.com/osapi-io/osapi-orchestrator/blob/main/examples/operations/file-deploy.go).
