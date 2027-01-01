# CommandExec

Run a program with its arguments.

Runs the program with its arguments, each one word, with no shell between them:
a ; or a | in an argument is that character. It answers with standard output and
standard error apart, the exit code and the duration. A program that exits
non-zero is a result, not an error. It runs as root through the root broker, on
a host whose enabled list names command (osapi agent privileged enable --name
command). Only the admin role may run it. The audit entry and the answer of job
get and job list keep only the length and the SHA-256 of the JSON of the
arguments.

## Usage

```go
step := o.CommandExec("web-01", input)
```

## Parameters

| Parameter | Type                     | Description                                                   |
| --------- | ------------------------ | ------------------------------------------------------------- |
| `target`  | `string`                 | Target host: `_any`, `_all`, a hostname, or a label selector. |
| `input`   | `osapi.CommandExecInput` | Refer to `CommandExecInput` below.                            |

### CommandExecInput

| Field     | Type       | Description                                                                                                                                 |
| --------- | ---------- | ------------------------------------------------------------------------------------------------------------------------------------------- |
| `Args`    | `[]string` | Its arguments, each one word, such as -la /tmp; their JSON is at most 55 KiB. A record keeps only the length and the SHA-256 of their JSON. |
| `Command` | `string`   | The program, a name on the PATH that systemd gives a service or a path, such as ls; its JSON is at most 4 KiB.                              |
| `Cwd`     | `string`   | The directory to run it in, an absolute path; / when empty; its JSON is at most 4 KiB.                                                      |
| `Timeout` | `int`      | Seconds to let it run before it is stopped, up to 300; 30 when 0.                                                                           |

## Result

Each host answers with one `osapi.CommandResult` row. A list answers with one
row for each item.

```go
var row osapi.CommandResult
err := report.Decode("run-<command>", &row)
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

The token must have the `command:execute` permission. The step sends
`POST /api/node/{hostname}/command/exec`.

## Example

Refer to
[`examples/features/only-if-changed.go`](https://github.com/osapi-io/osapi-orchestrator/blob/main/examples/features/only-if-changed.go).
