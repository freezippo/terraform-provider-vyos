# VyOS provider for OpenTofu

This provider configures VyOS 1.5 routers through the HTTPS API. It has 141 resources with types, the resource `vyos_config` for all other paths, and 7 data sources for the state of the router. It is made for [OpenTofu](https://opentofu.org) first, and all tests use OpenTofu.

- [Provider documentation](docs/index.md): the preparation of the router, authentication, TLS, all arguments
- [Resources by category](docs/guides/resources.md): examples, notes, attributes and import IDs
- [Guides](docs/index.md#guides): complete configurations, for example an internet gateway, a VPN and two routers with high availability
- [Development](docs/development.md): build, test and extend the provider

## Example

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

## Start

1. Make an API key on the router. See [Getting started](docs/guides/getting-started.md).
2. Set the API key: `export VYOS_API_KEY='<key>'`.
3. Write a configuration and run `tofu init`. This command installs the provider from the OpenTofu registry.
4. Run `tofu plan`, examine the plan, then run `tofu apply`.

If the router already has a configuration, [import it](docs/guides/import-existing-router.md) first. Before you change the firewall or the management interface, read [Safe changes](docs/guides/safe-changes.md) and [Rollback](docs/guides/rollback.md).

## Resource categories

| Category | Contents |
|---|---|
| [Interfaces](docs/guides/resources.md#interfaces) | Physical ports, bonds, bridges, tunnels and virtual interfaces. |
| [Static routing](docs/guides/resources.md#static-routing) | Static routes, routing tables and ARP entries. |
| [Dynamic routing](docs/guides/resources.md#dynamic-routing) | BGP, OSPF, IS-IS, MPLS, segment routing, BFD and RPKI. |
| [Routing policy](docs/guides/resources.md#routing-policy) | Filters for routes, and routing that depends on the source or the type of the traffic. |
| [VRF](docs/guides/resources.md#vrf) | Independent routing tables on one router, and the protocols in them. |
| [Firewall](docs/guides/resources.md#firewall) | Chains, rulesets, zones and global options of the firewall. |
| [Firewall groups](docs/guides/resources.md#firewall-groups) | Lists of addresses, networks, ports and interfaces for the firewall, NAT and policy routes. |
| [NAT](docs/guides/resources.md#nat) | Address translation. |
| [Services](docs/guides/resources.md#services) | DHCP, DNS, NTP, SSH, SNMP and the monitoring exporters. |
| [System](docs/guides/resources.md#system) | The host name, users, logs, kernel parameters and connection tracking. |
| [High availability](docs/guides/resources.md#high-availability) | Two routers that replace each other, and the synchronization between them. |
| [Load balancing](docs/guides/resources.md#load-balancing) | The distribution of connections to servers or to internet providers. |
| [VPN](docs/guides/resources.md#vpn) | IPsec between sites, and access for remote users. WireGuard and OpenVPN are in the category Interfaces. |
| [PKI](docs/guides/resources.md#pki) | Certificates and keys for the VPN, HAProxy and other services. |
| [QoS](docs/guides/resources.md#qos) | Priorities and limits for the traffic. |
| [Other configuration](docs/guides/resources.md#other-configuration) | All VyOS paths that have no resource of their own. |
| [Data sources](docs/guides/resources.md#data-sources) | The state of interfaces, BGP, IPsec and routes, the version, the configuration and the output of any `show` command. |

## Examples

The directory [`examples`](examples) contains one example for each resource and data source, and the complete configurations of the guides. The unit tests apply each of them on a simulated router, and import each resource with the ID in its document. The simulated router knows the structure of the configuration, but it does not do the commit validation of VyOS.

## Limits

- The schema agrees with VyOS Stream 2026.03 (branch 1.5). Older versions do not know all attributes. The LTS version was not tested.
- The router tests examine the configuration, not the traffic.
- Only OpenTofu must change the managed paths. If a person changes them on the router, the next apply sets them back.
- The state contains secrets. Use [state encryption](https://opentofu.org/docs/language/state/encryption/).

## Why the provider does not use go-vyos

The VyOS documentation refers to [go-vyos](https://docs.vyos.io/en/rolling/automation/vyos-govyos.html), a Go library for the same API. It is a [project of one author](https://github.com/ganawaj/go-vyos), not of VyOS. We examined version v0.1.0 (November 2024, the only version). The provider has its own small client in `internal/client`, for these reasons:

| Subject | go-vyos v0.1.0 | This provider needs |
|---|---|---|
| Commit | The methods `Conf.Set` and `Conf.Delete` make different requests, thus different commits | One commit with all `delete` and `set` commands. VyOS rejects many changes that come in two parts. |
| Path | The `Conf` methods use one text and divide it at each space | A list of items. A value can contain spaces, for example a description. |
| Rejected commit | The method gives no Go error. The caller must examine `Success`. | An error with the VyOS message, without the API key and other secrets |
| TLS | `Insecure()`. `WithURL` and `WithToken` replace the HTTP client that the caller supplies, and its TLS settings. A CA certificate is possible only if you do not use these methods. | A CA certificate file and a server name |
| Lost connection | No special function | The provider must know if VyOS possibly received the change. It then reads the router again. |

It is possible to use only `NewRequest` and `Do` of the library. But then the provider must do all of the work above itself, and the library gives almost no advantage.

The library has functions that this provider does not need: `show`, `generate`, `reset`, restart and images. It has no types for the VyOS configuration, thus it does not replace the schema of this provider.

## License

[GNU General Public License, version 3](LICENSE) or later. Your OpenTofu configurations are not part of the provider, and this license does not apply to them.

The provider contains descriptions of the configuration commands from [vyos-1x](https://github.com/vyos/vyos-1x), Copyright (C) VyOS maintainers and contributors, with the license GPL-2.0 or later. [NOTICE.md](NOTICE.md) gives the files, their sources and the changes. This is an independent project: VyOS does not maintain or support it.
