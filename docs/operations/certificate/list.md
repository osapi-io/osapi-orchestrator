# CertificateList

List the certificate authorities that the host trusts.

Lists each CA of the trust store through gohai: the distribution's and the local
ones, from the family's directories, each with its subject, fingerprint and
expiry. A CA that osapi deployed reads by the name that it was deployed with,
not its file's osapi- name, and is managed. A read in part, such as of a file
that the agent cannot read, keeps each CA that it read and gives each the parts
that failed as warnings; a read with no CA fails.

## Usage

```go
step := o.CertificateList("web-01", params)
```

## Parameters

| Parameter | Type                          | Description                                                   |
| --------- | ----------------------------- | ------------------------------------------------------------- |
| `target`  | `string`                      | Target host: `_any`, `_all`, a hostname, or a label selector. |
| `params`  | `osapi.CertificateListParams` | Refer to `CertificateListParams` below.                       |

### CertificateListParams

| Field    | Type     | Description                                                                                                                                                                                     |
| -------- | -------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `NoWait` | `bool`   | NoWait is the no_wait of the query: do not wait for the host: answer 202 at once, with the job ID. osapi client job get reads the result. The target is one host. The zero value leaves it out. |
| `Match`  | `string` | Match is the match of the query: only the items whose name matches this pattern, such as nginx\*. The zero value leaves it out.                                                                 |
| `Limit`  | `int`    | Limit is the limit of the query: the most items for each host; 100 when it is not set. The zero value leaves it out.                                                                            |

## Result

Each host answers with one `osapi.CertificateEntry` row. A list answers with one
row for each item.

```go
var row osapi.CertificateEntry
err := report.Decode("list-certificate", &row)
```

| Field         | Type              | Description                                                                                                                                                                                                                                                                                                                                                          |
| ------------- | ----------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Enabled`     | `bool`            | Whether the host trusts it: false for a system CA that the trust store turns off.                                                                                                                                                                                                                                                                                    |
| `Error`       | `string`          | Error message if the agent failed.                                                                                                                                                                                                                                                                                                                                   |
| `Fingerprint` | `string`          | The SHA-256 of the certificate, in hex.                                                                                                                                                                                                                                                                                                                              |
| `Hostname`    | `string`          | Hostname of the agent that produced this result.                                                                                                                                                                                                                                                                                                                     |
| `Managed`     | `bool`            | Whether osapi deployed it, and its writes change it.                                                                                                                                                                                                                                                                                                                 |
| `Name`        | `string`          | The CA: the name it was deployed with for a CA that osapi deployed, else its file's name.                                                                                                                                                                                                                                                                            |
| `NotAfter`    | `string`          | When it expires.                                                                                                                                                                                                                                                                                                                                                     |
| `Object`      | `string`          | The object that osapi deployed it from.                                                                                                                                                                                                                                                                                                                              |
| `Path`        | `string`          | The file that has it.                                                                                                                                                                                                                                                                                                                                                |
| `Source`      | `string`          | system for a CA of the distribution, local for one an administrator added.                                                                                                                                                                                                                                                                                           |
| `Status`      | `types.RowStatus` | What happened on the host. ok: it ran and succeeded. failed: it ran and did not succeed. skipped: the OS family of the host does not support it. not_found: a read found no item, which is not a failure. timeout: the host did not answer, so nobody knows if it ran. pending: a change that can cut the host off ran, and waits for the confirm of the controller. |
| `Subject`     | `string`          | Its subject, such as CN=ISRG Root X1,O=Internet Security Research Group,C=US.                                                                                                                                                                                                                                                                                        |
| `Truncated`   | `bool`            | True when the host had more items that match than the limit: give a match, or a larger limit.                                                                                                                                                                                                                                                                        |
| `Warnings`    | `[]string`        | The parts of the read that failed, when the host was read in part.                                                                                                                                                                                                                                                                                                   |

## Permissions

The token must have the `certificate:read` permission. The step sends
`GET /api/node/{hostname}/certificate`.

## Example

Refer to
[`examples/operations/certificate.go`](https://github.com/osapi-io/osapi-orchestrator/blob/main/examples/operations/certificate.go).
