# NodeFileUpdate

Deploy an object of the object store, or content, to a path.

Writes the object, or the content of the input, at the path with its mode and
ownership, and keeps a record of it. Content reads no object, so a host with no
object store deploys it. A template object, or content_type template, is
rendered first with .Fact, .Vars and .Hostname. The record keeps the SHA-256 of
the object as it was read. A path of osapi is refused: its binary, its units of
systemd, and each path under /etc/osapi, /var/lib/osapi and /run/osapi, which
osapi install writes. A path outside the write allowlist, behaviors.file.writes,
is refused too: by default /etc, /opt, /srv, /usr/local/etc, /usr/local/share,
/var/lib and /var/www. A mode with a setuid, setgid or sticky bit is refused. A
file that holds the content, mode and owner already, from the same object, does
not change and reports changed: false. osapi client file stale list compares the
object now with that SHA-256, so it shows the deployments whose object changed
since.

## Usage

```go
step := o.NodeFileUpdate("web-01", input)
```

## Parameters

| Parameter | Type                        | Description                                                   |
| --------- | --------------------------- | ------------------------------------------------------------- |
| `target`  | `string`                    | Target host: `_any`, `_all`, a hostname, or a label selector. |
| `input`   | `osapi.NodeFileUpdateInput` | Refer to `NodeFileUpdateInput` below.                         |

### NodeFileUpdateInput

| Field         | Type                | Description                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           |
| ------------- | ------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Content`     | `string`            | The whole content of the file, at most 1 MiB, in place of an object; give it or object_name. It is a Go template that reads only .Fact with a fact key of the binary and the fields of its type, .Hostname and the .Vars that the request gives. With content_type in the input, only a template is checked; with no vars field named, as on a file to upload, the vars are not checked.                                                                                                                              |
| `ContentType` | `types.ContentType` | ContentType is how a deploy treats a file: raw writes its bytes as they are; template renders it with Go text/template and the agent's facts.                                                                                                                                                                                                                                                                                                                                                                         |
| `Group`       | `string`            | Group that owns the file; left as written when empty.                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
| `Mode`        | `string`            | Permissions in octal, such as 0644; when empty, a file keeps its mode and a new file gets 0644.                                                                                                                                                                                                                                                                                                                                                                                                                       |
| `ObjectName`  | `string`            | The object of the object store, from osapi client file list; give it or content.                                                                                                                                                                                                                                                                                                                                                                                                                                      |
| `Owner`       | `string`            | User that owns the file; left as written when empty.                                                                                                                                                                                                                                                                                                                                                                                                                                                                  |
| `Path`        | `string`            | Absolute path of the file on the host. It is absolute and clean: no . or .. part, no // and no / at its end. It is not a path of osapi, or below one: /usr/local/bin/osapi, /etc/osapi, /var/lib/osapi, /run/osapi, the AppArmor profile /etc/apparmor.d/osapi-agent, and each unit of systemd that starts with osapi-. It is in the write allowlist of file, behaviors.file.writes, or below a path of it: by default /etc/**, /opt/**, /srv/**, /usr/local/etc/**, /usr/local/share/**, /var/lib/**, /var/www/\*\*. |
| `Vars`        | `map[string]string` | The vars of a template, as key=value; a key or a value has no line breaks.                                                                                                                                                                                                                                                                                                                                                                                                                                            |

## Result

Each host answers with one `osapi.FileUpdateResult` row. A list answers with one
row for each item.

```go
var row osapi.FileUpdateResult
err := report.Decode("update-node-file", &row)
```

| Field      | Type              | Description                                                                                                                                                                                                                                                                                                                                                          |
| ---------- | ----------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Changed`  | `bool`            | Whether the host changed.                                                                                                                                                                                                                                                                                                                                            |
| `Error`    | `string`          | Error message if the agent failed.                                                                                                                                                                                                                                                                                                                                   |
| `Hostname` | `string`          | Hostname of the agent that produced this result.                                                                                                                                                                                                                                                                                                                     |
| `Path`     | `string`          | Absolute path of the file.                                                                                                                                                                                                                                                                                                                                           |
| `SHA256`   | `string`          | SHA-256 of the content that the file holds.                                                                                                                                                                                                                                                                                                                          |
| `Status`   | `types.RowStatus` | What happened on the host. ok: it ran and succeeded. failed: it ran and did not succeed. skipped: the OS family of the host does not support it. not_found: a read found no item, which is not a failure. timeout: the host did not answer, so nobody knows if it ran. pending: a change that can cut the host off ran, and waits for the confirm of the controller. |

## Permissions

The token must have the `file:write` permission. The step sends
`PUT /api/node/{hostname}/file`.

## Example

Refer to
[`examples/features/only-if-changed.go`](https://github.com/osapi-io/osapi-orchestrator/blob/main/examples/features/only-if-changed.go).
