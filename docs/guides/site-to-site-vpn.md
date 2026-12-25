---
page_title: "Site-to-site VPN"
---

# Site-to-site VPN

This guide connects two sites with a route-based IPsec VPN (IKEv2, AES-256-GCM, a pre-shared key):

```text
 10.0.0.0/16 -- [ site A ] 203.0.113.2 ===== 198.51.100.2 [ site B ] -- 10.1.0.0/16
                  vti1 10.0.255.1/30            vti1 10.0.255.2/30
```

"Route-based" means that the VPN has an interface (`vti1`), and the routing table selects the traffic. You can add a network with one more route, and you can use BGP or OSPF through the tunnel.

## Before you start

- Each router needs a fixed public address.
- Make the key one time and use it on the two routers:

  ```bash
  export TF_VAR_psk="$(openssl rand -base64 32)"
  ```

- If the input chain has `default_action = "drop"`, accept the VPN from the other site:

  ```hcl
  resource "vyos_firewall_ipv4_input" "main" {
    default_action = "drop"
    rules = {
      10 = { action = "accept", states = ["established", "related"] }
      20 = { action = "accept", protocol = "tcp", destination_port = "22,443", source_address = "10.0.0.0/24" }
      30 = { action = "accept", protocol = "udp", destination_port = "500,4500", source_address = "198.51.100.2" }
      40 = { action = "accept", protocol = "esp", source_address = "198.51.100.2" }
    }
  }
  ```

## Configuration of site A

<!-- file: examples/guides/site-to-site-vpn/main.tf -->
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
  local  = { address = "203.0.113.2", tunnel = "10.0.255.1/30" }
  remote = { address = "198.51.100.2", network = "10.1.0.0/16" }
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
  addresses     = [local.local.tunnel]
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

resource "vyos_static_route" "site_b" {
  prefix      = local.remote.network
  description = "Site B"
  interface   = { (vyos_interface_vti.site_b.name) = {} }
}

# Without this route, the traffic goes to the internet while the VPN is down.
resource "vyos_static_route" "private" {
  prefix    = "10.0.0.0/8"
  blackhole = { distance = 254 }
}
```

## Configuration of site B

Use the same file with these changes:

- `local  = { address = "198.51.100.2", tunnel = "10.0.255.2/30" }`
- `remote = { address = "203.0.113.2", network = "10.0.0.0/16" }`
- `connection_type = "none"`, thus only site A starts the connection. Apply site B before site A.
- A different `url` in the `provider` block.

The key, the IKE group and the ESP group must be the same.

AES-GCM protects the integrity of the data itself. Thus `hash` in the ESP proposal has no effect here. It is necessary for an encryption without GCM, for example `aes256`.

## Examine the result

```text
show vpn ike sa
show vpn ipsec sa
show interfaces vti
show ip route 10.1.0.5
```

OpenTofu can also examine the tunnel after each apply. See [VPN and BGP with checks](vpn-with-checks.md).

## If the tunnel does not start

| Symptom | Cause |
|---|---|
| No IKE SA | The firewall drops UDP port 500 or 4500, or `remote_addresses` is incorrect. |
| Authentication fails | `ids` of the key does not contain the two IDs, or the keys are different. |
| `NO_PROPOSAL_CHOSEN` in `show log ipsec` | The proposals of the two sites are different, or the other site had no configuration for this peer at that time. In the second case, site A does not try again: run `reset vpn ipsec site-to-site peer site-b` on the router of site A. To prevent this, apply the site with `"none"` first, or use `"initiate"` on both sites. |
| The tunnel is up, but there is no traffic | A route is absent on one side, or the forward chain drops the traffic. |
| Small packets pass, large packets do not | `mtu` or `ip_adjust_mss` is absent on the VTI. |

## Policy-based VPN

Some devices support only a list of networks. Then replace `vti_bind` and `vti_esp_group` with `tunnel`, and remove the VTI, the route to the other site and `vyos_ipsec`:

```hcl
resource "vyos_ipsec_site_to_site_peer" "site_b" {
  name                     = "site-b"
  authentication_mode      = "pre-shared-secret"
  authentication_local_id  = "203.0.113.2"
  authentication_remote_id = "198.51.100.2"
  connection_type          = "initiate"
  ike_group                = vyos_ipsec_ike_group.main.name
  default_esp_group        = vyos_ipsec_esp_group.main.name
  local_address            = "203.0.113.2"
  remote_addresses         = ["198.51.100.2"]

  tunnel = {
    "0" = { local_prefixes = ["10.0.0.0/16"], remote_prefixes = ["10.1.0.0/16"] }
  }

  depends_on = [vyos_ipsec_psk.site_b]
}
```

Also exclude this traffic from the source NAT, with a rule that has a smaller number than the masquerade rule. See [`vyos_nat_source_rule`](../resources/nat_source_rule.md).
