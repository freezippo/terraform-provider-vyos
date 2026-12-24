---
page_title: "vyos_firewall_zones Resource"
subcategory: "Firewall"
description: |-
  Configures a zone firewall.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_firewall_zones

Configures a zone firewall. Each zone contains interfaces, and a ruleset controls the traffic from one zone to a different zone.

VyOS path: `firewall`

> **Warning:** A zone with `local_zone = true` is the router itself. VyOS drops all traffic to and from the router that has no applicable ruleset in `from`. An accept rule in `vyos_firewall_ipv4_input` does not prevent this. Permit the management traffic in the two directions.

## Example Usage

```hcl
# Three zones: the internet, the LAN and the router itself (LOCAL).
resource "vyos_firewall_ipv4_ruleset" "accept_replies" {
  name           = "REPLIES"
  default_action = "drop"
  rules          = { 10 = { action = "accept", states = ["established", "related"] } }
}

resource "vyos_firewall_ipv4_ruleset" "accept_all" {
  name           = "ALL"
  default_action = "accept"
}

resource "vyos_firewall_zones" "main" {
  zones = {
    WAN = {
      interfaces     = ["eth0"]
      default_action = "drop"
      from = {
        LAN   = { ipv4_ruleset = vyos_firewall_ipv4_ruleset.accept_all.name }
        LOCAL = { ipv4_ruleset = vyos_firewall_ipv4_ruleset.accept_all.name }
      }
    }
    LAN = {
      interfaces     = ["eth1"]
      default_action = "drop"
      from = {
        WAN   = { ipv4_ruleset = vyos_firewall_ipv4_ruleset.accept_replies.name }
        LOCAL = { ipv4_ruleset = vyos_firewall_ipv4_ruleset.accept_all.name }
      }
    }
    LOCAL = {
      local_zone     = true
      default_action = "drop"
      from = {
        LAN = { ipv4_ruleset = vyos_firewall_ipv4_ruleset.accept_all.name } # also the HTTPS API
        WAN = { ipv4_ruleset = vyos_firewall_ipv4_ruleset.accept_replies.name }
      }
    }
  }
}
```

## Dependencies

VyOS needs these items first. Refer to them, or write `depends_on`:

- The interfaces, the VRFs and the rulesets

## Notes

- This resource manages only the attributes below. It ignores all other nodes of the path. The destroy operation removes only these attributes.
- A router has only one resource of this type.
- This resource contains all zones, because two zones can refer to each other. Write the name of the other zone as text.
- `from` in the zone `LAN` controls the traffic that goes into the zone `LAN`.
- VyOS accepts the traffic between interfaces of the same zone, unless you set `intra_zone_action`.

## Schema

### Required

- `zones` (Map of Object) Zone-policy. Map key: a name with letters, digits, `-`, `_` and `.`. See the [nested schema](#nested--zones).

<a id="nested--zones"></a>
### Nested schema for `zones.<key>`

Optional:

- `default_action` (String) Default-action for traffic coming into this zone. Values: `drop` or `reject`. VyOS default: `drop`.
- `default_log` (Boolean) Log packets hitting default-action.
- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `from` (Map of Object) Zone from which to filter traffic. See the [nested schema](#nested--zones--from).
- `interfaces` (Set of String) Interfaces in this zone.
- `intra_zone_action` (String) Action for intra-zone traffic. Values: `accept` or `drop`.
- `intra_zone_ipv4_ruleset` (String) IPv4 firewall ruleset.
- `intra_zone_ipv6_ruleset` (String) IPv6 firewall ruleset.
- `local_zone` (Boolean) Zone to be local-zone.
- `vrfs` (Set of String) VRFs in this zone.

<a id="nested--zones--from"></a>
### Nested schema for `zones.<key>.from.<key>`

Optional:

- `ipv4_ruleset` (String) IPv4 firewall ruleset.
- `ipv6_ruleset` (String) IPv6 firewall ruleset.

## Import

The ID is always `firewall`.

```bash
tofu import vyos_firewall_zones.main 'firewall'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_firewall_zones.main
  id = "firewall"
}
```

## Related documents

- [`vyos_firewall_ipv4_ruleset`](vyos_firewall_ipv4_ruleset.md)
- [`vyos_firewall_ipv6_ruleset`](vyos_firewall_ipv6_ruleset.md)
- [Guide: Zone firewall](../guides/zone-firewall.md)
