# SysctlList

List the kernel's parameters and which osapi manages.

Lists every parameter the kernel shows under /proc/sys, with its current value,
as sysctl -a does, and marks the ones osapi manages. A match of the key, such as
net.ipv4.\*, keeps that part of the tree. The kernel can lack a parameter that
osapi manages, for example when its module is not loaded. Then the list shows
the value that osapi wrote.

## Usage

```go
step := o.SysctlList("web-01", params)
```

## Parameters

| Parameter | Type                     | Description                                                   |
| --------- | ------------------------ | ------------------------------------------------------------- |
| `target`  | `string`                 | Target host: `_any`, `_all`, a hostname, or a label selector. |
| `params`  | `osapi.SysctlListParams` | Refer to `SysctlListParams` below.                            |

### SysctlListParams

| Field    | Type     | Description                                                                                                                                                                                     |
| -------- | -------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `NoWait` | `bool`   | NoWait is the no_wait of the query: do not wait for the host: answer 202 at once, with the job ID. osapi client job get reads the result. The target is one host. The zero value leaves it out. |
| `Match`  | `string` | Match is the match of the query: only the items whose key matches this pattern; * matches any text. The zero value leaves it out.                                                               |
| `Limit`  | `int`    | Limit is the limit of the query: the most items for each host; 100 when it is not set. The zero value leaves it out.                                                                            |

## Result

Each host answers with one `osapi.SysctlEntry` row. A list answers with one row
for each item.

```go
var row osapi.SysctlEntry
err := report.Decode("list-sysctl", &row)
```

| Field       | Type              | Description                                                                                                                                                                                                                                                                                                                                                          |
| ----------- | ----------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Error`     | `string`          | Error message if the agent failed.                                                                                                                                                                                                                                                                                                                                   |
| `Hostname`  | `string`          | Hostname of the agent that produced this result.                                                                                                                                                                                                                                                                                                                     |
| `Key`       | `string`          | Parameter name.                                                                                                                                                                                                                                                                                                                                                      |
| `Managed`   | `bool`            | Whether osapi manages it: a file of its own sets it at boot.                                                                                                                                                                                                                                                                                                         |
| `Status`    | `types.RowStatus` | What happened on the host. ok: it ran and succeeded. failed: it ran and did not succeed. skipped: the OS family of the host does not support it. not_found: a read found no item, which is not a failure. timeout: the host did not answer, so nobody knows if it ran. pending: a change that can cut the host off ran, and waits for the confirm of the controller. |
| `Truncated` | `bool`            | True when the host had more items that match than the limit: give a match, or a larger limit.                                                                                                                                                                                                                                                                        |
| `Value`     | `string`          | Current runtime value.                                                                                                                                                                                                                                                                                                                                               |

## Permissions

The token must have the `sysctl:read` permission. The step sends
`GET /api/node/{hostname}/sysctl`.

## Example

Refer to
[`examples/operations/sysctl.go`](https://github.com/osapi-io/osapi-orchestrator/blob/main/examples/operations/sysctl.go).
