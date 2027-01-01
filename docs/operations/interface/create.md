# InterfaceCreate

Configure a network interface.

Writes a netplan file of the interface's own, such as
/etc/netplan/osapi-osapi0.yaml for osapi0, under a netplan definition that is
the interface's own, and applies it. type is ethernet, the default, or dummy. An
ethernet is an interface the host has, in the netplan section that netplan
status gives for it: one the host does not have is not found. A dummy goes under
dummy-devices, and netplan apply makes it, so the host need not have it.
dummy-devices needs netplan 0.107 or later. dhcp4 and dhcp6 are false unless
given, so the interface has only the addresses given. An interface that a match
defines, such as cloud-init's all for en\*, is refused, because the config would
change each interface the match takes, now and later. On the families with
NetworkManager, the config goes in a profile of osapi of the interface, such as
osapi-osapi0 in /etc/NetworkManager/system-connections/osapi-osapi0.nmconnection
for osapi0, which nmcli connection load reads and nmcli connection up activates:
NetworkManager makes a dummy. A bridge, a bond and a VLAN keep the settings of
their kind. A profile of another type, or a port, is refused. An interface osapi
already configures does not change: update replaces its config. In a container
it reports skipped.

## Usage

```go
step := o.InterfaceCreate("web-01", input)
```

## Parameters

| Parameter | Type                         | Description                                                   |
| --------- | ---------------------------- | ------------------------------------------------------------- |
| `target`  | `string`                     | Target host: `_any`, `_all`, a hostname, or a label selector. |
| `input`   | `osapi.InterfaceCreateInput` | Refer to `InterfaceCreateInput` below.                        |

### InterfaceCreateInput

| Field         | Type                  | Description                                                                                                                            |
| ------------- | --------------------- | -------------------------------------------------------------------------------------------------------------------------------------- |
| `Name`        | `string`              | The name of the path: the interface, such as eth0, or a fact such as @fact.interface.primary. It names the item in the path.           |
| `Addresses`   | `[]string`            | The static addresses, in CIDR notation, such as 192.0.2.5/24. It needs a target of one host, not \_all or a label of more hosts.       |
| `DHCP4`       | `bool`                | Take an IPv4 address from DHCP.                                                                                                        |
| `DHCP6`       | `bool`                | Take an IPv6 address from DHCP.                                                                                                        |
| `Gateway4`    | `string`              | The IPv4 default gateway.                                                                                                              |
| `Gateway6`    | `string`              | The IPv6 default gateway.                                                                                                              |
| `MACAddress`  | `string`              | The MAC address to set. It needs a target of one host, not \_all or a label of more hosts.                                             |
| `MTU`         | `int`                 | The MTU, from 68 to 9000.                                                                                                              |
| `RescueAfter` | `string`              | How long the change stays pending before the rescue rolls it back, from 15s to 10m, such as 2m; agent.pending.rescue_after when empty. |
| `Type`        | `types.InterfaceType` | InterfaceType is the type of a network interface that osapi manages.                                                                   |
| `Wakeonlan`   | `bool`                | Turn on wake-on-LAN.                                                                                                                   |

## Result

Each host answers with one `osapi.InterfaceResult` row. A list answers with one
row for each item.

```go
var row osapi.InterfaceResult
err := report.Decode("create-interface", &row)
```

| Field      | Type              | Description                                                                                                                                                                                                                                                                                                                                                          |
| ---------- | ----------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Changed`  | `bool`            | Whether the host changed.                                                                                                                                                                                                                                                                                                                                            |
| `Error`    | `string`          | Error message if the agent failed.                                                                                                                                                                                                                                                                                                                                   |
| `Hostname` | `string`          | Hostname of the agent that produced this result.                                                                                                                                                                                                                                                                                                                     |
| `Name`     | `string`          | The interface.                                                                                                                                                                                                                                                                                                                                                       |
| `Status`   | `types.RowStatus` | What happened on the host. ok: it ran and succeeded. failed: it ran and did not succeed. skipped: the OS family of the host does not support it. not_found: a read found no item, which is not a failure. timeout: the host did not answer, so nobody knows if it ran. pending: a change that can cut the host off ran, and waits for the confirm of the controller. |

## Permissions

The token must have the `interface:write` permission. The step sends
`POST /api/node/{hostname}/interface/{name}`.

## Example

Refer to
[`examples/operations/interface.go`](https://github.com/osapi-io/osapi-orchestrator/blob/main/examples/operations/interface.go).
