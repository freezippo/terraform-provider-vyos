# vyos_bfd_profile

<!-- cmd/gen makes this file. Do not change it. -->

Configure BFD profile used by individual peer.

VyOS path: `protocols bfd profile {name}`

## Import

```bash
tofu import vyos_bfd_profile.example '<name>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `name` | string, required | Configure BFD profile used by individual peer. A change replaces the resource. Rule: the pattern ^(?:[-_a-zA-Z0-9]{1,32})$. |
| `echo_mode` | bool | Enables the echo transmission mode. |
| `interval_echo_interval` | number | Echo receive transmission interval. Rule: the range 10 to 60000. |
| `interval_multiplier` | number | Multiplier to determine packet loss. Rule: the range 2 to 255. VyOS default: `3`. |
| `interval_receive` | number | Minimum interval of receiving control packets. Rule: the range 10 to 60000. VyOS default: `300`. |
| `interval_transmit` | number | Minimum interval of transmitting control packets. Rule: the range 10 to 60000. VyOS default: `300`. |
| `minimum_ttl` | number | Expect packets with at least this TTL. Rule: the range 1 to 254. |
| `passive` | bool | Do not attempt to start sessions. |
| `shutdown` | bool | Disable this peer. |
