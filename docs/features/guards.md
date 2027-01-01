# Guards

A guard decides if a step runs. It uses conditions that the plan finds when it
runs.

A step can have more than one guard. The step runs only when each guard returns
true. The first guard that returns false gives the skip reason. Thus
`OnlyIfAllChanged().When(...)` needs both conditions, and the second call does
not replace the first.

After a dependency fails, the plan skips each step that depends on it, also a
step with guards. The failure guards are the exception: `OnlyIfFailed`,
`OnlyIfAnyHostFailed` and `OnlyIfAllHostsFailed` run after a failed dependency.
Their other guards still apply.

A step that a guard skipped is not a failure. So a step that depends on it still
runs. The skipped step only gave it no result: its `Changed` is false and
`Decode` of it returns an error. To run a step only when its dependency did
work, give the step `OnlyIfChanged`. A step that depends on a step skipped
because its own dependency failed is skipped too.

## When

`When` takes a predicate function. The function receives the results of the
steps that ran before. The step runs only if the predicate returns true:

```go
o.CommandExec("_any", osapi.CommandExecInput{Command: "whoami"}).
    After(hostname).
    When(func(r orchestrator.Results) bool {
        var h osapi.HostnameEntry
        if err := r.Decode("get-hostname", &h); err != nil {
            return false
        }
        return h.Hostname != ""
    })
```

## WhenFact

`WhenFact` is a special guard. It examines the agent facts from an `AgentList`
step. It takes that step, and makes this step run after it:

```go
agents := o.AgentList()

o.CommandShell(target, osapi.CommandShellInput{Command: "apt-get update -qq"}).
    WhenFact(agents, func(a osapi.AgentInfo) bool {
        return a.OSInfo.Distribution == "Ubuntu"
    })
```

## OnlyIfChanged

Skip the step if no dependency reported a change. Refer to
[OnlyIfChanged](only-if-changed.md).

## OnlyIfAllChanged

Skip the step if one or more dependencies reported no change. All dependencies
must report a change. The guard uses the `Changed` bool. Thus a broadcast with a
partial failure (Status=Failed, Changed=true) counts as changed:

```go
step.OnlyIfAllChanged()
```

## OnlyIfFailed

Skip the step if no dependency has `Status == Failed`:

```go
deploy := o.CommandExec("_all", osapi.CommandExecInput{Command: "deploy.sh"}).
    Named("deploy").
    OnError(orchestrator.Continue)

o.CommandExec("_any", osapi.CommandExecInput{Command: "cleanup.sh"}).
    Named("cleanup").
    After(deploy).
    OnlyIfFailed()
```

`OnlyIfFailed` reads the status of its direct dependencies only. A dependency
that the plan skipped, because its own dependency failed, has the status
`Skipped`, not `Failed`. Thus a cleanup step after it does not run. Put the
cleanup step after the step that can fail.

## Broadcast guards

In a broadcast operation (`_all`, label selectors), each host can succeed, fail,
or report a change on its own. The host-level guards examine the `HostResults`
of the dependencies:

| Method                  | Semantics                                                         |
| ----------------------- | ----------------------------------------------------------------- |
| `OnlyIfAnyHostFailed`   | Any host in any dependency failed (refer to the next section)     |
| `OnlyIfAllHostsFailed`  | Every host in every dependency failed (refer to the next section) |
| `OnlyIfAnyHostSkipped`  | Any host in any dependency has `Status == "skipped"`              |
| `OnlyIfAnyHostChanged`  | Any host in any dependency has `Changed == true`                  |
| `OnlyIfAllHostsChanged` | Every host in every dependency has `Changed == true`              |

### Skipped, not found, pending and failed

- **Skipped** (`Status == "skipped"`) means that the host does not support the
  operation (for example, `ErrUnsupported` on Darwin). This is NOT an error. It
  shows that the host cannot do the operation.
- **Not found** (`Status == "not_found"`) means that a read found no item on the
  host, for example a service that the host does not have. A read step of one
  host gets it from a 404 with the reason `not_found` too. This is NOT an error.
  Only a read, a get or a list, gives it: a write or an action on an item that
  is not there fails.
- **Pending** (`Status == "pending"`) means that a change that can cut the host
  off, such as a DNS or an interface write, ran and waits for the controller to
  confirm it. The rescue on the host rolls it back when no confirm comes. Its
  `Error` tells when the rescue starts. This is NOT an error.
- **Failed** (`Status == "failed"`) means that the agent tried the operation and
  got an error. This IS an error.
- **Timeout** (`Status == "timeout"`) means that the host did not answer, so
  nobody knows whether the operation ran there. This IS an error.
- The two failure guards count a host as failed if its `Status` is `failed` or
  `timeout`. They also count a host as failed if its `Error` is not empty and
  its `Status` is not `skipped`, `not_found` or `pending`.
- Thus a skipped, not found or pending host never triggers a failure guard, even
  if it has an `Error`.

Special cases:

- If the step has no dependencies, all guards return false.
- If a dependency has no `HostResults` (unicast), `OnlyIfAny*` skips that
  dependency and `OnlyIfAll*` returns false.

### Example

```go
deploy := o.CommandExec("_all", osapi.CommandExecInput{Command: "deploy.sh"}).
    Named("deploy").
    OnError(orchestrator.Continue)

// Run cleanup only if at least one host reported an error.
o.CommandExec("_any", osapi.CommandExecInput{Command: "cleanup.sh"}).
    Named("cleanup").
    After(deploy).
    OnlyIfAnyHostFailed()

// Verify only if every host reported a change.
o.CommandExec("_all", osapi.CommandExecInput{Command: "verify.sh"}).
    Named("verify").
    After(deploy).
    OnlyIfAllHostsChanged()
```

## Guard reference

### Task-level guards

| Method             | Inspects        | Trigger condition                      |
| ------------------ | --------------- | -------------------------------------- |
| `OnlyIfChanged`    | `Changed` bool  | One or more dependencies changed       |
| `OnlyIfAllChanged` | `Changed` bool  | All dependencies changed               |
| `OnlyIfFailed`     | `Status` field  | One or more dependencies failed        |
| `When`             | Custom function | The predicate returns true             |
| `WhenFact`         | Agent facts     | The predicate matches the target agent |

### Host-level guards (broadcast)

| Method                  | Inspects                                | Trigger condition              |
| ----------------------- | --------------------------------------- | ------------------------------ |
| `OnlyIfAnyHostFailed`   | `HostResult.Status`, `HostResult.Error` | One or more hosts failed       |
| `OnlyIfAllHostsFailed`  | `HostResult.Status`, `HostResult.Error` | All hosts failed               |
| `OnlyIfAnyHostSkipped`  | `HostResult.Status`                     | One or more hosts were skipped |
| `OnlyIfAnyHostChanged`  | `HostResult.Changed`                    | One or more hosts changed      |
| `OnlyIfAllHostsChanged` | `HostResult.Changed`                    | All hosts changed              |

## Example

Refer to
[`examples/features/guards.go`](https://github.com/osapi-io/osapi-orchestrator/blob/main/examples/features/guards.go),
[`examples/features/when-fact.go`](https://github.com/osapi-io/osapi-orchestrator/blob/main/examples/features/when-fact.go),
and
[`examples/features/broadcast-guards.go`](https://github.com/osapi-io/osapi-orchestrator/blob/main/examples/features/broadcast-guards.go)
for complete examples.
