# FileUpload

Uploads file content to the NATS Object Store through the OSAPI REST API. The
operation returns the object name. Later
[NodeFileUpdate](../../node-file/update.md) steps use this name. The operation
is a wrapper that uses `TaskFunc` to call the file upload API directly.

## Usage

```go
step := o.FileUpload(
    "app-config.yaml",
    "raw",
    []byte("server:\n  port: 8080\n"),
)
```

To upload each time, also if the content did not change:

```go
step := o.FileUpload(
    "app-config.yaml",
    "raw",
    []byte("server:\n  port: 8080\n"),
    orchestrator.WithForce(),
)
```

## Parameters

| Parameter     | Type                | Description                                               |
| ------------- | ------------------- | --------------------------------------------------------- |
| `name`        | `string`            | The object name for the stored file.                      |
| `contentType` | `types.ContentType` | The content type: `"raw"` or `"template"`.                |
| `data`        | `[]byte`            | The raw file content to upload.                           |
| `opts`        | `...UploadOption`   | Optional. Use `WithForce()` to replace the object always. |

## Result type

```go
var result osapi.FileUploadResponse
err := results.Decode("upload-file", &result)
```

| Field         | Type     | Description                                         |
| ------------- | -------- | --------------------------------------------------- |
| `Name`        | `string` | The name of the object in the Object Store.         |
| `SHA256`      | `string` | The SHA-256 hash of the uploaded content.           |
| `Size`        | `int`    | The size of the uploaded content (bytes).           |
| `Changed`     | `bool`   | `true` if the operation changed the stored content. |
| `ContentType` | `string` | The content type of the uploaded file.              |

## Idempotency

**Idempotent by default.** The SDK sends the SHA-256 hash of the content with
the upload. If the stored object has the same hash, the controller does not read
the content, and the result has `Changed: false`. Other content under the same
name is a conflict. To replace the object always, use `WithForce()`. It also
creates the object when the name is new.

To control the check yourself, use [FileChanged](changed.md) with
`OnlyIfChanged`:

```go
check := o.FileChanged("config.yaml", data)
o.FileUpload("config.yaml", "raw", data).
    After(check).
    OnlyIfChanged()
```

## Permissions

The token must have the `file:write` permission.

## Example

Refer to
[`examples/operations/file-deploy.go`](https://github.com/osapi-io/osapi-orchestrator/blob/main/examples/operations/file-deploy.go)
for a complete example.
