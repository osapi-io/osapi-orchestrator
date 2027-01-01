# ServiceUpdate

Deploy a new unit file for a service.

Writes the object, or the content of the input, as the unit file of a service
that osapi deployed, then reloads systemd when the file changed. A service that
osapi did not deploy is not found.

## Usage

```go
step := o.ServiceUpdate("web-01", input)
```

## Parameters

| Parameter | Type                       | Description                                                   |
| --------- | -------------------------- | ------------------------------------------------------------- |
| `target`  | `string`                   | Target host: `_any`, `_all`, a hostname, or a label selector. |
| `input`   | `osapi.ServiceUpdateInput` | Refer to `ServiceUpdateInput` below.                          |

### ServiceUpdateInput

| Field     | Type     | Description                                                                                                                                                                                                                                                                                   |
| --------- | -------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Name`    | `string` | The name of the path: the service, such as app for osapi-app.service. It names the item in the path.                                                                                                                                                                                          |
| `Content` | `string` | The whole unit file, at most 1 MiB, in place of an object; give it or object. Its resource directives, such as MemoryMax=, are the limits of the service. Its Slice= is not osapi.slice or a slice whose name starts with osapi-: a unit that osapi deploys runs outside the slices of osapi. |
| `Object`  | `string` | The object that holds the unit file, from osapi client file upload; give it or content.                                                                                                                                                                                                       |

## Result

Each host answers with one `osapi.ServiceResult` row. A list answers with one
row for each item.

```go
var row osapi.ServiceResult
err := report.Decode("update-service", &row)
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
`PUT /api/node/{hostname}/service/{name}`.

## Example

Refer to
[`examples/operations/service.go`](https://github.com/osapi-io/osapi-orchestrator/blob/main/examples/operations/service.go).
