# vyos_interface_dummy

<!-- cmd/gen makes this file. Do not change it. -->

Dummy Interface.

VyOS path: `interfaces dummy {name}`

## Import

```bash
tofu import vyos_interface_dummy.example '<name>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `name` | string, required | Dummy Interface. A change replaces the resource. Rule: Dummy interface must be named dumN. |
| `addresses` | set of string | IP address. Rule: the VyOS format ip-host. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `disable` | bool | Administratively disable interface. |
| `ip_disable_forwarding` | bool | Disable IP forwarding on this interface. |
| `ip_source_validation` | string | Source validation by reversed path (RFC3704). Rule: the pattern ^(?:(strict\|loose\|disable))$. |
| `ipv6_address_eui64` | set of string | Prefix for IPv6 address with MAC-based EUI-64. Rule: EUI64 prefix length must be 64. |
| `ipv6_address_no_default_link_local` | bool | Remove the default link-local address from the interface. |
| `ipv6_disable_forwarding` | bool | Disable IP forwarding on this interface. |
| `mac` | string |  |
| `mtu` | number | Maximum Transmission Unit (MTU). Rule: MTU must be between 68 and 16000. VyOS default: `1500`. |
| `vrf` | string | VRF instance name. Rule: VRF instance name must be 15 characters or less and can not be named as regular network interfaces. A name must starts from a letter. |
