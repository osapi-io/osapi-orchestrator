# DockerGet

Get one container.

Reads one container by its name, its ID or the start of its ID. A container that
the host does not have is not found.

## Usage

```go
step := o.DockerGet("web-01", name)
```

## Parameters

| Parameter | Type     | Description                                                   |
| --------- | -------- | ------------------------------------------------------------- |
| `target`  | `string` | Target host: `_any`, `_all`, a hostname, or a label selector. |
| `name`    | `string` | The name of the item.                                         |

## Result

Each host answers with one `osapi.DockerEntry` row. A list answers with one row
for each item.

```go
var row osapi.DockerEntry
err := report.Decode("get-docker", &row)
```

| Field       | Type              | Description                                                                                                                                                                                                                                                                                                                                                          |
| ----------- | ----------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Created`   | `string`          | When it was created, RFC 3339.                                                                                                                                                                                                                                                                                                                                       |
| `EnvNames`  | `[]string`        | The names of its environment variables; osapi never reads their values.                                                                                                                                                                                                                                                                                              |
| `Error`     | `string`          | Error message if the agent failed.                                                                                                                                                                                                                                                                                                                                   |
| `Health`    | `string`          | The state of its health check: healthy, unhealthy or starting; empty without one.                                                                                                                                                                                                                                                                                    |
| `Hostname`  | `string`          | Hostname of the agent that produced this result.                                                                                                                                                                                                                                                                                                                     |
| `ID`        | `string`          | The container's full ID.                                                                                                                                                                                                                                                                                                                                             |
| `Image`     | `string`          | The image it runs.                                                                                                                                                                                                                                                                                                                                                   |
| `Limits`    | `types.Limits`    | Limits is the property limits.                                                                                                                                                                                                                                                                                                                                       |
| `Mounts`    | `[]string`        | The mounts, source:destination, with :ro when read only.                                                                                                                                                                                                                                                                                                             |
| `Name`      | `string`          | The container's name.                                                                                                                                                                                                                                                                                                                                                |
| `Networks`  | `[]string`        | The networks, with the container's address and gateway on each.                                                                                                                                                                                                                                                                                                      |
| `OomKilled` | `bool`            | Whether docker recorded an OOM kill in it since its last start: the kernel stopped a process of it because it used more memory than it can have.                                                                                                                                                                                                                     |
| `Ports`     | `[]string`        | The published ports, host:port->container port.                                                                                                                                                                                                                                                                                                                      |
| `State`     | `string`          | running, exited, created, paused or restarting.                                                                                                                                                                                                                                                                                                                      |
| `Status`    | `types.RowStatus` | What happened on the host. ok: it ran and succeeded. failed: it ran and did not succeed. skipped: the OS family of the host does not support it. not_found: a read found no item, which is not a failure. timeout: the host did not answer, so nobody knows if it ran. pending: a change that can cut the host off ran, and waits for the confirm of the controller. |
| `Summary`   | `string`          | What docker says of its state, such as Up 2 minutes.                                                                                                                                                                                                                                                                                                                 |
| `Truncated` | `bool`            | True when the host had more items that match than the limit: give a match, or a larger limit.                                                                                                                                                                                                                                                                        |

## Permissions

The token must have the `docker:read` permission. The step sends
`GET /api/node/{hostname}/docker/{name}`.

## Example

Refer to
[`examples/operations/docker.go`](https://github.com/osapi-io/osapi-orchestrator/blob/main/examples/operations/docker.go).
