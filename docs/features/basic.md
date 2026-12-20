# Basic DAG

This is the simplest orchestrator pattern. Make a plan with steps in an order,
then run the plan.

## Usage

```go
o := orchestrator.New(url, token)

health := o.HealthCheck()
o.HostnameGet("_any").After(health)

report, err := o.Run(ctx)
```

`.After()` connects the steps into a directed acyclic graph. The orchestrator
finds the order of the dependencies and runs the steps one level at a time.

## Client options

`New` makes the SDK client that each step and `Discover` use.
`WithClientOptions` passes options of the SDK to it. Use it to set the HTTP
transport or the logger of the client:

```go
o := orchestrator.New(
    url,
    token,
    orchestrator.WithClientOptions(osapi.WithHTTPTransport(transport)),
)
```

A test can give a transport that answers with no controller.

## Example

Refer to
[`examples/features/basic.go`](https://github.com/osapi-io/osapi-orchestrator/blob/main/examples/features/basic.go)
for a complete example.
