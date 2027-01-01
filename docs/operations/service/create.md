# ServiceCreate

Deploy a service.

Gets the object from the object store, or takes the content of the input, and
writes it as the unit file of the service, such as
/etc/systemd/system/osapi-app.service for app, then reloads systemd. A name that
ends in @, such as app@, is a template unit, osapi-app@.service, which systemd
starts only as an instance. A name that ends in .socket, such as app.socket, is
a socket unit, osapi-app.socket, which systemd listens on and starts its service
from when a client connects. A name that ends in .timer, such as app.timer, is a
timer unit, osapi-app.timer, which starts its service at the times of its
calendar. A unit file at that path that osapi did not write, such as the agent's
own osapi-agent.service, is refused. A unit file that already has the content
does not change. The service does not start: start and enable are their own
actions.

## Usage

```go
step := o.ServiceCreate("web-01", input)
```

## Parameters

| Parameter | Type                       | Description                                                   |
| --------- | -------------------------- | ------------------------------------------------------------- |
| `target`  | `string`                   | Target host: `_any`, `_all`, a hostname, or a label selector. |
| `input`   | `osapi.ServiceCreateInput` | Refer to `ServiceCreateInput` below.                          |

### ServiceCreateInput

| Field     | Type     | Description                                                                                                                                                                                                                                                                                   |
| --------- | -------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Content` | `string` | The whole unit file, at most 1 MiB, in place of an object; give it or object. Its resource directives, such as MemoryMax=, are the limits of the service. Its Slice= is not osapi.slice or a slice whose name starts with osapi-: a unit that osapi deploys runs outside the slices of osapi. |
| `Name`    | `string` | The service, such as app for osapi-app.service. It does not start with a dash.                                                                                                                                                                                                                |
| `Object`  | `string` | The object that holds the unit file, from osapi client file upload; give it or content.                                                                                                                                                                                                       |

## Result

Each host answers with one `osapi.ServiceResult` row. A list answers with one
row for each item.

```go
var row osapi.ServiceResult
err := report.Decode("create-service", &row)
```

| Field      | Type              | Description                                                                                                                                                                                                                                                                                                                                                          |
| ---------- | ----------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Changed`  | `bool`            | Whether the host changed.                                                                                                                                                                                                                                                                                                                                            |
| `Error`    | `string`          | Error message if the agent failed.                                                                                                                                                                                                                                                                                                                                   |
| `Hostname` | `string`          | Hostname of the agent that produced this result.                                                                                                                                                                                                                                                                                                                     |
| `Name`     | `string`          | The service.                                                                                                                                                                                                                                                                                                                                                         |
| `Status`   | `types.RowStatus` | What happened on the host. ok: it ran and succeeded. failed: it ran and did not succeed. skipped: the OS family of the host does not support it. not_found: a read found no item, which is not a failure. timeout: the host did not answer, so nobody knows if it ran. pending: a change that can cut the host off ran, and waits for the confirm of the controller. |

## Permissions

The token must have the `service:write` permission. The step sends
`POST /api/node/{hostname}/service`.

## Example

Refer to
[`examples/operations/service.go`](https://github.com/osapi-io/osapi-orchestrator/blob/main/examples/operations/service.go).
