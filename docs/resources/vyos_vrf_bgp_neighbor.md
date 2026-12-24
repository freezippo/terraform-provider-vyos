# vyos_vrf_bgp_neighbor

<!-- cmd/gen makes this file. Do not change it. -->

BGP neighbor.

VyOS path: `vrf name {vrf} protocols bgp neighbor {address}`

## Import

```bash
tofu import vyos_vrf_bgp_neighbor.example '<vrf> <address>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `vrf` | string, required | Virtual Routing and Forwarding instance. A change replaces the resource. Rule: VRF instance name must be 15 characters or less and can not be named as regular network interfaces. A name must starts from a letter. |
| `address` | string, required | BGP neighbor. A change replaces the resource. |
| `advertisement_interval` | number | Minimum interval for sending routing updates. Rule: the range 0 to 600. |
| `bfd` | object | Enable Bidirectional Forwarding Detection (BFD) support. See the section below. |
| `capability_dynamic` | bool | Advertise dynamic capability to this neighbor. |
| `capability_extended_nexthop` | bool | Advertise extended-nexthop capability to this neighbor. |
| `capability_software_version` | bool | Advertise Software Version capability to the peer. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `disable_capability_negotiation` | bool | Disable capability negotiation with this neighbor. |
| `disable_connected_check` | bool | Allow peerings between eBGP peer using loopback/dummy address. |
| `ebgp_multihop` | number | Allow this EBGP neighbor to not be on a directly connected network. Rule: the range 1 to 255. |
| `enforce_first_as` | bool | Ensure the first AS in the AS path matches the peer AS. |
| `graceful_restart` | string | BGP graceful restart functionality. Rule: the pattern ^(?:(enable\|disable\|restart-helper))$. |
| `interface_peer_group` | string | Peer group for this peer. |
| `interface_remote_as` | string | Neighbor BGP AS number. |
| `interface_source_interface` | string | Interface used to establish connection. |
| `interface_v6only_peer_group` | string | Peer group for this peer. |
| `interface_v6only_remote_as` | string | Neighbor BGP AS number. |
| `ipv4_unicast` | object | IPv4 BGP neighbor parameters. See the section below. |
| `ipv6_unicast` | object | IPv6 BGP neighbor parameters. See the section below. |
| `local_as` | map of objects | Specify alternate ASN for this BGP process. Key rule: the range 1 to 4294967294. See the section below. |
| `local_role` | map of objects | Local role for BGP neighbor (RFC9234). Key rule: BGP local-role must be one of the following: customer, peer, provider, rs-client or rs-server. See the section below. |
| `override_capability` | bool | Ignore capability negotiation with specified neighbor. |
| `passive` | bool | Do not initiate a session with this neighbor. |
| `password` | string, sensitive | BGP MD5 password. |
| `path_attribute_discard` | set of string | Drop specified attributes from incoming UPDATE messages. Rule: the range 1 to 255. |
| `path_attribute_treat_as_withdraw` | number | Treat-as-withdraw any incoming BGP UPDATE messages that contain the specified attribute. Rule: the range 1 to 255. |
| `peer_group` | string | Peer group for this peer. |
| `port` | number | Port number used by connection. Rule: Port number must be in range 1 to 65535. |
| `remote_as` | string | Neighbor BGP AS number. |
| `shutdown` | bool | Administratively shutdown this neighbor. |
| `solo` | bool | Do not send back prefixes learned from the neighbor. |
| `strict_capability_match` | bool | Enable strict capability negotiation. |
| `timers_connect` | number | BGP connect timer for this neighbor. Rule: the range 0 to 65535. |
| `timers_holdtime` | number | Hold timer. Rule: the range 0 to 65535. |
| `timers_keepalive` | number | BGP keepalive interval for this neighbor. Rule: the range 1 to 65535. |
| `ttl_security_hops` | number | Number of the maximum number of hops to the BGP peer. Rule: the range 1 to 254. |
| `update_source` | string | Source IP of routing updates. |

### `bfd`

| Attribute | Type | Description |
|---|---|---|
| `check_control_plane_failure` | bool | Allow to write CBIT independence in BFD outgoing packets and read both C-BIT value of BFD and lookup BGP peer status. |
| `profile` | string | Use settings from BFD profile. |

### `ipv4_unicast`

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

### `ipv4_unicast.allowas_in`

| Attribute | Type | Description |
|---|---|---|
| `number` | number | Number of occurrences of AS number. Rule: the range 1 to 10. |

### `ipv4_unicast.attribute_unchanged`

| Attribute | Type | Description |
|---|---|---|
| `as_path` | bool | Send AS path unchanged. |
| `med` | bool | Send multi-exit discriminator unchanged. |
| `next_hop` | bool | Send nexthop unchanged. |

### `ipv4_unicast.default_originate`

| Attribute | Type | Description |
|---|---|---|
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `ipv4_unicast.nexthop_self`

| Attribute | Type | Description |
|---|---|---|
| `force` | bool | Set the next hop to self for reflected routes. |

### `ipv4_unicast.remove_private_as`

| Attribute | Type | Description |
|---|---|---|
| `all` | bool | Remove private AS numbers to all AS numbers in outbound route updates. |

### `ipv6_unicast`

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

### `ipv6_unicast.allowas_in`

| Attribute | Type | Description |
|---|---|---|
| `number` | number | Number of occurrences of AS number. Rule: the range 1 to 10. |

### `ipv6_unicast.attribute_unchanged`

| Attribute | Type | Description |
|---|---|---|
| `as_path` | bool | Send AS path unchanged. |
| `med` | bool | Send multi-exit discriminator unchanged. |
| `next_hop` | bool | Send nexthop unchanged. |

### `ipv6_unicast.default_originate`

| Attribute | Type | Description |
|---|---|---|
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `ipv6_unicast.nexthop_self`

| Attribute | Type | Description |
|---|---|---|
| `force` | bool | Set the next hop to self for reflected routes. |

### `ipv6_unicast.remove_private_as`

| Attribute | Type | Description |
|---|---|---|
| `all` | bool | Remove private AS numbers to all AS numbers in outbound route updates. |

### `local_as.<key>`

| Attribute | Type | Description |
|---|---|---|
| `no_prepend` | object | Disable prepending local-as from/to updates for eBGP peers. See the section below. |

### `local_as.<key>.no_prepend`

| Attribute | Type | Description |
|---|---|---|
| `replace_as` | bool | Prepend only local-as from/to updates for eBGP peers. |

### `local_role.<key>`

| Attribute | Type | Description |
|---|---|---|
| `strict` | bool | Neighbor must send this exact capability, otherwise a role missmatch notification will be sent. |
