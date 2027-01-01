# DiskGet

Get the disk usage of the host.

Reads the size, the used space and the free space of each local filesystem, in
bytes: the mounts of /proc/mounts, with their sizes from df. Local is ext2,
ext3, ext4, xfs, btrfs, zfs, f2fs and bcachefs. Network and special filesystems
are left out. A device that is mounted at more than one path, such as a btrfs
filesystem with a subvolume at / and at /home, is one disk, at its shortest
path. A read in part, such as a btrfs allocation that the agent cannot read,
keeps the filesystems and gives the parts that failed as warnings.

## Usage

```go
step := o.DiskGet("web-01")
```

## Parameters

| Parameter | Type     | Description                                                   |
| --------- | -------- | ------------------------------------------------------------- |
| `target`  | `string` | Target host: `_any`, `_all`, a hostname, or a label selector. |

## Result

Each host answers with one `osapi.DiskEntry` row. A list answers with one row
for each item.

```go
var row osapi.DiskEntry
err := report.Decode("get-disk", &row)
```

| Field      | Type              | Description                                                                                                                                                                                                                                                                                                                                                          |
| ---------- | ----------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Disks`    | `[]Disk`          | Each local filesystem.                                                                                                                                                                                                                                                                                                                                               |
| `Error`    | `string`          | Error message if the agent failed.                                                                                                                                                                                                                                                                                                                                   |
| `Hostname` | `string`          | Hostname of the agent that produced this result.                                                                                                                                                                                                                                                                                                                     |
| `Status`   | `types.RowStatus` | What happened on the host. ok: it ran and succeeded. failed: it ran and did not succeed. skipped: the OS family of the host does not support it. not_found: a read found no item, which is not a failure. timeout: the host did not answer, so nobody knows if it ran. pending: a change that can cut the host off ran, and waits for the confirm of the controller. |
| `Warnings` | `[]string`        | The parts of the read that failed, when the host was read in part.                                                                                                                                                                                                                                                                                                   |

## Permissions

The token must have the `disk:read` permission. The step sends
`GET /api/node/{hostname}/disk`.

## Example

Refer to
[`examples/features/parallel.go`](https://github.com/osapi-io/osapi-orchestrator/blob/main/examples/features/parallel.go).
