---
page_title: "vyos_bgp Resource"
subcategory: "Dynamic routing"
description: |-
  Configures the BGP process: the AS number, the networks, the peer groups and the general parameters.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_bgp

Configures the BGP process: the AS number, the networks, the peer groups and the general parameters. Each neighbor is a different resource.

VyOS path: `protocols bgp`

## Example Usage

```hcl
resource "vyos_bgp" "main" {
  system_as            = 65000
  parameters_router_id = "10.255.255.1"

  ipv4_unicast = {
    network                = { "203.0.113.0/24" = {} }
    redistribute_connected = {}
  }
  ipv6_unicast = {
    network = { "2001:db8::/32" = {} }
  }
}

resource "vyos_bgp_neighbor" "upstream" {
  address      = "198.51.100.1"
  remote_as    = 65001
  ipv4_unicast = {}
  depends_on   = [vyos_bgp.main]
}
```

## Notes

- A router has only one resource of this type.
- VyOS announces a prefix in `network` also if the routing table does not contain it. To change this, set `parameters_network_import_check = true`. Add a `blackhole` route for your prefix, thus traffic to unused addresses does not go back to the provider.
- Peer groups are part of this resource, because `listen_range` refers to them.

## Schema

### Required

- `system_as` (Number) Autonomous System Number (ASN). Value: 1 to 4294967294.

### Optional

- `ipv4_unicast` (Object) IPv4 BGP settings. See the [nested schema](#nested--ipv4_unicast).
- `ipv6_unicast` (Object) IPv6 BGP settings. See the [nested schema](#nested--ipv6_unicast).
- `listen_limit` (Number) Maximum number of dynamic neighbors that can be created. Value: 1 to 5000.
- `listen_range` (Map of Object) BGP dynamic neighbors listen range. Map key: an IPv4 network, for example `192.0.2.0/24` or an IPv6 network, for example `2001:db8::/32`. See the [nested schema](#nested--listen_range).
- `parameters_allow_martian_nexthop` (Boolean) Allow Martian nexthops to be received in the NLRI from a peer.
- `parameters_always_compare_med` (Boolean) Always compare MEDs from different neighbors.
- `parameters_bestpath_as_path_confed` (Boolean) Compare AS-path lengths including confederation sets and sequences.
- `parameters_bestpath_as_path_ignore` (Boolean) Ignore AS-path length in selecting a route.
- `parameters_bestpath_as_path_multipath_relax` (Boolean) Allow load sharing across routes that have different AS paths (but same length).
- `parameters_bestpath_bandwidth` (String) Link Bandwidth attribute. Values: `default-weight-for-missing`, `ignore` or `skip-missing`.
- `parameters_bestpath_compare_routerid` (Boolean) Compare the router-id for identical EBGP paths.
- `parameters_bestpath_med` (Set of String) MED attribute comparison parameters. Values: `confed` or `missing-as-worst`.
- `parameters_bestpath_peer_type_multipath_relax` (Boolean) Allow load sharing across routes learned from different peer types.
- `parameters_cluster_id` (String) Route-reflector cluster-id. Value: an IPv4 address.
- `parameters_conditional_advertisement_timer` (Number) Set period to rescan BGP table to check if condition is met. Value: 5 to 240. VyOS default: `60`.
- `parameters_confederation_identifier` (Number) Confederation AS identifier. Value: 1 to 4294967294.
- `parameters_confederation_peers` (Set of String) Peer ASs in the BGP confederation. Value: 1 to 4294967294.
- `parameters_dampening_half_life` (Number) Half-life time for dampening. Value: 1 to 45.
- `parameters_dampening_max_suppress_time` (Number) Maximum duration to suppress a stable route. Value: 1 to 255.
- `parameters_dampening_re_use` (Number) Threshold to start reusing a route. Value: 1 to 20000.
- `parameters_dampening_start_suppress_time` (Number) When to start suppressing a route. Value: 1 to 20000.
- `parameters_default_local_pref` (Number) Default local preference. Value: 0 to 4294967295.
- `parameters_deterministic_med` (Boolean) Compare MEDs between different peers in the same AS.
- `parameters_disable_ebgp_connected_route_check` (Boolean) Disable checking if nexthop is connected on eBGP session.
- `parameters_distance_global_external` (Number) Administrative distance for external BGP routes. Value: 1 to 255.
- `parameters_distance_global_internal` (Number) Administrative distance for internal BGP routes. Value: 1 to 255.
- `parameters_distance_global_local` (Number) Administrative distance for local BGP routes. Value: 1 to 255.
- `parameters_distance_prefix` (Map of Object) Administrative distance for a specific BGP prefix. Map key: an IPv4 network, for example `192.0.2.0/24`. See the [nested schema](#nested--parameters_distance_prefix).
- `parameters_ebgp_requires_policy` (Boolean) Require in and out policy for eBGP peers (RFC8212).
- `parameters_fast_convergence` (Boolean) Teardown sessions immediately whenever peer becomes unreachable.
- `parameters_graceful_restart_stalepath_time` (Number) Maximum time to hold onto restarting neighbors stale paths. Value: 1 to 3600.
- `parameters_graceful_shutdown` (Boolean) Graceful shutdown.
- `parameters_labeled_unicast` (String) BGP Labeled-unicast options. Values: `explicit-null`, `ipv4-explicit-null` or `ipv6-explicit-null`.
- `parameters_log_neighbor_changes` (Boolean) Log neighbor up/down changes and reset reason.
- `parameters_minimum_holdtime` (Number) BGP minimum holdtime. Value: 1 to 65535.
- `parameters_network_import_check` (Boolean) Enable IGP route check for network statements.
- `parameters_no_client_to_client_reflection` (Boolean) Disable client to client route reflection.
- `parameters_no_fast_external_failover` (Boolean) Disable immediate session reset on peer link down event.
- `parameters_no_hard_administrative_reset` (Boolean) Do not send hard reset CEASE Notification for 'Administrative Reset'.
- `parameters_no_ipv6_auto_ra` (Boolean) Do not send automatic IPv6 router advertisements.
- `parameters_no_suppress_duplicates` (Boolean) Disable suppress duplicate updates if the route actually not changed.
- `parameters_reject_as_sets` (Boolean) Reject routes with AS\_SET or AS\_CONFED\_SET flag.
- `parameters_route_reflector_allow_outbound_policy` (Boolean) Route reflector client allow policy outbound.
- `parameters_router_id` (String) Override default router identifier. Value: an IPv4 address.
- `parameters_shutdown` (Boolean) Administrative shutdown of the BGP instance.
- `parameters_suppress_fib_pending` (Boolean) Advertise only routes that are programmed in kernel to peers.
- `parameters_tcp_keepalive_idle` (Number) TCP keepalive idle time. Value: 1 to 65535.
- `parameters_tcp_keepalive_interval` (Number) TCP keepalive interval. Value: 1 to 65535.
- `parameters_tcp_keepalive_probes` (Number) TCP keepalive maximum probes. Value: 1 to 30.
- `peer_group` (Map of Object) Name of peer-group. Map key: a name with letters, digits, `-` and `_`. See the [nested schema](#nested--peer_group).
- `timers_holdtime` (Number) Hold timer. Value: 0 to 65535.
- `timers_keepalive` (Number) BGP keepalive interval for this neighbor. Value: 1 to 65535.

<a id="nested--ipv4_unicast"></a>
### Nested schema for `ipv4_unicast`

Optional:

- `aggregate_address` (Map of Object) BGP aggregate network. Map key: an IPv4 network, for example `192.0.2.0/24`. See the [nested schema](#nested--ipv4_unicast--aggregate_address).
- `distance_external` (Number) eBGP routes administrative distance. Value: 1 to 255.
- `distance_internal` (Number) iBGP routes administrative distance. Value: 1 to 255.
- `distance_local` (Number) Locally originated BGP routes administrative distance. Value: 1 to 255.
- `distance_prefix` (Map of Object) Administrative distance for a specific BGP prefix. Map key: an IPv4 network, for example `192.0.2.0/24`. See the [nested schema](#nested--ipv4_unicast--distance_prefix).
- `maximum_paths_ebgp` (Number) eBGP maximum paths. Value: 1 to 256.
- `maximum_paths_ibgp` (Number) iBGP maximum paths. Value: 1 to 256.
- `network` (Map of Object) BGP network. Map key: an IPv4 network, for example `192.0.2.0/24`. See the [nested schema](#nested--ipv4_unicast--network).
- `redistribute_babel` (Object) Redistribute Babel routes into BGP. See the [nested schema](#nested--ipv4_unicast--redistribute_babel).
- `redistribute_connected` (Object) Redistribute connected routes into BGP. See the [nested schema](#nested--ipv4_unicast--redistribute_connected).
- `redistribute_isis` (Object) Redistribute IS-IS routes into BGP. See the [nested schema](#nested--ipv4_unicast--redistribute_isis).
- `redistribute_kernel` (Object) Redistribute kernel routes into BGP. See the [nested schema](#nested--ipv4_unicast--redistribute_kernel).
- `redistribute_nhrp` (Object) Redistribute NHRP routes. See the [nested schema](#nested--ipv4_unicast--redistribute_nhrp).
- `redistribute_ospf` (Object) Redistribute OSPF routes into BGP. See the [nested schema](#nested--ipv4_unicast--redistribute_ospf).
- `redistribute_rip` (Object) Redistribute RIP routes into BGP. See the [nested schema](#nested--ipv4_unicast--redistribute_rip).
- `redistribute_static` (Object) Redistribute static routes into BGP. See the [nested schema](#nested--ipv4_unicast--redistribute_static).
- `redistribute_table` (Map of Object) Redistribute non-main Kernel Routing Table. See the [nested schema](#nested--ipv4_unicast--redistribute_table).

<a id="nested--ipv4_unicast--aggregate_address"></a>
### Nested schema for `ipv4_unicast.aggregate_address.<key>`

Optional:

- `as_set` (Boolean) Generate AS-set path information for this aggregate address.
- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.
- `summary_only` (Boolean) Announce the aggregate summary network only.

<a id="nested--ipv4_unicast--distance_prefix"></a>
### Nested schema for `ipv4_unicast.distance_prefix.<key>`

Required:

- `distance` (Number) Administrative distance for prefix. Value: 1 to 255.

<a id="nested--ipv4_unicast--network"></a>
### Nested schema for `ipv4_unicast.network.<key>`

Optional:

- `backdoor` (Boolean) Network as a backdoor route.
- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--ipv4_unicast--redistribute_babel"></a>
### Nested schema for `ipv4_unicast.redistribute_babel`

Optional:

- `metric` (String) Metric for redistributed routes.
- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--ipv4_unicast--redistribute_connected"></a>
### Nested schema for `ipv4_unicast.redistribute_connected`

Optional:

- `metric` (String) Metric for redistributed routes.
- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--ipv4_unicast--redistribute_isis"></a>
### Nested schema for `ipv4_unicast.redistribute_isis`

Optional:

- `metric` (String) Metric for redistributed routes.
- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--ipv4_unicast--redistribute_kernel"></a>
### Nested schema for `ipv4_unicast.redistribute_kernel`

Optional:

- `metric` (String) Metric for redistributed routes.
- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--ipv4_unicast--redistribute_nhrp"></a>
### Nested schema for `ipv4_unicast.redistribute_nhrp`

Optional:

- `metric` (String) Metric for the redistributed routes.
- `route_map` (String) Route map that filters or changes the routes.

<a id="nested--ipv4_unicast--redistribute_ospf"></a>
### Nested schema for `ipv4_unicast.redistribute_ospf`

Optional:

- `metric` (String) Metric for redistributed routes.
- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--ipv4_unicast--redistribute_rip"></a>
### Nested schema for `ipv4_unicast.redistribute_rip`

Optional:

- `metric` (String) Metric for redistributed routes.
- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--ipv4_unicast--redistribute_static"></a>
### Nested schema for `ipv4_unicast.redistribute_static`

Optional:

- `metric` (String) Metric for redistributed routes.
- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--ipv4_unicast--redistribute_table"></a>
### Nested schema for `ipv4_unicast.redistribute_table.<key>`

Optional:

- `metric` (String) Metric for the redistributed routes.
- `route_map` (String) Route map that filters or changes the routes.

<a id="nested--ipv6_unicast"></a>
### Nested schema for `ipv6_unicast`

Optional:

- `aggregate_address` (Map of Object) BGP aggregate network. Map key: an IPv6 network, for example `2001:db8::/32`. See the [nested schema](#nested--ipv6_unicast--aggregate_address).
- `distance_external` (Number) eBGP routes administrative distance. Value: 1 to 255.
- `distance_internal` (Number) iBGP routes administrative distance. Value: 1 to 255.
- `distance_local` (Number) Locally originated BGP routes administrative distance. Value: 1 to 255.
- `distance_prefix` (Map of Object) Administrative distance for a specific BGP prefix. Map key: an IPv6 network, for example `2001:db8::/32`. See the [nested schema](#nested--ipv6_unicast--distance_prefix).
- `maximum_paths_ebgp` (Number) eBGP maximum paths. Value: 1 to 256.
- `maximum_paths_ibgp` (Number) iBGP maximum paths. Value: 1 to 256.
- `network` (Map of Object) BGP network. Map key: an IPv6 network, for example `2001:db8::/32`. See the [nested schema](#nested--ipv6_unicast--network).
- `redistribute_babel` (Object) Redistribute Babel routes into BGP. See the [nested schema](#nested--ipv6_unicast--redistribute_babel).
- `redistribute_connected` (Object) Redistribute connected routes into BGP. See the [nested schema](#nested--ipv6_unicast--redistribute_connected).
- `redistribute_isis` (Object) Redistribute IS-IS routes. See the [nested schema](#nested--ipv6_unicast--redistribute_isis).
- `redistribute_kernel` (Object) Redistribute kernel routes into BGP. See the [nested schema](#nested--ipv6_unicast--redistribute_kernel).
- `redistribute_nhrp` (Object) Redistribute NHRP routes. See the [nested schema](#nested--ipv6_unicast--redistribute_nhrp).
- `redistribute_ospfv3` (Object) Redistribute OSPFv3 routes into BGP. See the [nested schema](#nested--ipv6_unicast--redistribute_ospfv3).
- `redistribute_ripng` (Object) Redistribute RIPng routes into BGP. See the [nested schema](#nested--ipv6_unicast--redistribute_ripng).
- `redistribute_static` (Object) Redistribute static routes into BGP. See the [nested schema](#nested--ipv6_unicast--redistribute_static).

<a id="nested--ipv6_unicast--aggregate_address"></a>
### Nested schema for `ipv6_unicast.aggregate_address.<key>`

Optional:

- `as_set` (Boolean) Generate AS-set path information for this aggregate address.
- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.
- `summary_only` (Boolean) Announce the aggregate summary network only.

<a id="nested--ipv6_unicast--distance_prefix"></a>
### Nested schema for `ipv6_unicast.distance_prefix.<key>`

Required:

- `distance` (Number) Administrative distance for prefix. Value: 1 to 255.

<a id="nested--ipv6_unicast--network"></a>
### Nested schema for `ipv6_unicast.network.<key>`

Optional:

- `path_limit` (Number) AS-path hopcount limit. Value: 0 to 255.
- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--ipv6_unicast--redistribute_babel"></a>
### Nested schema for `ipv6_unicast.redistribute_babel`

Optional:

- `metric` (String) Metric for redistributed routes.
- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--ipv6_unicast--redistribute_connected"></a>
### Nested schema for `ipv6_unicast.redistribute_connected`

Optional:

- `metric` (String) Metric for redistributed routes.
- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--ipv6_unicast--redistribute_isis"></a>
### Nested schema for `ipv6_unicast.redistribute_isis`

Optional:

- `metric` (String) Metric for the redistributed routes.
- `route_map` (String) Route map that filters or changes the routes.

<a id="nested--ipv6_unicast--redistribute_kernel"></a>
### Nested schema for `ipv6_unicast.redistribute_kernel`

Optional:

- `metric` (String) Metric for redistributed routes.
- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--ipv6_unicast--redistribute_nhrp"></a>
### Nested schema for `ipv6_unicast.redistribute_nhrp`

Optional:

- `metric` (String) Metric for the redistributed routes.
- `route_map` (String) Route map that filters or changes the routes.

<a id="nested--ipv6_unicast--redistribute_ospfv3"></a>
### Nested schema for `ipv6_unicast.redistribute_ospfv3`

Optional:

- `metric` (String) Metric for redistributed routes.
- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--ipv6_unicast--redistribute_ripng"></a>
### Nested schema for `ipv6_unicast.redistribute_ripng`

Optional:

- `metric` (String) Metric for redistributed routes.
- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--ipv6_unicast--redistribute_static"></a>
### Nested schema for `ipv6_unicast.redistribute_static`

Optional:

- `metric` (String) Metric for redistributed routes.
- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--listen_range"></a>
### Nested schema for `listen_range.<key>`

Required:

- `peer_group` (String) Peer group for this peer.

<a id="nested--parameters_distance_prefix"></a>
### Nested schema for `parameters_distance_prefix.<key>`

Required:

- `distance` (Number) Administrative distance for prefix. Value: 1 to 255.

<a id="nested--peer_group"></a>
### Nested schema for `peer_group.<key>`

Optional:

- `bfd` (Object) Enable Bidirectional Forwarding Detection (BFD) support. See the [nested schema](#nested--peer_group--bfd).
- `capability_dynamic` (Boolean) Advertise dynamic capability to this neighbor.
- `capability_extended_nexthop` (Boolean) Advertise extended-nexthop capability to this neighbor.
- `capability_software_version` (Boolean) Advertise Software Version capability to the peer.
- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `disable_capability_negotiation` (Boolean) Disable capability negotiation with this neighbor.
- `disable_connected_check` (Boolean) Allow peerings between eBGP peer using loopback/dummy address.
- `ebgp_multihop` (Number) Allow this EBGP neighbor to not be on a directly connected network. Value: 1 to 255.
- `graceful_restart` (String) BGP graceful restart functionality. Values: `enable`, `disable` or `restart-helper`.
- `ipv4_unicast` (Object) IPv4 BGP neighbor parameters. See the [nested schema](#nested--peer_group--ipv4_unicast).
- `ipv6_unicast` (Object) IPv6 BGP neighbor parameters. See the [nested schema](#nested--peer_group--ipv6_unicast).
- `local_as` (Map of Object) Specify alternate ASN for this BGP process. Map key: 1 to 4294967294. See the [nested schema](#nested--peer_group--local_as).
- `local_role` (Map of Object) Local role for BGP neighbor (RFC9234). Map key: `provider`, `rs-server`, `rs-client`, `customer` or `peer`. See the [nested schema](#nested--peer_group--local_role).
- `override_capability` (Boolean) Ignore capability negotiation with specified neighbor.
- `passive` (Boolean) Do not initiate a session with this neighbor.
- `password` (String, Sensitive) BGP MD5 password.
- `path_attribute_discard` (Set of String) Drop specified attributes from incoming UPDATE messages. Value: 1 to 255.
- `path_attribute_treat_as_withdraw` (Number) Treat-as-withdraw any incoming BGP UPDATE messages that contain the specified attribute. Value: 1 to 255.
- `port` (Number) Port number used by connection. Value: 1 to 65535.
- `remote_as` (String) Neighbor BGP AS number.
- `shutdown` (Boolean) Administratively shutdown this neighbor.
- `solo` (Boolean) Do not send prefixes back to the neighbor from which they came.
- `ttl_security_hops` (Number) Number of the maximum number of hops to the BGP peer. Value: 1 to 254.
- `update_source` (String) Source IP of routing updates.

<a id="nested--peer_group--bfd"></a>
### Nested schema for `peer_group.<key>.bfd`

Optional:

- `check_control_plane_failure` (Boolean) Allow to write CBIT independence in BFD outgoing packets and read both C-BIT value of BFD and lookup BGP peer status.
- `profile` (String) Use settings from BFD profile.

<a id="nested--peer_group--ipv4_unicast"></a>
### Nested schema for `peer_group.<key>.ipv4_unicast`

Optional:

- `addpath_tx_all` (Boolean) Use addpath to advertise all paths to a neighbor.
- `addpath_tx_per_as` (Boolean) Use addpath to advertise the bestpath per each neighboring AS.
- `allowas_in` (Object) Accept route that contains the local-as in the as-path. See the [nested schema](#nested--peer_group--ipv4_unicast--allowas_in).
- `as_override` (Boolean) Override ASN in outbound updates to configured neighbor local-as.
- `attribute_unchanged` (Object) BGP attributes are sent unchanged. See the [nested schema](#nested--peer_group--ipv4_unicast--attribute_unchanged).
- `capability_orf_prefix_list_receive` (Boolean) Capability to receive the ORF.
- `capability_orf_prefix_list_send` (Boolean) Capability to send the ORF.
- `conditionally_advertise_advertise_map` (String) Route-map to conditionally advertise routes. Value: a name with letters, digits, `-`, `_`, `.` and `+`.
- `conditionally_advertise_exist_map` (String) Advertise routes only if prefixes in exist-map are installed in BGP table. Value: a name with letters, digits, `-`, `_`, `.` and `+`.
- `conditionally_advertise_non_exist_map` (String) Advertise routes only if prefixes in non-exist-map are not installed in BGP table. Value: a name with letters, digits, `-`, `_`, `.` and `+`.
- `default_originate` (Object) Originate default route to this peer. See the [nested schema](#nested--peer_group--ipv4_unicast--default_originate).
- `disable_send_community_extended` (Boolean) Disable sending extended community attributes to this peer.
- `disable_send_community_standard` (Boolean) Disable sending standard community attributes to this peer.
- `distribute_list_export` (Number) Access-list to filter outgoing route updates to this peer-group. Value: 1 to 65535.
- `distribute_list_import` (Number) Access-list to filter incoming route updates from this peer-group. Value: 1 to 65535.
- `filter_list_export` (String) As-path-list to filter outgoing route updates to this peer.
- `filter_list_import` (String) As-path-list to filter incoming route updates from this peer.
- `maximum_prefix` (Number) Maximum number of prefixes to accept from this peer. Value: 1 to 4294967295.
- `maximum_prefix_out` (Number) Maximum number of prefixes to be sent to this peer. Value: 1 to 4294967295.
- `nexthop_self` (Object) Disable the next hop calculation for this peer. See the [nested schema](#nested--peer_group--ipv4_unicast--nexthop_self).
- `prefix_list_export` (String) IPv4-Prefix-list to filter outgoing route updates to this peer. Value: a name with letters, digits, `-` and `_`.
- `prefix_list_import` (String) IPv4-Prefix-list to filter incoming route updates from this peer. Value: a name with letters, digits, `-` and `_`.
- `remove_private_as` (Object) Remove private AS numbers from AS path in outbound route updates. See the [nested schema](#nested--peer_group--ipv4_unicast--remove_private_as).
- `route_map_export` (String) Route-map to filter outgoing route updates. Value: a name with letters, digits, `-`, `_`, `.` and `+`.
- `route_map_import` (String) Route-map to filter incoming route updates. Value: a name with letters, digits, `-`, `_`, `.` and `+`.
- `route_reflector_client` (Boolean) Peer is a route reflector client.
- `route_server_client` (Boolean) Peer is a route server client.
- `soft_reconfiguration_inbound` (Boolean) Enable inbound soft reconfiguration.
- `unsuppress_map` (String) Route-map to selectively unsuppress suppressed routes. Value: a name with letters, digits, `-`, `_`, `.` and `+`.
- `weight` (Number) Default weight for routes from this peer. Value: 1 to 65535.

<a id="nested--peer_group--ipv4_unicast--allowas_in"></a>
### Nested schema for `peer_group.<key>.ipv4_unicast.allowas_in`

Optional:

- `number` (Number) Number of occurrences of AS number. Value: 1 to 10.

<a id="nested--peer_group--ipv4_unicast--attribute_unchanged"></a>
### Nested schema for `peer_group.<key>.ipv4_unicast.attribute_unchanged`

Optional:

- `as_path` (Boolean) Send AS path unchanged.
- `med` (Boolean) Send multi-exit discriminator unchanged.
- `next_hop` (Boolean) Send nexthop unchanged.

<a id="nested--peer_group--ipv4_unicast--default_originate"></a>
### Nested schema for `peer_group.<key>.ipv4_unicast.default_originate`

Optional:

- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--peer_group--ipv4_unicast--nexthop_self"></a>
### Nested schema for `peer_group.<key>.ipv4_unicast.nexthop_self`

Optional:

- `force` (Boolean) Set the next hop to self for reflected routes.

<a id="nested--peer_group--ipv4_unicast--remove_private_as"></a>
### Nested schema for `peer_group.<key>.ipv4_unicast.remove_private_as`

Optional:

- `all` (Boolean) Remove private AS numbers to all AS numbers in outbound route updates.

<a id="nested--peer_group--ipv6_unicast"></a>
### Nested schema for `peer_group.<key>.ipv6_unicast`

Optional:

- `addpath_tx_all` (Boolean) Use addpath to advertise all paths to a neighbor.
- `addpath_tx_per_as` (Boolean) Use addpath to advertise the bestpath per each neighboring AS.
- `allowas_in` (Object) Accept route that contains the local-as in the as-path. See the [nested schema](#nested--peer_group--ipv6_unicast--allowas_in).
- `as_override` (Boolean) Override ASN in outbound updates to configured neighbor local-as.
- `attribute_unchanged` (Object) BGP attributes are sent unchanged. See the [nested schema](#nested--peer_group--ipv6_unicast--attribute_unchanged).
- `capability_orf_prefix_list_receive` (Boolean) Capability to receive the ORF.
- `capability_orf_prefix_list_send` (Boolean) Capability to send the ORF.
- `conditionally_advertise_advertise_map` (String) Route-map to conditionally advertise routes. Value: a name with letters, digits, `-`, `_`, `.` and `+`.
- `conditionally_advertise_exist_map` (String) Advertise routes only if prefixes in exist-map are installed in BGP table. Value: a name with letters, digits, `-`, `_`, `.` and `+`.
- `conditionally_advertise_non_exist_map` (String) Advertise routes only if prefixes in non-exist-map are not installed in BGP table. Value: a name with letters, digits, `-`, `_`, `.` and `+`.
- `default_originate` (Object) Originate default route to this peer. See the [nested schema](#nested--peer_group--ipv6_unicast--default_originate).
- `disable_send_community_extended` (Boolean) Disable sending extended community attributes to this peer.
- `disable_send_community_standard` (Boolean) Disable sending standard community attributes to this peer.
- `distribute_list_export` (Number) Access-list to filter outgoing route updates to this peer-group. Value: 1 to 65535.
- `distribute_list_import` (Number) Access-list to filter incoming route updates from this peer-group. Value: 1 to 65535.
- `filter_list_export` (String) As-path-list to filter outgoing route updates to this peer.
- `filter_list_import` (String) As-path-list to filter incoming route updates from this peer.
- `maximum_prefix` (Number) Maximum number of prefixes to accept from this peer. Value: 1 to 4294967295.
- `maximum_prefix_out` (Number) Maximum number of prefixes to be sent to this peer. Value: 1 to 4294967295.
- `nexthop_local_unchanged` (Boolean) Leave link-local nexthop unchanged for this peer.
- `nexthop_self` (Object) Disable the next hop calculation for this peer. See the [nested schema](#nested--peer_group--ipv6_unicast--nexthop_self).
- `prefix_list_export` (String) Prefix-list to filter outgoing route updates to this peer. Value: a name with letters, digits, `-` and `_`.
- `prefix_list_import` (String) Prefix-list to filter incoming route updates from this peer. Value: a name with letters, digits, `-` and `_`.
- `remove_private_as` (Object) Remove private AS numbers from AS path in outbound route updates. See the [nested schema](#nested--peer_group--ipv6_unicast--remove_private_as).
- `route_map_export` (String) Route-map to filter outgoing route updates. Value: a name with letters, digits, `-`, `_`, `.` and `+`.
- `route_map_import` (String) Route-map to filter incoming route updates. Value: a name with letters, digits, `-`, `_`, `.` and `+`.
- `route_reflector_client` (Boolean) Peer is a route reflector client.
- `route_server_client` (Boolean) Peer is a route server client.
- `soft_reconfiguration_inbound` (Boolean) Enable inbound soft reconfiguration.
- `unsuppress_map` (String) Route-map to selectively unsuppress suppressed routes. Value: a name with letters, digits, `-`, `_`, `.` and `+`.
- `weight` (Number) Default weight for routes from this peer. Value: 1 to 65535.

<a id="nested--peer_group--ipv6_unicast--allowas_in"></a>
### Nested schema for `peer_group.<key>.ipv6_unicast.allowas_in`

Optional:

- `number` (Number) Number of occurrences of AS number. Value: 1 to 10.

<a id="nested--peer_group--ipv6_unicast--attribute_unchanged"></a>
### Nested schema for `peer_group.<key>.ipv6_unicast.attribute_unchanged`

Optional:

- `as_path` (Boolean) Send AS path unchanged.
- `med` (Boolean) Send multi-exit discriminator unchanged.
- `next_hop` (Boolean) Send nexthop unchanged.

<a id="nested--peer_group--ipv6_unicast--default_originate"></a>
### Nested schema for `peer_group.<key>.ipv6_unicast.default_originate`

Optional:

- `route_map` (String) Specify route-map name to use. Value: a name with letters, digits, `-`, `_`, `.` and `+`.

<a id="nested--peer_group--ipv6_unicast--nexthop_self"></a>
### Nested schema for `peer_group.<key>.ipv6_unicast.nexthop_self`

Optional:

- `force` (Boolean) Set the next hop to self for reflected routes.

<a id="nested--peer_group--ipv6_unicast--remove_private_as"></a>
### Nested schema for `peer_group.<key>.ipv6_unicast.remove_private_as`

Optional:

- `all` (Boolean) Remove private AS numbers to all AS numbers in outbound route updates.

<a id="nested--peer_group--local_as"></a>
### Nested schema for `peer_group.<key>.local_as.<key>`

Optional:

- `no_prepend` (Object) Disable prepending local-as from/to updates for eBGP peers. See the [nested schema](#nested--peer_group--local_as--no_prepend).

<a id="nested--peer_group--local_as--no_prepend"></a>
### Nested schema for `peer_group.<key>.local_as.<key>.no_prepend`

Optional:

- `replace_as` (Boolean) Prepend only local-as from/to updates for eBGP peers.

<a id="nested--peer_group--local_role"></a>
### Nested schema for `peer_group.<key>.local_role.<key>`

Optional:

- `strict` (Boolean) Neighbor must send this exact capability, otherwise a role missmatch notification will be sent.

## Import

The ID is always `protocols bgp`.

```bash
tofu import vyos_bgp.main 'protocols bgp'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_bgp.main
  id = "protocols bgp"
}
```

## Related documents

- [`vyos_bgp_neighbor`](vyos_bgp_neighbor.md)
- [`vyos_route_map`](vyos_route_map.md)
- [`vyos_prefix_list`](vyos_prefix_list.md)
- [`vyos_vrf_bgp`](vyos_vrf_bgp.md)
- [Guide: BGP with two providers](../guides/bgp-edge.md)
