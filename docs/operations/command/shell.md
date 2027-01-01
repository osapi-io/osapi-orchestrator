# CommandShell

Run a command line through /bin/sh -c.

Runs the command line through /bin/sh -c, so pipes, redirects and variables
work. It answers as exec does. Its permission is command:shell, apart from
exec's command:execute: a token that may run a program may not open a shell.
Only the admin role gets it. The audit entry and the answer of job get and job
list keep only the length and the SHA-256 of the command line.

## Usage

```go
step := o.CommandShell("web-01", input)
```

## Parameters

| Parameter | Type                      | Description                                                   |
| --------- | ------------------------- | ------------------------------------------------------------- |
| `target`  | `string`                  | Target host: `_any`, `_all`, a hostname, or a label selector. |
| `input`   | `osapi.CommandShellInput` | Refer to `CommandShellInput` below.                           |

### CommandShellInput

| Field     | Type     | Description                                                                                                                                                                                                                                     |
| --------- | -------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Command` | `string` | The command line, which /bin/sh -c reads, such as ls -la /tmp \| grep log; its JSON is at most 55 KiB. A record keeps only its length and its SHA-256. Each @fact. reference in it names a fact key of one value: a string, a number or a bool. |
| `Cwd`     | `string` | The directory to run it in, an absolute path; / when empty; its JSON is at most 4 KiB.                                                                                                                                                          |
| `Timeout` | `int`    | Seconds to let it run before it is stopped, up to 300; 30 when 0.                                                                                                                                                                               |

## Result

Each host answers with one `osapi.CommandResult` row. A list answers with one
row for each item.

```go
var row osapi.CommandResult
err := report.Decode("shell-<first word>", &row)
```

| Field        | Type              | Description                                                                                                                                                                                                                                                                                                                                                          |
| ------------ | ----------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Changed`    | `bool`            | Whether the host changed: true, since a command can change anything.                                                                                                                                                                                                                                                                                                 |
| `DurationMS` | `int64`           | How long it ran, in milliseconds.                                                                                                                                                                                                                                                                                                                                    |
| `Error`      | `string`          | Error message if the agent failed.                                                                                                                                                                                                                                                                                                                                   |
| `ExitCode`   | `int`             | Its exit code.                                                                                                                                                                                                                                                                                                                                                       |
| `Hostname`   | `string`          | Hostname of the agent that produced this result.                                                                                                                                                                                                                                                                                                                     |
| `Status`     | `types.RowStatus` | What happened on the host. ok: it ran and succeeded. failed: it ran and did not succeed. skipped: the OS family of the host does not support it. not_found: a read found no item, which is not a failure. timeout: the host did not answer, so nobody knows if it ran. pending: a change that can cut the host off ran, and waits for the confirm of the controller. |
| `Stderr`     | `string`          | What it wrote to standard error.                                                                                                                                                                                                                                                                                                                                     |
| `Stdout`     | `string`          | What it wrote to standard output.                                                                                                                                                                                                                                                                                                                                    |

## Retries

A second run is not the same as one run. So `Retry` does not run this step again
unless the step adds `RetryUnsafe`.

A non-zero exit code fails the host, so guards such as `OnlyIfAnyHostFailed` see
it.

## Permissions

The token must have the `command:shell` permission. The step sends
`POST /api/node/{hostname}/command/shell`.

## Example

Refer to
[`examples/features/only-if-changed.go`](https://github.com/osapi-io/osapi-orchestrator/blob/main/examples/features/only-if-changed.go).
