# vyos_ntp

<!-- cmd/gen makes this file. Do not change it. -->

Network Time Protocol (NTP) configuration.

VyOS path: `service ntp`

## Import

```bash
tofu import vyos_ntp.example 'service ntp'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `allow_clients` | set of string | Allowed IP client addresses. |
| `interface` | string | Interface to use. |
| `leap_second` | string | Leap second behavior. Rule: the pattern ^(?:(ignore\|smear\|system\|timezone))$. VyOS default: `timezone`. |
| `listen_addresses` | set of string | Local IP addresses to listen on. |
| `server` | map of objects, required | Network Time Protocol (NTP) server. Key rule: the VyOS format ip-address or the VyOS format fqdn. See the section below. |
| `vrf` | string | VRF instance name. Rule: VRF instance name must be 15 characters or less and can not be named as regular network interfaces. A name must starts from a letter. |

### `server.<key>`

| Attribute | Type | Description |
|---|---|---|
| `noselect` | bool | Marks the server as unused. |
| `nts` | bool | Enable Network Time Security (NTS) for the server. |
| `pool` | bool | Associate with a number of remote servers. |
| `prefer` | bool | Marks the server as preferred. |
