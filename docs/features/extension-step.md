# Extension step

A step of an extension calls a method of an extension on hosts.
`osapi extension generate` writes one for each method of each behavior of an
extension ([The generated step](#the-generated-step)). Each uses `HostStep`, as
each built-in host step does. Thus a step of an extension has the same rules as
a built-in step:

- It has the kind of its call: `Read`, `Write` or `UnsafeWrite`. A read of one
  host that finds no item gives a host result of the status `not_found`, not a
  failure. `Retry` runs an `UnsafeWrite` again only with `RetryUnsafe`.
- It has one host result for each row of the call. `Decode` reads a row into the
  row type of the call.
- It gets a name as a built-in step does: `create-backup`, then
  `create-backup-2`.

## Usage

```go
backups := &BackupService{client: o.Client()}

orchestrator.HostStep(
    o, "create-backup", orchestrator.UnsafeWrite,
    "_all", BackupCreateInput{Name: "nightly"}, backups.Create,
)
```

## Parameters

| Parameter | Type                   | What it is                                                  |
| --------- | ---------------------- | ----------------------------------------------------------- |
| `o`       | `*Orchestrator`        | The orchestrator of the plan                                |
| `name`    | `string`               | The name of the step                                        |
| `kind`    | `StepKind`             | `Read`, `Write` or `UnsafeWrite`                            |
| `target`  | `string`               | `_any`, `_all`, a hostname or a label, as [Targeting][tgt]  |
| `input`   | `In`                   | The input of the call                                       |
| `call`    | `HostCall[In, P, Out]` | The SDK call, which answers with one row of `Out` each host |

## The SDK call

A `HostCall[In, P, Out]` has the signature of a method of a service of the SDK:

```go
func(ctx context.Context, target string, input In, params P) (*osapi.Response[osapi.Collection[Out]], error)
```

`P` is the type of the optional parameters of the call, such as
`osapi.HostnameUpdateParams`. A call with no optional parameters uses
`struct{}`. The step sends the zero value of `P`. Thus the call waits for the
rows of its hosts.

A call of an extension uses the transport of the SDK client. Make it with
`o.Client()`, the client of the plan. Then the step uses the same client, the
same transport and the same token as each other step. A method of the SDK is a
`HostCall` too: `HostnameUpdate` is
`HostStep(o, "update-hostname", Write, target, input, o.Client().Hostname.Update)`.

## The generated step

`osapi extension generate` writes the package `gen/step` of an extension module.
It has a step function for each method of each behavior with an API, with the
shape of a built-in step. The name is the Go name of the behavior and the
method, such as `AcmeHelloGet` for the method `get` of `acme.hello`. A plan
calls it as it calls a built-in step:

```go
import (
    "example.com/acme/gen/step"
    "example.com/acme/hello"
)

step.AcmeHelloGet(o, "_all", hello.GetInput{}).After(health)
```

- Its input is the input type of the method, such as `hello.GetInput`.
- The step of a list also takes its params, such as `step.AcmeItemListParams`:
  `Limit`, and `Match` when the items have a field that the match reads. The
  zero value of each leaves it out.
- Its kind comes from the method. A read is `Read`. A write that changes the
  host each time, or that takes the host down, is `UnsafeWrite`. Each other
  write is `Write`.
- Its name is `<method>-<behavior>`, such as `get-acme.hello`.
- Each host row decodes into the row type of the gen package of the behavior,
  such as `gen.AcmeHelloEntry`.

The module requires osapi-orchestrator, because `gen/step` imports it. Generate
the module again after each change to a behavior, with the osapi that the module
requires.

## A step function of your own

For a call that osapi does not generate, write the step function with
`HostStep`, with the shape of a built-in step:

```go
func BackupCreate(
    o *orchestrator.Orchestrator,
    target string,
    input BackupCreateInput,
) *orchestrator.Step {
    backups := &BackupService{client: o.Client()}

    return orchestrator.HostStep(
        o, "create-backup", orchestrator.UnsafeWrite, target, input, backups.Create,
    )
}

BackupCreate(o, "_all", BackupCreateInput{Name: "nightly"}).After(health)
```

## Result

Each host row decodes into the row type of the call:

```go
for _, hr := range report.HostResults("create-backup") {
    var row BackupResult
    if err := hr.Decode(&row); err != nil {
        return err
    }
    fmt.Println(row.Hostname, row.Path)
}
```

## Example

Refer to
[`examples/features/extension-step.go`](https://github.com/osapi-io/osapi-orchestrator/blob/main/examples/features/extension-step.go)
for a complete example. It has no extension module, so it writes the call of the
extension `acme.backup` and its step function by hand.

[tgt]: ../../README.md#-targeting
