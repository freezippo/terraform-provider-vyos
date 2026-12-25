---
page_title: "BGP with two providers"
---

# BGP with two providers

This guide connects an edge router to two internet providers with BGP. The router announces its own prefix, prefers provider A, and rejects incorrect routes.

```text
 AS 65001 (provider A, preferred) 198.51.100.1 --\
                                                  [ AS 65000, 203.0.113.0/24 ]
 AS 65002 (provider B, reserve)   192.0.2.1    --/
```

## Before you start

- The interfaces to the two providers must have addresses in the networks of `198.51.100.1` and `192.0.2.1`.
- The RPKI validator `10.0.0.30` is a different server, for example with Routinator. Without a validator, remove `vyos_rpki` and rule 20 of the import map.

## Configuration

<!-- file: examples/guides/bgp-edge/main.tf -->
```hcl
terraform {
  required_providers {
    vyos = { source = "freezippo/vyos" }
  }
}

provider "vyos" {
  url          = "https://10.0.0.1"
  ca_cert_file = "router-ca.pem"
}

variable "bgp_password" {
  description = "BGP password for the upstream providers"
  type        = string
  sensitive   = true
}

locals {
  asn    = 65000
  prefix = "203.0.113.0/24"
  upstreams = {
    "198.51.100.1" = { as = 65001, name = "Provider A", preference = 200 }
    "192.0.2.1"    = { as = 65002, name = "Provider B", preference = 100 }
  }
}

# Drop the traffic to addresses of the prefix that are not in use.
resource "vyos_static_route" "own" {
  prefix    = local.prefix
  blackhole = {}
}

resource "vyos_prefix_list" "own" {
  name = "OWN"
  rule = { 10 = { action = "permit", prefix = local.prefix } }
}

resource "vyos_prefix_list" "bogons" {
  name        = "BOGONS"
  description = "Prefixes that must not come from the internet"
  rule = {
    10 = { action = "permit", prefix = "0.0.0.0/8", le = 32 }
    20 = { action = "permit", prefix = "10.0.0.0/8", le = 32 }
    30 = { action = "permit", prefix = "127.0.0.0/8", le = 32 }
    40 = { action = "permit", prefix = "172.16.0.0/12", le = 32 }
    50 = { action = "permit", prefix = "192.168.0.0/16", le = 32 }
    60 = { action = "permit", prefix = local.prefix, le = 32 }
    70 = { action = "permit", prefix = "0.0.0.0/0", ge = 25 }
  }
}

resource "vyos_rpki" "main" {
  cache = { "10.0.0.30" = { port = 3323, preference = 1 } }
}

resource "vyos_route_map" "import" {
  for_each = local.upstreams

  name        = "IMPORT-AS${each.value.as}"
  description = "Routes from ${each.value.name}"
  rule = {
    10 = { action = "deny", match_ip_address_prefix_list = vyos_prefix_list.bogons.name }
    20 = { action = "deny", match_rpki = "invalid" }
    30 = { action = "permit", set_local_preference = each.value.preference }
  }
}

resource "vyos_route_map" "export" {
  name        = "EXPORT"
  description = "Announce only our own prefix"
  rule = {
    10 = { action = "permit", match_ip_address_prefix_list = vyos_prefix_list.own.name }
    20 = { action = "deny" }
  }
}

resource "vyos_bgp" "main" {
  system_as            = local.asn
  parameters_router_id = "10.255.255.1"
  ipv4_unicast         = { network = { (local.prefix) = {} } }
  depends_on           = [vyos_static_route.own]
}

resource "vyos_bgp_neighbor" "upstream" {
  for_each = local.upstreams

  address     = each.key
  description = each.value.name
  remote_as   = each.value.as
  password    = var.bgp_password

  ipv4_unicast = {
    route_map_import             = vyos_route_map.import[each.key].name
    route_map_export             = vyos_route_map.export.name
    soft_reconfiguration_inbound = true
    maximum_prefix               = 1100000
  }

  depends_on = [vyos_bgp.main]
}
```

## How it operates

- **Export.** The map `EXPORT` permits only the own prefix. VyOS does not need a filter by default. Without it, the router announces the routes of one provider to the other provider, and becomes a transit network.
- **Import.** The rules reject private prefixes, the own prefix, prefixes smaller than `/24`, and routes with the RPKI state `invalid`.
- **Preference.** The larger `set_local_preference` wins. The router thus sends its traffic through provider A, and uses provider B if A fails.
- **`maximum_prefix`** stops the session if a provider sends too many prefixes.
- The blackhole route drops the traffic to unused addresses of the prefix. Without it, this traffic goes back to the provider in a loop. More specific routes to your networks have priority over it.
- `for_each` makes the same resources for each provider. To add a provider, add a line in `upstreams`.

To make provider B less attractive also for the traffic from the internet, use a second export map with `set_as_path_prepend` for this neighbor.

## Examine the result

```text
show bgp summary
show bgp ipv4 neighbors 198.51.100.1 advertised-routes
show rpki cache-connection
```

The output of the second command must contain only `203.0.113.0/24`.

To examine the sessions with OpenTofu, use [`vyos_bgp_neighbors`](../data-sources/bgp_neighbors.md).

## IPv6

IPv6 needs its own neighbors, [`vyos_prefix_list6`](../resources/prefix_list6.md) and `match_ipv6_address_prefix_list` in the route maps. In the neighbor, use `ipv6_unicast`.

## A faster reaction

By default, BGP finds a fault after the hold time. If the provider supports BFD, add a [`vyos_bfd_profile`](../resources/bfd_profile.md) and set `bfd = { profile = vyos_bfd_profile.fast.name }` in the neighbor.
