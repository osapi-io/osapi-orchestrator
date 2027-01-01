# DockerStart

Start a container.

Runs docker start. A container that runs already reports changed: false, and one
that the host does not have is not found.

## Usage

```go
step := o.DockerStart("web-01", name)
```

## Parameters

| Parameter | Type     | Description                                                   |
| --------- | -------- | ------------------------------------------------------------- |
| `target`  | `string` | Target host: `_any`, `_all`, a hostname, or a label selector. |
| `name`    | `string` | The name of the item.                                         |

## Result

Each host answers with one `osapi.DockerResult` row. A list answers with one row
for each item.

```go
var row osapi.DockerResult
err := report.Decode("start-docker", &row)
```

| Field      | Type              | Description                                                                                                                                                                                                                                                                                                                                                          |
| ---------- | ----------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Changed`  | `bool`            | Whether the host changed.                                                                                                                                                                                                                                                                                                                                            |
| `Error`    | `string`          | Error message if the agent failed.                                                                                                                                                                                                                                                                                                                                   |
| `Hostname` | `string`          | Hostname of the agent that produced this result.                                                                                                                                                                                                                                                                                                                     |
| `ID`       | `string`          | The container's full ID, for create.                                                                                                                                                                                                                                                                                                                                 |
| `Limits`   | `types.Limits`    | Limits is the property limits.                                                                                                                                                                                                                                                                                                                                       |
| `Name`     | `string`          | The container.                                                                                                                                                                                                                                                                                                                                                       |
| `Status`   | `types.RowStatus` | What happened on the host. ok: it ran and succeeded. failed: it ran and did not succeed. skipped: the OS family of the host does not support it. not_found: a read found no item, which is not a failure. timeout: the host did not answer, so nobody knows if it ran. pending: a change that can cut the host off ran, and waits for the confirm of the controller. |

## Permissions

The token must have the `docker:execute` permission. The step sends
`POST /api/node/{hostname}/docker/{name}/start`.

## Example

Refer to
[`examples/operations/docker.go`](https://github.com/osapi-io/osapi-orchestrator/blob/main/examples/operations/docker.go).
