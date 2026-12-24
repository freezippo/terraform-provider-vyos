# vyos_ipsec

<!-- cmd/gen makes this file. Do not change it. -->

VPN IP security (IPsec) parameters.

VyOS path: `vpn ipsec`

This resource manages only the attributes below. It ignores all other nodes of the path. The destroy operation removes only these attributes.

## Import

```bash
tofu import vyos_ipsec.example 'vpn ipsec'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `disable_uniqreqids` | bool | Disable requirement for unique IDs in the Security Database. |
| `interfaces` | set of string | Interface to use. |
| `log_level` | number | Global IPsec logging Level. Rule: the range 0 to 2. VyOS default: `0`. |
| `log_subsystems` | set of string | Subsystem logging levels. Rule: the pattern ^(?:(dmn\|mgr\|ike\|chd\|job\|cfg\|knl\|net\|asn\|enc\|lib\|esp\|tls\|tnc\|imc\|imv\|pts\|any))$. |
| `options_disable_route_autoinstall` | bool | Do not automatically install routes to remote networks. |
| `options_flexvpn` | bool | Allow FlexVPN vendor ID payload (IKEv2 only). |
| `options_interface` | string | Interface to use. |
| `options_retransmission_attempts` | string | VyOS default: `5`. |
| `options_retransmission_base` | string | VyOS default: `1.8`. |
| `options_retransmission_timeout` | string | VyOS default: `4`. |
| `options_virtual_ip` | bool | Allow install virtual-ip addresses. |
