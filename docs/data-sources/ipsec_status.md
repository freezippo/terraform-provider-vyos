---
page_title: "vyos_ipsec_status Data Source"
subcategory: "VPN"
description: |-
  Reads the state of the IPsec connections.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_ipsec_status (Data Source)

Reads the state of the IPsec connections. The result contains all configured peers, also the peers that are down.

## Example Usage

```hcl
check "vpn" {
  data "vyos_ipsec_status" "current" {
    wait_for_up = ["site-b"]
    timeout     = "2m"
  }

  assert {
    condition     = data.vyos_ipsec_status.current.peers["site-b"].ike_version == "IKEv2"
    error_message = "The VPN to site B does not use IKEv2."
  }
}
```

## Notes

- Set `depends_on` to the peer resource. Without it, OpenTofu can read the state before it configures the VPN.
- A peer with `connection_type = "none"` waits for the other side. If the other side does not start the connection, `wait_for_up` ends with an error.
- The data comes from the table of `show vpn ipsec connections`, because VyOS has no JSON for it. If VyOS changes the table, the data source gives an error, and not an incorrect state.

## Schema

### Optional

- `timeout` (String) Time limit of wait\_for\_up, for example 90s or 5m. After this time, the data source gives an error. Default: 60s.
- `wait_for_up` (Set of String) Names of peers, for example ["site-b"]. The data source waits until IKE and all tunnels of each peer are up.

### Read-Only

- `peers` (Map of Object) State of all configured peers, also of the peers that are down. The map key is the name of the peer. See the [nested schema](#nested--peers).

<a id="nested--peers"></a>
### Nested schema for `peers.<key>`

Read-Only:

- `ike_proposal` (String) Encryption, key size, hash and DH group of the IKE connection, for example AES\_GCM/256/None/ECP\_256. Null if IKE is down.
- `ike_state` (String) State of the IKE connection: up or down.
- `ike_version` (String) Version of IKE, for example IKEv2.
- `local_id` (String) ID of this router.
- `remote_addresses` (List of String) Addresses of the peer.
- `remote_id` (String) ID of the peer.
- `tunnels` (Map of Object) State of the tunnels. The map key is vti for a route-based VPN, or tunnel- and the number, for example tunnel-0. See the [nested schema](#nested--peers--tunnels).
- `up` (Boolean) IKE and all tunnels of the peer are up.

<a id="nested--peers--tunnels"></a>
### Nested schema for `peers.<key>.tunnels.<key>`

Read-Only:

- `local_prefixes` (List of String) Networks on this side. A route-based VPN has 0.0.0.0/0 and ::/0.
- `proposal` (String) Encryption, key size, hash and DH group of the tunnel. Null if the tunnel is down.
- `remote_prefixes` (List of String) Networks on the side of the peer.
- `state` (String) State of the IPsec connection: up or down.

## Related documents

- [`vyos_ipsec_site_to_site_peer`](../resources/ipsec_site_to_site_peer.md)
- [Guide: VPN and BGP with checks](../guides/vpn-with-checks.md)
- [Guide: Solve problems with data sources](../guides/data-source-recipes.md)
