---
page_title: "vyos_ipsec Resource"
subcategory: "VPN"
description: |-
  Configures the general options of IPsec.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_ipsec

Configures the general options of IPsec. The groups, the keys and the peers are different resources.

VyOS path: `vpn ipsec`

## Example Usage

```hcl
# Settings for all IPsec connections. A route-based VPN needs the first one.
resource "vyos_ipsec" "main" {
  options_disable_route_autoinstall = true
  log_level                         = 1
  log_subsystems                    = ["ike", "cfg"]
}
```

## Notes

- This resource manages only the attributes below. It ignores all other nodes of the path. The destroy operation removes only these attributes.
- A router has only one resource of this type.
- For a peer with `vti_bind`, set `options_disable_route_autoinstall = true`.

## Schema

### Optional

- `disable_uniqreqids` (Boolean) Disable requirement for unique IDs in the Security Database.
- `interfaces` (Set of String) Interface to use.
- `log_level` (Number) Global IPsec logging Level. Value: 0 to 2. VyOS default: `0`.
- `log_subsystems` (Set of String) Subsystem logging levels. Values: `dmn`, `mgr`, `ike`, `chd`, `job`, `cfg`, `knl`, `net`, `asn`, `enc`, `lib`, `esp`, `tls`, `tnc`, `imc`, `imv`, `pts` or `any`.
- `options_disable_route_autoinstall` (Boolean) Do not automatically install routes to remote networks.
- `options_flexvpn` (Boolean) Allow FlexVPN vendor ID payload (IKEv2 only).
- `options_interface` (String) Interface to use.
- `options_retransmission_attempts` (String) Maximum number of retransmissions. VyOS default: `5`.
- `options_retransmission_base` (String) Base of the exponential backoff. VyOS default: `1.8`.
- `options_retransmission_timeout` (String) Time before the first retransmission, in seconds. VyOS default: `4`.
- `options_virtual_ip` (Boolean) Allow install virtual-ip addresses.

## Import

The ID is always `vpn ipsec`.

```bash
tofu import vyos_ipsec.main 'vpn ipsec'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_ipsec.main
  id = "vpn ipsec"
}
```

## Related documents

- [`vyos_ipsec_site_to_site_peer`](vyos_ipsec_site_to_site_peer.md)
- [`vyos_l2tp`](vyos_l2tp.md)
- [Guide: Site-to-site VPN](../guides/site-to-site-vpn.md)
