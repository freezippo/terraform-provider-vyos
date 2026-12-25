---
page_title: "VPN and BGP with checks"
---

# VPN and BGP with checks

A successful `tofu apply` tells you that VyOS accepted the configuration. It does not tell you that the tunnel is up. This guide adds BGP to the [site-to-site VPN](site-to-site-vpn.md), and OpenTofu then examines the tunnel and the BGP session after each apply.

```text
 10.1.0.0/16 -- [ site A, AS 65001 ] ===== IPsec ===== [ site B, AS 65002 ] -- 10.2.0.0/16
                  vti1 10.0.255.1       BGP         vti1 10.0.255.2
```

## Configuration of site A

<!-- file: examples/guides/vpn-with-checks/main.tf -->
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

variable "psk" {
  description = "Pre-shared key. Make it with: openssl rand -base64 32"
  type        = string
  sensitive   = true
}

# Exchange the values of "local" and "remote" on the other router.
locals {
  local  = { address = "203.0.113.2", tunnel = "10.0.255.1", network = "10.1.0.0/16", asn = 65001 }
  remote = { address = "198.51.100.2", tunnel = "10.0.255.2", network = "10.2.0.0/16", asn = 65002 }
}

resource "vyos_ipsec" "main" {
  options_disable_route_autoinstall = true # the routing table selects the traffic
}

resource "vyos_ipsec_ike_group" "main" {
  name                = "SITE"
  key_exchange        = "ikev2"
  lifetime            = 28800
  dead_peer_detection = { action = "restart", interval = 15 }
  proposal            = { 10 = { encryption = "aes256gcm128", hash = "sha256", dh_group = 19 } }
}

resource "vyos_ipsec_esp_group" "main" {
  name     = "SITE"
  lifetime = 3600
  pfs      = "dh-group19"
  proposal = { 10 = { encryption = "aes256gcm128", hash = "sha256" } }
}

resource "vyos_ipsec_psk" "site_b" {
  name   = "site-b"
  ids    = [local.local.address, local.remote.address]
  secret = var.psk
}

resource "vyos_interface_vti" "site_b" {
  name          = "vti1"
  description   = "Site B"
  addresses     = ["${local.local.tunnel}/30"]
  mtu           = 1400
  ip_adjust_mss = "clamp-mss-to-pmtu"
}

resource "vyos_ipsec_site_to_site_peer" "site_b" {
  name                     = "site-b"
  description              = "Site B"
  authentication_mode      = "pre-shared-secret"
  authentication_local_id  = local.local.address
  authentication_remote_id = local.remote.address
  connection_type          = "initiate" # "none" on the other router
  ike_group                = vyos_ipsec_ike_group.main.name
  local_address            = local.local.address
  remote_addresses         = [local.remote.address]
  vti_bind                 = vyos_interface_vti.site_b.name
  vti_esp_group            = vyos_ipsec_esp_group.main.name

  depends_on = [vyos_ipsec.main, vyos_ipsec_psk.site_b]
}

# BGP announces a network only if the routing table contains it. The routes to the subnets have priority over this route.
resource "vyos_static_route" "own" {
  prefix    = local.local.network
  blackhole = { distance = 254 }
}

resource "vyos_bgp" "main" {
  system_as    = local.local.asn
  ipv4_unicast = { network = { (local.local.network) = {} } }
  depends_on   = [vyos_static_route.own]
}

resource "vyos_bgp_neighbor" "site_b" {
  address      = local.remote.tunnel
  description  = "Site B"
  remote_as    = local.remote.asn
  ipv4_unicast = {}
  depends_on   = [vyos_bgp.main, vyos_ipsec_site_to_site_peer.site_b]
}

check "vpn" {
  data "vyos_ipsec_status" "current" {
    wait_for_up = [vyos_ipsec_site_to_site_peer.site_b.name]
    timeout     = "90s"
    depends_on  = [vyos_ipsec_site_to_site_peer.site_b]
  }

  assert {
    condition     = data.vyos_ipsec_status.current.peers["site-b"].up
    error_message = "The VPN to site B is down."
  }
}

check "bgp" {
  data "vyos_bgp_neighbors" "current" {
    wait_for_established = [vyos_bgp_neighbor.site_b.address]
    timeout              = "2m"
    depends_on           = [vyos_bgp_neighbor.site_b]
  }

  assert {
    condition     = data.vyos_bgp_neighbors.current.neighbors[local.remote.tunnel].address_families["ipv4Unicast"].accepted_prefixes > 0
    error_message = "Site B announces no network."
  }
}
```

For site B, exchange the values of `local` and `remote`, set `connection_type = "none"`, and use the address of the other router in `url`. The names in the file, for example `site-b`, then refer to the other side.

## How the checks operate

- **`check` never stops the apply.** If the condition is false, OpenTofu shows a warning. The configuration stays on the router.
- **`wait_for_up` and `wait_for_established`** repeat the request until the state is correct. You do not need `time_sleep`. After `timeout`, the check shows the last state, for example `site-b has no IKE connection`.
- **`depends_on`** makes sure that OpenTofu configures the VPN first, and reads the state after that.
- The checks also operate during `tofu plan`. If the tunnel is down, a plan can need the time of `timeout` for each check. To plan without a check, use `tofu plan -exclude=data.vyos_ipsec_status.current -exclude=data.vyos_bgp_neighbors.current`.
- OpenTofu always reads these data sources again during the apply. Thus the plan never says `No changes`. If this is a problem, see [The drift detection always reports a change](data-source-recipes.md#the-drift-detection-always-reports-a-change).

Apply site B first (`connection_type = "none"`), and then site A (`"initiate"`). The checks of site B show a warning, because site A does not start the connection yet. After the apply of site A, run `tofu plan` on site B.

If you apply site A first, the tunnel can stay down. Site B rejects the first request, because it does not know the peer yet, and site A does not try again. See [If the tunnel does not start](site-to-site-vpn.md#if-the-tunnel-does-not-start).

## Stop the apply instead

Put the data source outside of `check`. It then gives an error after `timeout`, and OpenTofu does not make the resources that depend on it. For example, change the route to the VPN only if the tunnel is up:

```hcl
data "vyos_ipsec_status" "current" {
  wait_for_up = ["site-b"]
  timeout     = "2m"
  depends_on  = [vyos_ipsec_site_to_site_peer.site_b]
}

resource "vyos_static_route" "site_c" {
  prefix     = "10.3.0.0/16"
  interface  = { vti1 = {} }
  depends_on = [data.vyos_ipsec_status.current]
}
```

**Caution:** The error also stops each subsequent plan while the tunnel is down. Use `check` if you must be able to change the router at that time.

## If a check fails

| Message | Meaning |
|---|---|
| `site-b does not exist` | The router has no peer with this name |
| `site-b has no IKE connection` | The other side does not answer, or the authentication fails. A new PSK has no effect on a connection that is up until its next authentication. See the [table of the VPN guide](site-to-site-vpn.md#if-the-tunnel-does-not-start). |
| `site-b has a tunnel that is down` | IKE operates, but the ESP proposals or the networks are different |
| `10.0.255.2 is Active` | The tunnel is up, but BGP gets no answer. Examine the address and the firewall (TCP port 179). |
| `Site B announces no network` | The session is established. Examine `network` and the route maps on site B. |

## Related documents

- [`vyos_ipsec_status`](../data-sources/ipsec_status.md)
- [`vyos_bgp_neighbors`](../data-sources/bgp_neighbors.md)
- [Solve problems with data sources](data-source-recipes.md)
