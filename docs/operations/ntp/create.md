# NTPCreate

Set the NTP servers that chrony uses.

Writes a server line for each server. On the Debian family, it writes
/etc/chrony/sources.d/osapi-ntp.sources and reloads the sources with chronyc
reload sources. On SUSE and the RHEL family, it writes
/etc/chrony.d/osapi-ntp.conf and restarts chronyd, because chrony reads that
directory only at its start. systemctl reset-failed chronyd runs before the
restart, so that a few changes in a row do not reach the start limit of chronyd.
The stock config of openSUSE reads /etc/chrony.d. The stock config of the RHEL
family does not, so the write adds the line confdir /etc/chrony.d to
/etc/chrony.conf one time. The config keeps its mode, its owner and its SELinux
label, and the line stays after a delete. A file that has the same servers does
not change, and reports changed: false.

## Usage

```go
step := o.NTPCreate("web-01", input)
```

## Parameters

| Parameter | Type                   | Description                                                   |
| --------- | ---------------------- | ------------------------------------------------------------- |
| `target`  | `string`               | Target host: `_any`, `_all`, a hostname, or a label selector. |
| `input`   | `osapi.NTPCreateInput` | Refer to `NTPCreateInput` below.                              |

### NTPCreateInput

| Field     | Type       | Description                                 |
| --------- | ---------- | ------------------------------------------- |
| `Servers` | `[]string` | The NTP servers, hostnames or IP addresses. |

## Result

Each host answers with one `osapi.NtpResult` row. A list answers with one row
for each item.

```go
var row osapi.NtpResult
err := report.Decode("create-ntp", &row)
```

| Field      | Type              | Description                                                                                                                                                                                                                                                                                                                                                          |
| ---------- | ----------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Changed`  | `bool`            | Whether the host changed.                                                                                                                                                                                                                                                                                                                                            |
| `Error`    | `string`          | Error message if the agent failed.                                                                                                                                                                                                                                                                                                                                   |
| `Hostname` | `string`          | Hostname of the agent that produced this result.                                                                                                                                                                                                                                                                                                                     |
| `Status`   | `types.RowStatus` | What happened on the host. ok: it ran and succeeded. failed: it ran and did not succeed. skipped: the OS family of the host does not support it. not_found: a read found no item, which is not a failure. timeout: the host did not answer, so nobody knows if it ran. pending: a change that can cut the host off ran, and waits for the confirm of the controller. |

## Permissions

The token must have the `ntp:write` permission. The step sends
`POST /api/node/{hostname}/ntp`.

## Example

Refer to
[`examples/operations/ntp.go`](https://github.com/osapi-io/osapi-orchestrator/blob/main/examples/operations/ntp.go).
