# vyos_bfd_peer

<!-- cmd/gen makes this file. Do not change it. -->

Configures BFD peer to listen and talk to.

VyOS path: `protocols bfd peer {address}`

## Import

```bash
tofu import vyos_bfd_peer.example '<address>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `address` | string, required | Configures BFD peer to listen and talk to. A change replaces the resource. Rule: the VyOS format ip-address. |
| `echo_mode` | bool | Enables the echo transmission mode. |
| `interval_echo_interval` | number | Echo receive transmission interval. Rule: the range 10 to 60000. |
| `interval_multiplier` | number | Multiplier to determine packet loss. Rule: the range 2 to 255. VyOS default: `3`. |
| `interval_receive` | number | Minimum interval of receiving control packets. Rule: the range 10 to 60000. VyOS default: `300`. |
| `interval_transmit` | number | Minimum interval of transmitting control packets. Rule: the range 10 to 60000. VyOS default: `300`. |
| `minimum_ttl` | number | Expect packets with at least this TTL. Rule: the range 1 to 254. |
| `multihop` | bool | Allow this BFD peer to not be directly connected. |
| `passive` | bool | Do not attempt to start sessions. |
| `profile` | string | Use settings from BFD profile. |
| `shutdown` | bool | Disable this peer. |
| `source_address` | string | Local address to bind our peer listener to. Rule: the VyOS format ip-address. |
| `source_interface` | string | Interface to use. |
| `vrf` | string | VRF instance name. Rule: VRF instance name must be 15 characters or less and can not be named as regular network interfaces. A name must starts from a letter. |
