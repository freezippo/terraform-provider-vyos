# vyos_vrf_bgp

<!-- cmd/gen makes this file. Do not change it. -->

Border Gateway Protocol (BGP).

VyOS path: `vrf name {vrf} protocols bgp`

## Import

```bash
tofu import vyos_vrf_bgp.example '<vrf>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `vrf` | string, required | Virtual Routing and Forwarding instance. A change replaces the resource. Rule: VRF instance name must be 15 characters or less and can not be named as regular network interfaces. A name must starts from a letter. |
| `ipv4_unicast` | object | IPv4 BGP settings. See the section below. |
| `ipv6_unicast` | object | IPv6 BGP settings. See the section below. |
| `listen_limit` | number | Maximum number of dynamic neighbors that can be created. Rule: the range 1 to 5000. |
| `listen_range` | map of objects | BGP dynamic neighbors listen range. Key rule: the VyOS format ipv4-prefix or the VyOS format ipv6-prefix. See the section below. |
| `parameters_allow_martian_nexthop` | bool | Allow Martian nexthops to be received in the NLRI from a peer. |
| `parameters_always_compare_med` | bool | Always compare MEDs from different neighbors. |
| `parameters_bestpath_as_path_confed` | bool | Compare AS-path lengths including confederation sets and sequences. |
| `parameters_bestpath_as_path_ignore` | bool | Ignore AS-path length in selecting a route. |
| `parameters_bestpath_as_path_multipath_relax` | bool | Allow load sharing across routes that have different AS paths (but same length). |
| `parameters_bestpath_bandwidth` | string | Link Bandwidth attribute. Rule: the pattern ^(?:(default-weight-for-missing\|ignore\|skip-missing))$. |
| `parameters_bestpath_compare_routerid` | bool | Compare the router-id for identical EBGP paths. |
| `parameters_bestpath_med` | set of string | MED attribute comparison parameters. Rule: the pattern ^(?:(confed\|missing-as-worst))$. |
| `parameters_bestpath_peer_type_multipath_relax` | bool | Allow load sharing across routes learned from different peer types. |
| `parameters_cluster_id` | string | Route-reflector cluster-id. Rule: the VyOS format ipv4-address. |
| `parameters_conditional_advertisement_timer` | number | Set period to rescan BGP table to check if condition is met. Rule: the range 5 to 240. VyOS default: `60`. |
| `parameters_confederation_identifier` | number | Confederation AS identifier. Rule: the range 1 to 4294967294. |
| `parameters_confederation_peers` | set of string | Peer ASs in the BGP confederation. Rule: the range 1 to 4294967294. |
| `parameters_dampening_half_life` | number | Half-life time for dampening. Rule: the range 1 to 45. |
| `parameters_dampening_max_suppress_time` | number | Maximum duration to suppress a stable route. Rule: the range 1 to 255. |
| `parameters_dampening_re_use` | number | Threshold to start reusing a route. Rule: the range 1 to 20000. |
| `parameters_dampening_start_suppress_time` | number | When to start suppressing a route. Rule: the range 1 to 20000. |
| `parameters_default_local_pref` | number | Default local preference. Rule: the range 0 to 4294967295. |
| `parameters_deterministic_med` | bool | Compare MEDs between different peers in the same AS. |
| `parameters_disable_ebgp_connected_route_check` | bool | Disable checking if nexthop is connected on eBGP session. |
| `parameters_distance_global_external` | number | Administrative distance for external BGP routes. Rule: the range 1 to 255. |
| `parameters_distance_global_internal` | number | Administrative distance for internal BGP routes. Rule: the range 1 to 255. |
| `parameters_distance_global_local` | number | Administrative distance for local BGP routes. Rule: the range 1 to 255. |
| `parameters_distance_prefix` | map of objects | Administrative distance for a specific BGP prefix. Key rule: the VyOS format ipv4-prefix. See the section below. |
| `parameters_ebgp_requires_policy` | bool | Require in and out policy for eBGP peers (RFC8212). |
| `parameters_fast_convergence` | bool | Teardown sessions immediately whenever peer becomes unreachable. |
| `parameters_graceful_restart_stalepath_time` | number | Maximum time to hold onto restarting neighbors stale paths. Rule: the range 1 to 3600. |
| `parameters_graceful_shutdown` | bool | Graceful shutdown. |
| `parameters_labeled_unicast` | string | BGP Labeled-unicast options. Rule: the pattern ^(?:(explicit-null\|ipv4-explicit-null\|ipv6-explicit-null))$. |
| `parameters_log_neighbor_changes` | bool | Log neighbor up/down changes and reset reason. |
| `parameters_minimum_holdtime` | number | BGP minimum holdtime. Rule: the range 1 to 65535. |
| `parameters_network_import_check` | bool | Enable IGP route check for network statements. |
| `parameters_no_client_to_client_reflection` | bool | Disable client to client route reflection. |
| `parameters_no_fast_external_failover` | bool | Disable immediate session reset on peer link down event. |
| `parameters_no_hard_administrative_reset` | bool | Do not send hard reset CEASE Notification for 'Administrative Reset'. |
| `parameters_no_ipv6_auto_ra` | bool |  |
| `parameters_no_suppress_duplicates` | bool | Disable suppress duplicate updates if the route actually not changed. |
| `parameters_reject_as_sets` | bool | Reject routes with AS_SET or AS_CONFED_SET flag. |
| `parameters_route_reflector_allow_outbound_policy` | bool | Route reflector client allow policy outbound. |
| `parameters_router_id` | string | Override default router identifier. Rule: the VyOS format ipv4-address. |
| `parameters_shutdown` | bool | Administrative shutdown of the BGP instance. |
| `parameters_suppress_fib_pending` | bool | Advertise only routes that are programmed in kernel to peers. |
| `parameters_tcp_keepalive_idle` | number | TCP keepalive idle time. Rule: the range 1 to 65535. |
| `parameters_tcp_keepalive_interval` | number | TCP keepalive interval. Rule: the range 1 to 65535. |
| `parameters_tcp_keepalive_probes` | number | TCP keepalive maximum probes. Rule: the range 1 to 30. |
| `peer_group` | map of objects | Name of peer-group. Key rule: the pattern ^(?:[-_a-zA-Z0-9]+)$. See the section below. |
| `system_as` | number, required | Autonomous System Number (ASN). Rule: the range 1 to 4294967294. |
| `timers_holdtime` | number | Hold timer. Rule: the range 0 to 65535. |
| `timers_keepalive` | number | BGP keepalive interval for this neighbor. Rule: the range 1 to 65535. |

### `ipv4_unicast`

| Attribute | Type | Description |
|---|---|---|
| `aggregate_address` | map of objects | BGP aggregate network. Key rule: the VyOS format ipv4-prefix. See the section below. |
| `distance_external` | number | eBGP routes administrative distance. Rule: the range 1 to 255. |
| `distance_internal` | number | iBGP routes administrative distance. Rule: the range 1 to 255. |
| `distance_local` | number | Locally originated BGP routes administrative distance. Rule: the range 1 to 255. |
| `distance_prefix` | map of objects | Administrative distance for a specific BGP prefix. Key rule: the VyOS format ipv4-prefix. See the section below. |
| `maximum_paths_ebgp` | number | eBGP maximum paths. Rule: the range 1 to 256. |
| `maximum_paths_ibgp` | number | iBGP maximum paths. Rule: the range 1 to 256. |
| `network` | map of objects | BGP network. Key rule: the VyOS format ipv4-prefix. See the section below. |
| `redistribute_babel` | object | Redistribute Babel routes into BGP. See the section below. |
| `redistribute_connected` | object | Redistribute connected routes into BGP. See the section below. |
| `redistribute_isis` | object | Redistribute IS-IS routes into BGP. See the section below. |
| `redistribute_kernel` | object | Redistribute kernel routes into BGP. See the section below. |
| `redistribute_nhrp` | object | See the section below. |
| `redistribute_ospf` | object | Redistribute OSPF routes into BGP. See the section below. |
| `redistribute_rip` | object | Redistribute RIP routes into BGP. See the section below. |
| `redistribute_static` | object | Redistribute static routes into BGP. See the section below. |
| `redistribute_table` | map of objects | Redistribute non-main Kernel Routing Table. See the section below. |

### `ipv4_unicast.aggregate_address.<key>`

| Attribute | Type | Description |
|---|---|---|
| `as_set` | bool | Generate AS-set path information for this aggregate address. |
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |
| `summary_only` | bool | Announce the aggregate summary network only. |

### `ipv4_unicast.distance_prefix.<key>`

| Attribute | Type | Description |
|---|---|---|
| `distance` | number, required | Administrative distance for prefix. Rule: the range 1 to 255. |

### `ipv4_unicast.network.<key>`

| Attribute | Type | Description |
|---|---|---|
| `backdoor` | bool | Network as a backdoor route. |
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `ipv4_unicast.redistribute_babel`

| Attribute | Type | Description |
|---|---|---|
| `metric` | string | Metric for redistributed routes. |
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `ipv4_unicast.redistribute_connected`

| Attribute | Type | Description |
|---|---|---|
| `metric` | string | Metric for redistributed routes. |
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `ipv4_unicast.redistribute_isis`

| Attribute | Type | Description |
|---|---|---|
| `metric` | string | Metric for redistributed routes. |
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `ipv4_unicast.redistribute_kernel`

| Attribute | Type | Description |
|---|---|---|
| `metric` | string | Metric for redistributed routes. |
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `ipv4_unicast.redistribute_nhrp`

| Attribute | Type | Description |
|---|---|---|
| `metric` | string |  |
| `route_map` | string |  |

### `ipv4_unicast.redistribute_ospf`

| Attribute | Type | Description |
|---|---|---|
| `metric` | string | Metric for redistributed routes. |
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `ipv4_unicast.redistribute_rip`

| Attribute | Type | Description |
|---|---|---|
| `metric` | string | Metric for redistributed routes. |
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `ipv4_unicast.redistribute_static`

| Attribute | Type | Description |
|---|---|---|
| `metric` | string | Metric for redistributed routes. |
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `ipv4_unicast.redistribute_table.<key>`

| Attribute | Type | Description |
|---|---|---|
| `metric` | string |  |
| `route_map` | string |  |

### `ipv6_unicast`

| Attribute | Type | Description |
|---|---|---|
| `aggregate_address` | map of objects | BGP aggregate network. Key rule: the VyOS format ipv6-prefix. See the section below. |
| `distance_external` | number | eBGP routes administrative distance. Rule: the range 1 to 255. |
| `distance_internal` | number | iBGP routes administrative distance. Rule: the range 1 to 255. |
| `distance_local` | number | Locally originated BGP routes administrative distance. Rule: the range 1 to 255. |
| `distance_prefix` | map of objects | Administrative distance for a specific BGP prefix. Key rule: the VyOS format ipv6-prefix. See the section below. |
| `maximum_paths_ebgp` | number | eBGP maximum paths. Rule: the range 1 to 256. |
| `maximum_paths_ibgp` | number | iBGP maximum paths. Rule: the range 1 to 256. |
| `network` | map of objects | BGP network. Key rule: the VyOS format ipv6-prefix. See the section below. |
| `redistribute_babel` | object | Redistribute Babel routes into BGP. See the section below. |
| `redistribute_connected` | object | Redistribute connected routes into BGP. See the section below. |
| `redistribute_isis` | object | See the section below. |
| `redistribute_kernel` | object | Redistribute kernel routes into BGP. See the section below. |
| `redistribute_nhrp` | object | See the section below. |
| `redistribute_ospfv3` | object | Redistribute OSPFv3 routes into BGP. See the section below. |
| `redistribute_ripng` | object | Redistribute RIPng routes into BGP. See the section below. |
| `redistribute_static` | object | Redistribute static routes into BGP. See the section below. |

### `ipv6_unicast.aggregate_address.<key>`

| Attribute | Type | Description |
|---|---|---|
| `as_set` | bool | Generate AS-set path information for this aggregate address. |
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |
| `summary_only` | bool | Announce the aggregate summary network only. |

### `ipv6_unicast.distance_prefix.<key>`

| Attribute | Type | Description |
|---|---|---|
| `distance` | number, required | Administrative distance for prefix. Rule: the range 1 to 255. |

### `ipv6_unicast.network.<key>`

| Attribute | Type | Description |
|---|---|---|
| `path_limit` | number | AS-path hopcount limit. Rule: the range 0 to 255. |
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `ipv6_unicast.redistribute_babel`

| Attribute | Type | Description |
|---|---|---|
| `metric` | string | Metric for redistributed routes. |
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `ipv6_unicast.redistribute_connected`

| Attribute | Type | Description |
|---|---|---|
| `metric` | string | Metric for redistributed routes. |
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `ipv6_unicast.redistribute_isis`

| Attribute | Type | Description |
|---|---|---|
| `metric` | string |  |
| `route_map` | string |  |

### `ipv6_unicast.redistribute_kernel`

| Attribute | Type | Description |
|---|---|---|
| `metric` | string | Metric for redistributed routes. |
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `ipv6_unicast.redistribute_nhrp`

| Attribute | Type | Description |
|---|---|---|
| `metric` | string |  |
| `route_map` | string |  |

### `ipv6_unicast.redistribute_ospfv3`

| Attribute | Type | Description |
|---|---|---|
| `metric` | string | Metric for redistributed routes. |
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `ipv6_unicast.redistribute_ripng`

| Attribute | Type | Description |
|---|---|---|
| `metric` | string | Metric for redistributed routes. |
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `ipv6_unicast.redistribute_static`

| Attribute | Type | Description |
|---|---|---|
| `metric` | string | Metric for redistributed routes. |
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `listen_range.<key>`

| Attribute | Type | Description |
|---|---|---|
| `peer_group` | string, required | Peer group for this peer. |

### `parameters_distance_prefix.<key>`

| Attribute | Type | Description |
|---|---|---|
| `distance` | number, required | Administrative distance for prefix. Rule: the range 1 to 255. |

### `peer_group.<key>`

| Attribute | Type | Description |
|---|---|---|
| `bfd` | object | Enable Bidirectional Forwarding Detection (BFD) support. See the section below. |
| `capability_dynamic` | bool | Advertise dynamic capability to this neighbor. |
| `capability_extended_nexthop` | bool | Advertise extended-nexthop capability to this neighbor. |
| `capability_software_version` | bool | Advertise Software Version capability to the peer. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `disable_capability_negotiation` | bool | Disable capability negotiation with this neighbor. |
| `disable_connected_check` | bool | Allow peerings between eBGP peer using loopback/dummy address. |
| `ebgp_multihop` | number | Allow this EBGP neighbor to not be on a directly connected network. Rule: the range 1 to 255. |
| `graceful_restart` | string | BGP graceful restart functionality. Rule: the pattern ^(?:(enable\|disable\|restart-helper))$. |
| `ipv4_unicast` | object | IPv4 BGP neighbor parameters. See the section below. |
| `ipv6_unicast` | object | IPv6 BGP neighbor parameters. See the section below. |
| `local_as` | map of objects | Specify alternate ASN for this BGP process. Key rule: the range 1 to 4294967294. See the section below. |
| `local_role` | map of objects | Local role for BGP neighbor (RFC9234). Key rule: BGP local-role must be one of the following: customer, peer, provider, rs-client or rs-server. See the section below. |
| `override_capability` | bool | Ignore capability negotiation with specified neighbor. |
| `passive` | bool | Do not initiate a session with this neighbor. |
| `password` | string, sensitive | BGP MD5 password. |
| `path_attribute_discard` | set of string | Drop specified attributes from incoming UPDATE messages. Rule: the range 1 to 255. |
| `path_attribute_treat_as_withdraw` | number | Treat-as-withdraw any incoming BGP UPDATE messages that contain the specified attribute. Rule: the range 1 to 255. |
| `port` | number | Port number used by connection. Rule: Port number must be in range 1 to 65535. |
| `remote_as` | string | Neighbor BGP AS number. |
| `shutdown` | bool | Administratively shutdown this neighbor. |
| `solo` | bool |  |
| `ttl_security_hops` | number | Number of the maximum number of hops to the BGP peer. Rule: the range 1 to 254. |
| `update_source` | string | Source IP of routing updates. |

### `peer_group.<key>.bfd`

| Attribute | Type | Description |
|---|---|---|
| `check_control_plane_failure` | bool | Allow to write CBIT independence in BFD outgoing packets and read both C-BIT value of BFD and lookup BGP peer status. |
| `profile` | string | Use settings from BFD profile. |

### `peer_group.<key>.ipv4_unicast`

| Attribute | Type | Description |
|---|---|---|
| `addpath_tx_all` | bool | Use addpath to advertise all paths to a neighbor. |
| `addpath_tx_per_as` | bool | Use addpath to advertise the bestpath per each neighboring AS. |
| `allowas_in` | object | Accept route that contains the local-as in the as-path. See the section below. |
| `as_override` | bool | Override ASN in outbound updates to configured neighbor local-as. |
| `attribute_unchanged` | object | BGP attributes are sent unchanged. See the section below. |
| `capability_orf_prefix_list_receive` | bool | Capability to receive the ORF. |
| `capability_orf_prefix_list_send` | bool | Capability to send the ORF. |
| `conditionally_advertise_advertise_map` | string | Route-map to conditionally advertise routes. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |
| `conditionally_advertise_exist_map` | string | Advertise routes only if prefixes in exist-map are installed in BGP table. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |
| `conditionally_advertise_non_exist_map` | string | Advertise routes only if prefixes in non-exist-map are not installed in BGP table. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |
| `default_originate` | object | Originate default route to this peer. See the section below. |
| `disable_send_community_extended` | bool | Disable sending extended community attributes to this peer. |
| `disable_send_community_standard` | bool | Disable sending standard community attributes to this peer. |
| `distribute_list_export` | number | Access-list to filter outgoing route updates to this peer-group. Rule: the range 1 to 65535. |
| `distribute_list_import` | number | Access-list to filter incoming route updates from this peer-group. Rule: the range 1 to 65535. |
| `filter_list_export` | string | As-path-list to filter outgoing route updates to this peer. |
| `filter_list_import` | string | As-path-list to filter incoming route updates from this peer. |
| `maximum_prefix` | number | Maximum number of prefixes to accept from this peer. Rule: the range 1 to 4294967295. |
| `maximum_prefix_out` | number | Maximum number of prefixes to be sent to this peer. Rule: the range 1 to 4294967295. |
| `nexthop_self` | object | Disable the next hop calculation for this peer. See the section below. |
| `prefix_list_export` | string | IPv4-Prefix-list to filter outgoing route updates to this peer. Rule: Name of prefix-list can only contain alpha-numeric letters, hyphen and underscores. |
| `prefix_list_import` | string | IPv4-Prefix-list to filter incoming route updates from this peer. Rule: Name of prefix-list can only contain alpha-numeric letters, hyphen and underscores. |
| `remove_private_as` | object | Remove private AS numbers from AS path in outbound route updates. See the section below. |
| `route_map_export` | string | Route-map to filter outgoing route updates. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |
| `route_map_import` | string | Route-map to filter incoming route updates. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |
| `route_reflector_client` | bool | Peer is a route reflector client. |
| `route_server_client` | bool | Peer is a route server client. |
| `soft_reconfiguration_inbound` | bool | Enable inbound soft reconfiguration. |
| `unsuppress_map` | string | Route-map to selectively unsuppress suppressed routes. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |
| `weight` | number | Default weight for routes from this peer. Rule: the range 1 to 65535. |

### `peer_group.<key>.ipv4_unicast.allowas_in`

| Attribute | Type | Description |
|---|---|---|
| `number` | number | Number of occurrences of AS number. Rule: the range 1 to 10. |

### `peer_group.<key>.ipv4_unicast.attribute_unchanged`

| Attribute | Type | Description |
|---|---|---|
| `as_path` | bool | Send AS path unchanged. |
| `med` | bool | Send multi-exit discriminator unchanged. |
| `next_hop` | bool | Send nexthop unchanged. |

### `peer_group.<key>.ipv4_unicast.default_originate`

| Attribute | Type | Description |
|---|---|---|
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `peer_group.<key>.ipv4_unicast.nexthop_self`

| Attribute | Type | Description |
|---|---|---|
| `force` | bool | Set the next hop to self for reflected routes. |

### `peer_group.<key>.ipv4_unicast.remove_private_as`

| Attribute | Type | Description |
|---|---|---|
| `all` | bool | Remove private AS numbers to all AS numbers in outbound route updates. |

### `peer_group.<key>.ipv6_unicast`

| Attribute | Type | Description |
|---|---|---|
| `addpath_tx_all` | bool | Use addpath to advertise all paths to a neighbor. |
| `addpath_tx_per_as` | bool | Use addpath to advertise the bestpath per each neighboring AS. |
| `allowas_in` | object | Accept route that contains the local-as in the as-path. See the section below. |
| `as_override` | bool | Override ASN in outbound updates to configured neighbor local-as. |
| `attribute_unchanged` | object | BGP attributes are sent unchanged. See the section below. |
| `capability_orf_prefix_list_receive` | bool | Capability to receive the ORF. |
| `capability_orf_prefix_list_send` | bool | Capability to send the ORF. |
| `conditionally_advertise_advertise_map` | string | Route-map to conditionally advertise routes. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |
| `conditionally_advertise_exist_map` | string | Advertise routes only if prefixes in exist-map are installed in BGP table. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |
| `conditionally_advertise_non_exist_map` | string | Advertise routes only if prefixes in non-exist-map are not installed in BGP table. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |
| `default_originate` | object | Originate default route to this peer. See the section below. |
| `disable_send_community_extended` | bool | Disable sending extended community attributes to this peer. |
| `disable_send_community_standard` | bool | Disable sending standard community attributes to this peer. |
| `distribute_list_export` | number | Access-list to filter outgoing route updates to this peer-group. Rule: the range 1 to 65535. |
| `distribute_list_import` | number | Access-list to filter incoming route updates from this peer-group. Rule: the range 1 to 65535. |
| `filter_list_export` | string | As-path-list to filter outgoing route updates to this peer. |
| `filter_list_import` | string | As-path-list to filter incoming route updates from this peer. |
| `maximum_prefix` | number | Maximum number of prefixes to accept from this peer. Rule: the range 1 to 4294967295. |
| `maximum_prefix_out` | number | Maximum number of prefixes to be sent to this peer. Rule: the range 1 to 4294967295. |
| `nexthop_local_unchanged` | bool | Leave link-local nexthop unchanged for this peer. |
| `nexthop_self` | object | Disable the next hop calculation for this peer. See the section below. |
| `prefix_list_export` | string | Prefix-list to filter outgoing route updates to this peer. Rule: Name of prefix-list6 can only contain alpha-numeric letters, hyphen and underscores. |
| `prefix_list_import` | string | Prefix-list to filter incoming route updates from this peer. Rule: Name of prefix-list6 can only contain alpha-numeric letters, hyphen and underscores. |
| `remove_private_as` | object | Remove private AS numbers from AS path in outbound route updates. See the section below. |
| `route_map_export` | string | Route-map to filter outgoing route updates. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |
| `route_map_import` | string | Route-map to filter incoming route updates. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |
| `route_reflector_client` | bool | Peer is a route reflector client. |
| `route_server_client` | bool | Peer is a route server client. |
| `soft_reconfiguration_inbound` | bool | Enable inbound soft reconfiguration. |
| `unsuppress_map` | string | Route-map to selectively unsuppress suppressed routes. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |
| `weight` | number | Default weight for routes from this peer. Rule: the range 1 to 65535. |

### `peer_group.<key>.ipv6_unicast.allowas_in`

| Attribute | Type | Description |
|---|---|---|
| `number` | number | Number of occurrences of AS number. Rule: the range 1 to 10. |

### `peer_group.<key>.ipv6_unicast.attribute_unchanged`

| Attribute | Type | Description |
|---|---|---|
| `as_path` | bool | Send AS path unchanged. |
| `med` | bool | Send multi-exit discriminator unchanged. |
| `next_hop` | bool | Send nexthop unchanged. |

### `peer_group.<key>.ipv6_unicast.default_originate`

| Attribute | Type | Description |
|---|---|---|
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `peer_group.<key>.ipv6_unicast.nexthop_self`

| Attribute | Type | Description |
|---|---|---|
| `force` | bool | Set the next hop to self for reflected routes. |

### `peer_group.<key>.ipv6_unicast.remove_private_as`

| Attribute | Type | Description |
|---|---|---|
| `all` | bool | Remove private AS numbers to all AS numbers in outbound route updates. |

### `peer_group.<key>.local_as.<key>`

| Attribute | Type | Description |
|---|---|---|
| `no_prepend` | object | Disable prepending local-as from/to updates for eBGP peers. See the section below. |

### `peer_group.<key>.local_as.<key>.no_prepend`

| Attribute | Type | Description |
|---|---|---|
| `replace_as` | bool | Prepend only local-as from/to updates for eBGP peers. |

### `peer_group.<key>.local_role.<key>`

| Attribute | Type | Description |
|---|---|---|
| `strict` | bool | Neighbor must send this exact capability, otherwise a role missmatch notification will be sent. |
