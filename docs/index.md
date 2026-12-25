---
page_title: "Provider: VyOS"
description: |-
  Configures VyOS 1.5 routers through the HTTPS API.
---

# VyOS provider

This provider configures VyOS 1.5 routers with OpenTofu. It uses the HTTPS API of the router. It has 141 resources with types for interfaces, routing, firewall, NAT, VPN, services, high availability and QoS, and the resource `vyos_config` for all other paths. Its 7 data sources read the state of the router, for example the VPN, the BGP sessions and the addresses from DHCP.

- [All resources by category](guides/resources.md)
- [Data sources](guides/resources.md#data-sources)
- [Guides](#guides)

## Example Usage

<!-- file: examples/guides/getting-started/main.tf -->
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

resource "vyos_interface_dummy" "first" {
  name        = "dum0"
  description = "My first resource"
  addresses   = ["192.0.2.1/32"]
}
```

For the installation and the first `tofu apply`, see [Getting started](guides/getting-started.md).

## Prepare the router

The provider needs the REST API and an API key. Do these steps one time in the console or with SSH:

```text
configure
set service https api keys id opentofu key '<a long random text>'
set service https api rest
set service https listen-address 10.0.0.1
set service https allow-client address 10.0.0.0/24
commit
save
```

- To make a key, use `openssl rand -hex 32`.
- `allow-client` permits the access only from your management network. The API key gives full control of the router.
- The provider does not manage `service https`, because it uses this service itself.

## Authentication

Set the API key with an environment variable. Do not write it in a configuration file:

```bash
export VYOS_API_KEY='<the key>'
```

You can also set the address and the TLS settings with variables. An argument in the `provider` block has priority over the variable.

| Argument | Environment variable |
|---|---|
| `url` | `VYOS_URL` |
| `api_key` | `VYOS_API_KEY` |
| `ca_cert_file` | `VYOS_CA_CERT_FILE` |
| `tls_server_name` | `VYOS_TLS_SERVER_NAME` |
| `insecure` | `VYOS_INSECURE` |
| `confirm_minutes` | `VYOS_CONFIRM_MINUTES` |

## TLS

A new VyOS router uses a self-signed certificate, and OpenTofu rejects it. Make a small certificate authority (CA) on the router:

```text
configure
run generate pki ca install router-ca
run generate pki certificate sign router-ca install router-api
set service https certificates certificate router-api
commit
save
exit
show pki ca router-ca pem
```

The two `generate` commands ask some questions about the certificate. Press Enter to accept a default. For the second command, also answer yes to the question about the *Subject Alternative Names*. There, write the address or the name that you use in `url`, for example `ipv4:10.0.0.1`. Copy the output of the last command to the file `router-ca.pem`, and set `ca_cert_file`.

If the certificate contains a different name than `url`, set `tls_server_name` to the name in the certificate.

> **Warning:** With `insecure = true`, the provider does not examine the certificate. An attacker in the network can then read the API key. Use this only for a test router, or through an SSH tunnel.

## Many routers

Use one `provider` block with an `alias` for each router:

```hcl
provider "vyos" {
  alias   = "berlin"
  url     = "https://10.0.0.1"
  api_key = var.berlin_api_key
}

provider "vyos" {
  alias   = "munich"
  url     = "https://10.1.0.1"
  api_key = var.munich_api_key
}

resource "vyos_interface_dummy" "munich" {
  provider  = vyos.munich
  name      = "dum0"
  addresses = ["10.255.0.2/32"]
}
```

For many equal routers, use one directory with a variable for the differences, and a different state for each router. See [High availability](guides/high-availability.md).

## How the provider operates

- **One resource, one commit.** The provider sends all changes of a resource in one request. VyOS commits all of them or none of them. Different resources use different commits, one after the other.
- **Sequence.** VyOS examines each commit. If a resource needs a different resource, refer to it (`vyos_vrf.guests.name`) or write `depends_on`. Each resource page has a list of its dependencies.
- **Existing configuration.** The provider never overwrites a path that exists. It gives an error with the import ID. See [Import an existing router](guides/import-existing-router.md).
- **Unknown nodes.** If a person adds a node that the resource does not know, the plan shows a warning and the provider does not change the node. But the destroy operation removes the full path of the resource.
- **Changes on the router.** If a person changes a managed value on the router, the next plan shows the difference and sets it back.
- **Save.** After each change, the provider saves the configuration on the disk of the router. With `save = false`, a reboot restores the last saved configuration. See [Safe changes](guides/safe-changes.md).
- **Rollback.** With `confirm_minutes`, VyOS restores the old configuration if a change stops the access to the router. See [Rollback](guides/rollback.md).

> **Warning:** The state contains all secrets as plain text, for example the keys of WireGuard and IPsec. Use [state encryption](https://opentofu.org/docs/language/state/encryption/), and permit the access to the state only to administrators.

> **Warning:** OpenTofu ignores an unknown attribute name in a map entry or an object, and gives no error. For example, `vif = { "10" = { adresses = ["10.0.10.1/24"] } }` makes a VLAN without an address. Examine the plan before you apply it.

## Schema

All arguments are optional in the `provider` block. `url` and `api_key` must come from an argument or from an environment variable.

- `api_key` (String, Sensitive) API key of the router.
- `ca_cert_file` (String) File with the CA certificate of the router, in the PEM format. Default: the certificate authorities of the computer.
- `confirm_minutes` (Number) Restore the old configuration automatically if the provider cannot connect to the router after a commit. VyOS waits this number of minutes (1 to 60). Default: `0`, no automatic restore. See [Rollback](guides/rollback.md).
- `insecure` (Boolean) Do not examine the certificate of the router. Default: `false`.
- `save` (Boolean) Save the configuration after each change. Default: `true`.
- `timeout` (String) Time limit of one request, for example `90s`. Default: `120s`.
- `tls_server_name` (String) Name in the certificate of the router. Default: the host in `url`.
- `url` (String) Address of the router, for example `https://10.0.0.1`. The format is `https://<host>[:<port>]`.

## Supported versions

The schema agrees with VyOS Stream 2026.03 (branch 1.5). An older 1.5 version does not know some attributes, and rejects the commit. For example, Stream 1.5-2025-Q2 does not know `mac` of a dummy interface.

The router tests of the provider pass on VyOS Stream 2026.03 in virtual machines. They examine the configuration, not the traffic. The LTS version was not tested. Test your configuration on your VyOS version before you use it in production.

## Guides

| Guide | Contents |
|---|---|
| [Getting started](guides/getting-started.md) | Install the provider, connect to a router, make the first resource |
| [Import an existing router](guides/import-existing-router.md) | Manage a router that already has a configuration |
| [Safe changes](guides/safe-changes.md) | Do not lose the access to the router, and correct errors |
| [Rollback](guides/rollback.md) | Go back to the old configuration, automatically or manually |
| [Internet gateway](guides/internet-gateway.md) | Office router with DHCP, DNS, NAT, a guest network and a firewall |
| [Zone firewall](guides/zone-firewall.md) | WAN, LAN and DMZ with rulesets between the zones |
| [Site-to-site VPN](guides/site-to-site-vpn.md) | Route-based IPsec between two sites |
| [VPN and BGP with checks](guides/vpn-with-checks.md) | BGP through the VPN, and a check of the state after each apply |
| [Remote access VPN](guides/remote-access-vpn.md) | WireGuard for users, and the alternatives |
| [BGP with two providers](guides/bgp-edge.md) | Edge router with filters, RPKI and communities |
| [Two internet providers](guides/two-providers.md) | Failover and policy routing without BGP |
| [High availability](guides/high-availability.md) | Two routers with VRRP, connection sync and DHCP failover |
| [Solve problems with data sources](guides/data-source-recipes.md) | Addresses from DHCP, checks, waiting, versions and other problems |
