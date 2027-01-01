# SysctlCreate

Manage a kernel parameter and apply it.

Writes osapi-net.ipv4.ip_forward.conf for net.ipv4.ip_forward to
behaviors.sysctl.dir, /etc/sysctl.d by default, and sets it with sysctl -w. Root
does both, in the privileged steps of sysctl, which refuse the parameters that
make the kernel run a program as root, such as kernel.core_pattern. To set a
kernel parameter is root equivalent. A network parameter that can cut the host
off from osapi, such as net.ipv6.conf.all.forwarding, is a pending change: when
the controller does not confirm it in time, the rescue puts back the file and
the value of the kernel. These keys are pending: net.ipv[46].conf.*.forwarding,
net.ipv[46].conf.*.accept_redirects, net.ipv4.conf.*.secure_redirects,
net.ipv4.conf.*.send_redirects, net.ipv4.conf.*.rp_filter,
net.ipv4.conf.*.arp\_*, net.ipv6.conf.*.disable_ipv6,
net.ipv6.conf.*.accept_ra*, net.ipv6.conf.*.autoconf,
net.ipv6.conf.*.addr_gen_mode, net.ipv6.conf.\*.hop_limit,
net.ipv4.ip_default_ttl. The file keeps the value that the kernel had before
osapi first set the parameter, on a # Before: line. A delete puts that value
back. It fails when sysctl -w fails, because the value is not set. A second run
with the same value changes nothing and reports changed: false. If the kernel
has a different value, for example after a failed apply, it applies the value
again.

## Usage

```go
step := o.SysctlCreate("web-01", input)
```

## Parameters

| Parameter | Type                      | Description                                                   |
| --------- | ------------------------- | ------------------------------------------------------------- |
| `target`  | `string`                  | Target host: `_any`, `_all`, a hostname, or a label selector. |
| `input`   | `osapi.SysctlCreateInput` | Refer to `SysctlCreateInput` below.                           |

### SysctlCreateInput

| Field   | Type     | Description                                                                                                                                                                                                                                                                                                                                                                                      |
| ------- | -------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `Key`   | `string` | Parameter name, such as net.ipv4.ip_forward. osapi does not set a parameter that makes the kernel run a program as root, or that weakens a defense of the host: kernel.core_pattern, kernel.modprobe, kernel.usermodehelper.*, kernel.poweroff_cmd, kernel.hotplug, fs.binfmt_misc.*, kernel.yama.ptrace_scope, kernel.randomize_va_space, vm.mmap_min_addr, fs.protected\_\*, fs.suid_dumpable. |
| `Value` | `string` | Value to set.                                                                                                                                                                                                                                                                                                                                                                                    |

## Result

Each host answers with one `osapi.SysctlMutationResult` row. A list answers with
one row for each item.

```go
var row osapi.SysctlMutationResult
err := report.Decode("create-sysctl", &row)
```

| Field      | Type              | Description                                                                                                                                                                                                                                                                                                                                                          |
| ---------- | ----------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Changed`  | `bool`            | Whether the host changed.                                                                                                                                                                                                                                                                                                                                            |
| `Error`    | `string`          | Error message if the agent failed.                                                                                                                                                                                                                                                                                                                                   |
| `Hostname` | `string`          | Hostname of the agent that produced this result.                                                                                                                                                                                                                                                                                                                     |
| `Key`      | `string`          | Parameter name.                                                                                                                                                                                                                                                                                                                                                      |
| `Status`   | `types.RowStatus` | What happened on the host. ok: it ran and succeeded. failed: it ran and did not succeed. skipped: the OS family of the host does not support it. not_found: a read found no item, which is not a failure. timeout: the host did not answer, so nobody knows if it ran. pending: a change that can cut the host off ran, and waits for the confirm of the controller. |

## Permissions

The token must have the `sysctl:write` permission. The step sends
`POST /api/node/{hostname}/sysctl`.

## Example

Refer to
[`examples/operations/sysctl.go`](https://github.com/osapi-io/osapi-orchestrator/blob/main/examples/operations/sysctl.go).
