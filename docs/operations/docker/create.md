# DockerCreate

Create a container.

Runs docker create, which pulls the image when the host does not have it. Its
permission is docker:write, which only the admin role gets: a container that
names a command and a bind mount of / runs as root on the host. A host whose
enabled list does not name command refuses a create with a command or a bind
mount, as it refuses a command. The environment goes on docker's standard input,
not in its arguments, which each user of the host can read. auto_start starts
the container once it is made. A container of the name that the host has already
is not made again, and reports changed: false.

## Usage

```go
step := o.DockerCreate("web-01", input)
```

## Parameters

| Parameter | Type                      | Description                                                   |
| --------- | ------------------------- | ------------------------------------------------------------- |
| `target`  | `string`                  | Target host: `_any`, `_all`, a hostname, or a label selector. |
| `input`   | `osapi.DockerCreateInput` | Refer to `DockerCreateInput` below.                           |

### DockerCreateInput

| Field               | Type                | Description                                                                                                                                     |
| ------------------- | ------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------- |
| `AutoStart`         | `bool`              | Start the container once it is created.                                                                                                         |
| `Command`           | `[]string`          | The command, in place of the image's own. A record keeps only the length and the SHA-256 of its JSON.                                           |
| `ContainerHostname` | `string`            | The hostname inside the container. Each label, between the dots, has 1 to 63 letters, digits and dashes, and does not start or end with a dash. |
| `DNS`               | `[]string`          | The DNS servers of the container.                                                                                                               |
| `Env`               | `map[string]string` | The environment variables of the container. A secret: a reference, secret://<vault>/<key>, or the value.                                        |
| `Image`             | `string`            | The image to run, such as alpine:3.20; docker pulls it when the host does not have it.                                                          |
| `Limits`            | `types.Limits`      | Limits is the property limits.                                                                                                                  |
| `Name`              | `string`            | The container's name.                                                                                                                           |
| `Ports`             | `[]string`          | The published ports, each host:container, such as 8080:80.                                                                                      |
| `Volumes`           | `[]string`          | The bind mounts, each host:container, such as /srv/data:/data.                                                                                  |

## Result

Each host answers with one `osapi.DockerResult` row. A list answers with one row
for each item.

```go
var row osapi.DockerResult
err := report.Decode("create-docker", &row)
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

## Retries

A second run is not the same as one run. So `Retry` does not run this step again
unless the step adds `RetryUnsafe`.

## Permissions

The token must have the `docker:write` permission. The step sends
`POST /api/node/{hostname}/docker`.

## Example

Refer to
[`examples/operations/docker.go`](https://github.com/osapi-io/osapi-orchestrator/blob/main/examples/operations/docker.go).
