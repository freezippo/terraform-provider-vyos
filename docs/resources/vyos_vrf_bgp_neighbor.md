---
page_title: "vyos_vrf_bgp_neighbor Resource"
subcategory: "VRF"
description: |-
  Configures one BGP neighbor in a VRF.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_vrf_bgp_neighbor

Configures one BGP neighbor in a VRF.

VyOS path: `vrf name {vrf} protocols bgp neighbor {address}`

## Example Usage

```hcl
resource "vyos_vrf" "customer" {
  name  = "customer-a"
  table = 201
}

resource "vyos_vrf_bgp" "customer" {
  vrf       = vyos_vrf.customer.name
  system_as = 65000
}

resource "vyos_vrf_bgp_neighbor" "customer" {
  vrf          = vyos_vrf_bgp.customer.vrf # also makes the correct sequence
  address      = "10.0.30.2"
  remote_as    = 65010
  ipv4_unicast = { maximum_prefix = 100 }
}
```

## Dependencies

VyOS needs these items first. Refer to them, or write `depends_on`:

- `vyos_vrf_bgp`. If you write `vrf = vyos_vrf_bgp.<name>.vrf`, OpenTofu uses the correct sequence.

## Schema

### Required

- `address` (String) BGP neighbor. A change replaces the resource.
- `vrf` (String) Virtual Routing and Forwarding instance. A change replaces the resource. Value: a VRF name.

### Optional

- `advertisement_interval` (Number) Minimum interval for sending routing updates. Value: 0 to 600.
- `bfd` (Object) Enable Bidirectional Forwarding Detection (BFD) support. See the [nested schema](#nested--bfd).
- `capability_dynamic` (Boolean) Advertise dynamic capability to this neighbor.
- `capability_extended_nexthop` (Boolean) Advertise extended-nexthop capability to this neighbor.
- `capability_software_version` (Boolean) Advertise Software Version capability to the peer.
- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `disable_capability_negotiation` (Boolean) Disable capability negotiation with this neighbor.
- `disable_connected_check` (Boolean) Allow peerings between eBGP peer using loopback/dummy address.
- `ebgp_multihop` (Number) Allow this EBGP neighbor to not be on a directly connected network. Value: 1 to 255.
- `enforce_first_as` (Boolean) Ensure the first AS in the AS path matches the peer AS.
- `graceful_restart` (String) BGP graceful restart functionality. Values: `enable`, `disable` or `restart-helper`.
- `interface_peer_group` (String) Peer group for this peer.
- `interface_remote_as` (String) Neighbor BGP AS number.
- `interface_source_interface` (String) Interface used to establish connection.
- `interface_v6only_peer_group` (String) Peer group for this peer.
- `interface_v6only_remote_as` (String) Neighbor BGP AS number.
- `ipv4_unicast` (Object) IPv4 BGP neighbor parameters. See the [nested schema](#nested--ipv4_unicast).
- `ipv6_unicast` (Object) IPv6 BGP neighbor parameters. See the [nested schema](#nested--ipv6_unicast).
- `local_as` (Map of Object) Specify alternate ASN for this BGP process. Map key: 1 to 4294967294. See the [nested schema](#nested--local_as).
- `local_role` (Map of Object) Local role for BGP neighbor (RFC9234). Map key: `provider`, `rs-server`, `rs-client`, `customer` or `peer`. See the [nested schema](#nested--local_role).
- `override_capability` (Boolean) Ignore capability negotiation with specified neighbor.
- `passive` (Boolean) Do not initiate a session with this neighbor.
- `password` (String, Sensitive) BGP MD5 password.
- `path_attribute_discard` (Set of String) Drop specified attributes from incoming UPDATE messages. Value: 1 to 255.
- `path_attribute_treat_as_withdraw` (Number) Treat-as-withdraw any incoming BGP UPDATE messages that contain the specified attribute. Value: 1 to 255.
- `peer_group` (String) Peer group for this peer.
- `port` (Number) Port number used by connection. Value: 1 to 65535.
- `remote_as` (String) Neighbor BGP AS number.
- `shutdown` (Boolean) Administratively shutdown this neighbor.
- `solo` (Boolean) Do not send back prefixes learned from the neighbor.
- `strict_capability_match` (Boolean) Enable strict capability negotiation.
- `timers_connect` (Number) BGP connect timer for this neighbor. Value: 0 to 65535.
- `timers_holdtime` (Number) Hold timer. Value: 0 to 65535.
- `timers_keepalive` (Number) BGP keepalive interval for this neighbor. Value: 1 to 65535.
- `ttl_security_hops` (Number) Number of the maximum number of hops to the BGP peer. Value: 1 to 254.
- `update_source` (String) Source IP of routing updates.

<a id="nested--bfd"></a>
### Nested schema for `bfd`

Optional:

- `check_control_plane_failure` (Boolean) Allow to write CBIT independence in BFD outgoing packets and read both C-BIT value of BFD and lookup BGP peer status.
- `profile` (String) Use settings from BFD profile.

<a id="nested--ipv4_unicast"></a>
### Nested schema for `ipv4_unicast`

Optional:

- `addpath_tx_all` (Boolean) Use addpath to advertise all paths to a neighbor.
- `addpath_tx_per_as` (Boolean) Use addpath to advertise the bestpath per each neighboring AS.
- `allowas_in` (Object) Accept route that contains the local-as in the as-path. See the [nested schema](#nested--ipv4_unicast--allowas_in).
- `as_override` (Boolean) Override ASN in outbound updates to configured neighbor local-as.
- `attribute_unchanged` (Object) BGP attributes are sent unchanged. See the [nested schema](#nested--ipv4_unicast--attribute_unchanged).
- `capability_orf_prefix_list_receive` (Boolean) Capability to receive the ORF.
- `capability_orf_prefix_list_send` (Boolean) Capability to send the ORF.
- `conditionally_advertise_advertise_map` (String) Route-map to conditionally advertise routes. Value: a name with letters, digits, `-`, `_`, `.` and `+`.
- `conditionally_advertise_exist_map` (String) Advertise routes only if prefixes in exist-map are installed in BGP table. Value: a name with letters, digits, `-`, `_`, `.` and `+`.
- `conditionally_advertise_non_exist_map` (String) Advertise routes only if prefixes in non-exist-map are not installed in BGP table. Value: a name with letters, digits, `-`, `_`, `.` and `+`.
- `default_originate` (Object) Originate default route to this peer. See the [nested schema](#nested--ipv4_unicast--default_originate).
- `disable_send_community_extended` (Boolean) Disable sending extended community attributes to this peer.
- `disable_send_community_standard` (Boolean) Disable sending standard community attributes to this peer.
- `distribute_list_export` (Number) Access-list to filter outgoing route updates to this peer-group. Value: 1 to 65535.
- `distribute_list_import` (Number) Access-list to filter incoming route updates from this peer-group. Value: 1 to 65535.
- `filter_list_export` (String) As-path-list to filter outgoing route updates to this peer.
- `filter_list_import` (String) As-path-list to filter incoming route updates from this peer.
- `maximum_prefix` (Number) Maximum number of prefixes to accept from this peer. Value: 1 to 4294967295.
- `maximum_prefix_out` (Number) Maximum number of prefixes to be sent to this peer. Value: 1 to 4294967295.
- `nexthop_self` (Object) Disable the next hop calculation for this peer. See the [nested schema](#nested--ipv4_unicast--nexthop_self).
- `prefix_list_export` (String) IPv4-Prefix-list to filter outgoing route updates to this peer. Value: a name with letters, digits, `-` and `_`.
- `prefix_list_import` (String) IPv4-Prefix-list to filter incoming route updates from this peer. Value: a name with letters, digits, `-` and `_`.
- `remove_private_as` (Object) Remove private AS numbers from AS path in outbound route updates. See the [nested schema](#nested--ipv4_unicast--remove_private_as).
- `route_map_export` (String) Route-map to filter outgoing route updates. Value: a name with letters, digits, `-`, `_`, `.` and `+`.
- `route_map_import` (String) Route-map to filter incoming route updates. Value: a name with letters, digits, `-`, `_`, `.` and `+`.
- `route_reflector_client` (Boolean) Peer is a route reflector client.
- `route_server_client` (Boolean) Peer is a route server client.
- `soft_reconfiguration_inbound` (Boolean) Enable inbound soft reconfiguration.
- `unsuppress_map` (String) Route-map to selectively unsuppress suppressed routes. Value: a name with letters, digits, `-`, `_`, `.` and `+`.
- `weight` (Number) Default weight for routes from this peer. Value: 1 to 65535.

<a id="nested--ipv4_unicast--allowas_in"></a>
### Nested schema for `ipv4_unicast.allowas_in`

Optional:

- `number` (Number) Number of occurrences of AS number. Value: 1 to 10.

<a id="nested--ipv4_unicast--attribute_unchanged"></a>
### Nested schema for `ipv4_unicast.attribute_unchanged`

Optional:

- `as_path` (Boolean) Send AS path unchanged.
- `med` (Boolean) Send multi-exit discriminator unchanged.
- `next_hop` (Boolean) Send nexthop unchanged.

<a id="nested--ipv4_unicast--default_originate"></a>
### Nested schema for `ipv4_unicast.default_originate`

Optional:

- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--ipv4_unicast--nexthop_self"></a>
### Nested schema for `ipv4_unicast.nexthop_self`

Optional:

- `force` (Boolean) Set the next hop to self for reflected routes.

<a id="nested--ipv4_unicast--remove_private_as"></a>
### Nested schema for `ipv4_unicast.remove_private_as`

Optional:

- `all` (Boolean) Remove private AS numbers to all AS numbers in outbound route updates.

<a id="nested--ipv6_unicast"></a>
### Nested schema for `ipv6_unicast`

Optional:

- `addpath_tx_all` (Boolean) Use addpath to advertise all paths to a neighbor.
- `addpath_tx_per_as` (Boolean) Use addpath to advertise the bestpath per each neighboring AS.
- `allowas_in` (Object) Accept route that contains the local-as in the as-path. See the [nested schema](#nested--ipv6_unicast--allowas_in).
- `as_override` (Boolean) Override ASN in outbound updates to configured neighbor local-as.
- `attribute_unchanged` (Object) BGP attributes are sent unchanged. See the [nested schema](#nested--ipv6_unicast--attribute_unchanged).
- `capability_orf_prefix_list_receive` (Boolean) Capability to receive the ORF.
- `capability_orf_prefix_list_send` (Boolean) Capability to send the ORF.
- `conditionally_advertise_advertise_map` (String) Route-map to conditionally advertise routes. Value: a name with letters, digits, `-`, `_`, `.` and `+`.
- `conditionally_advertise_exist_map` (String) Advertise routes only if prefixes in exist-map are installed in BGP table. Value: a name with letters, digits, `-`, `_`, `.` and `+`.
- `conditionally_advertise_non_exist_map` (String) Advertise routes only if prefixes in non-exist-map are not installed in BGP table. Value: a name with letters, digits, `-`, `_`, `.` and `+`.
- `default_originate` (Object) Originate default route to this peer. See the [nested schema](#nested--ipv6_unicast--default_originate).
- `disable_send_community_extended` (Boolean) Disable sending extended community attributes to this peer.
- `disable_send_community_standard` (Boolean) Disable sending standard community attributes to this peer.
- `distribute_list_export` (Number) Access-list to filter outgoing route updates to this peer-group. Value: 1 to 65535.
- `distribute_list_import` (Number) Access-list to filter incoming route updates from this peer-group. Value: 1 to 65535.
- `filter_list_export` (String) As-path-list to filter outgoing route updates to this peer.
- `filter_list_import` (String) As-path-list to filter incoming route updates from this peer.
- `maximum_prefix` (Number) Maximum number of prefixes to accept from this peer. Value: 1 to 4294967295.
- `maximum_prefix_out` (Number) Maximum number of prefixes to be sent to this peer. Value: 1 to 4294967295.
- `nexthop_local_unchanged` (Boolean) Leave link-local nexthop unchanged for this peer.
- `nexthop_self` (Object) Disable the next hop calculation for this peer. See the [nested schema](#nested--ipv6_unicast--nexthop_self).
- `prefix_list_export` (String) Prefix-list to filter outgoing route updates to this peer. Value: a name with letters, digits, `-` and `_`.
- `prefix_list_import` (String) Prefix-list to filter incoming route updates from this peer. Value: a name with letters, digits, `-` and `_`.
- `remove_private_as` (Object) Remove private AS numbers from AS path in outbound route updates. See the [nested schema](#nested--ipv6_unicast--remove_private_as).
- `route_map_export` (String) Route-map to filter outgoing route updates. Value: a name with letters, digits, `-`, `_`, `.` and `+`.
- `route_map_import` (String) Route-map to filter incoming route updates. Value: a name with letters, digits, `-`, `_`, `.` and `+`.
- `route_reflector_client` (Boolean) Peer is a route reflector client.
- `route_server_client` (Boolean) Peer is a route server client.
- `soft_reconfiguration_inbound` (Boolean) Enable inbound soft reconfiguration.
- `unsuppress_map` (String) Route-map to selectively unsuppress suppressed routes. Value: a name with letters, digits, `-`, `_`, `.` and `+`.
- `weight` (Number) Default weight for routes from this peer. Value: 1 to 65535.

<a id="nested--ipv6_unicast--allowas_in"></a>
### Nested schema for `ipv6_unicast.allowas_in`

Optional:

- `number` (Number) Number of occurrences of AS number. Value: 1 to 10.

<a id="nested--ipv6_unicast--attribute_unchanged"></a>
### Nested schema for `ipv6_unicast.attribute_unchanged`

Optional:

- `as_path` (Boolean) Send AS path unchanged.
- `med` (Boolean) Send multi-exit discriminator unchanged.
- `next_hop` (Boolean) Send nexthop unchanged.

<a id="nested--ipv6_unicast--default_originate"></a>
### Nested schema for `ipv6_unicast.default_originate`

Optional:

- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--ipv6_unicast--nexthop_self"></a>
### Nested schema for `ipv6_unicast.nexthop_self`

Optional:

- `force` (Boolean) Set the next hop to self for reflected routes.

<a id="nested--ipv6_unicast--remove_private_as"></a>
### Nested schema for `ipv6_unicast.remove_private_as`

Optional:

- `all` (Boolean) Remove private AS numbers to all AS numbers in outbound route updates.

<a id="nested--local_as"></a>
### Nested schema for `local_as.<key>`

Optional:

- `no_prepend` (Object) Disable prepending local-as from/to updates for eBGP peers. See the [nested schema](#nested--local_as--no_prepend).

<a id="nested--local_as--no_prepend"></a>
### Nested schema for `local_as.<key>.no_prepend`

Optional:

- `replace_as` (Boolean) Prepend only local-as from/to updates for eBGP peers.

<a id="nested--local_role"></a>
### Nested schema for `local_role.<key>`

Optional:

- `strict` (Boolean) Neighbor must send this exact capability, otherwise a role missmatch notification will be sent.

## Import

The ID contains `vrf` and `address`, with a space between them.

```bash
tofu import vyos_vrf_bgp_neighbor.customer 'customer-a 10.0.30.2'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_vrf_bgp_neighbor.customer
  id = "customer-a 10.0.30.2"
}
```

## Related documents

- [`vyos_vrf_bgp`](vyos_vrf_bgp.md)
- [`vyos_bgp_neighbor`](vyos_bgp_neighbor.md)
