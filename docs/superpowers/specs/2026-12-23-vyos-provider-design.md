# VyOS provider for OpenTofu: design

Status: approved. The decision to generate data and not Go code (section 3) was made after the approval. Date: 2026-12-23.

## 1. Purpose

This provider configures VyOS 1.5 routers from OpenTofu. It uses the [VyOS HTTPS API](https://docs.vyos.io/en/rolling/automation/vyos-api.html). It gives typed resources for the primary functions of a router. It also gives one generic resource for all other functions.

### In scope for v1

- VyOS 1.5 (branch `circinus`). The reference build is Stream 2026.03.
- OpenTofu 1.10 or later.
- Local installation only.
- OpenTofu is the only tool that changes the router configuration.

### Not in scope for v1

- VyOS 1.3, 1.4 and 1.6.
- SSH transport.
- Changes to `service https`. The API restarts during such a change, and the API does not return the commit result.
- Commit-confirm.
- Write-only attributes. They are not available in OpenTofu 1.10.
- Publication to a registry.

## 2. Architecture

| Unit | Function | Dependencies |
|---|---|---|
| `internal/client` | Sends requests to the API. Puts writes in a queue. Saves the configuration. | None |
| `internal/schema` | Contains the types of a resource definition. Loads the generated definitions. | Generated data |
| `internal/engine` | Changes a typed model to a VyOS tree, and a VyOS tree to a typed model. Calculates the commands. | `client`, `schema` |
| `internal/provider` | Contains the provider, one common resource type and the manual code. | `engine` |
| `cmd/gen` | Generates the resource definitions (JSON) and the documentation. | Upstream schema, overlays |

The provider uses Go and [terraform-plugin-framework](https://github.com/hashicorp/terraform-plugin-framework).

## 3. Code generation (approach B+C)

The generator writes data, not Go code. The provider contains the generated definitions. One common resource type makes the OpenTofu schema from a definition when the provider starts. Thus a new resource usually needs only an overlay.

The generator reads two inputs.

1. **Upstream schema (B).** This input gives the facts.
   - `cache.py` comes from the reference build. It gives the node tree, the node types and the default values. It is the authority for the structure.
   - The XML files come from the public [vyos-1x](https://github.com/vyos/vyos-1x/tree/circinus-public-unmaintained) branch. They give the help text, the regular expressions and the validator names. This branch is not the same revision as the reference build. If the two inputs disagree, `cache.py` is correct.
2. **Overlay (C).** A person writes one YAML file for each resource. This input gives the decisions.

Example of an overlay:

```yaml
resource: vyos_vrrp_group
path: [high-availability, vrrp, group, "{name}"]
attributes:
  vrid:           { required: true }
  interface:      { required: true }
  address:        { name: addresses, required: true }
  priority:       {}
  no-preempt:     {}
  authentication/password: { name: password, sensitive: true }
```

The generator obeys these rules:

- It stops with an error if an overlay path is not in the catalog.
- It does not add a node that is not in the overlay. It writes a report of these nodes.
- It gets the attribute type from the catalog. An overlay can replace this type.

| VyOS node | Attribute type |
|---|---|
| Leaf with one value | `String`, `Int64` or `Bool` |
| Leaf with many values | `Set` of `String`. If the sequence is important, for example for DNS servers, the overlay selects `List`. |
| Leaf without a value | `Bool`, with the default value `false` |
| Tag node | `Map` of nested objects. The key is the tag value. |
| Other node that has a function without content, for example `blackhole` | Nested object. The overlay selects this type. |
| Other node | No attribute. The names of its leaves contain the name of the node: `ip adjust-mss` becomes `ip_adjust_mss`. |

VyOS regular expressions use the PCRE syntax. Go uses RE2. A manual table connects the VyOS validator names to Go functions. VyOS accepts a value if one item of a constraint accepts it (logical OR). If the provider cannot use one item, the generator removes the full constraint and writes it in the report.

Manual Go code is necessary only for rules between attributes and for special behavior.

## 4. Resources in v1

| Phase | Resource | VyOS path |
|---|---|---|
| 1 | `vyos_config` | Any path |
| 1 | `vyos_interface_dummy` | `interfaces dummy <name>` |
| 1 | `vyos_interface_loopback` | `interfaces loopback <name>` |
| 1 | `vyos_interface_ethernet` | `interfaces ethernet <name>` |
| 1 | `vyos_interface_bonding` | `interfaces bonding <name>` |
| 2 | `vyos_static_route` | `protocols static route <prefix>` |
| 2 | `vyos_static_route6` | `protocols static route6 <prefix>` |
| 3 | `vyos_dhcp_server_network` | `service dhcp-server shared-network-name <name>` |
| 3 | `vyos_dns_forwarding` | `service dns forwarding` |
| 4 | `vyos_vrrp_group` | `high-availability vrrp group <name>` |
| 5 | `vyos_prefix_list` | `policy prefix-list <name>` |
| 5 | `vyos_prefix_list6` | `policy prefix-list6 <name>` |
| 5 | `vyos_route_map` | `policy route-map <name>` |
| 5 | `vyos_bgp` | `protocols bgp`, without `neighbor` |
| 5 | `vyos_bgp_neighbor` | `protocols bgp neighbor <address>` |
| 6 | `vyos_ipsec_ike_group` | `vpn ipsec ike-group <name>` |
| 6 | `vyos_ipsec_esp_group` | `vpn ipsec esp-group <name>` |
| 6 | `vyos_ipsec_psk` | `vpn ipsec authentication psk <name>` |
| 6 | `vyos_ipsec_site_to_site_peer` | `vpn ipsec site-to-site peer <name>` |

VLANs (`vif`) are a map in the ethernet and bonding resources. The provider owns the full map: it removes a VLAN that is not in the configuration.

`vyos_config` has a `path` and a JSON text `config`. It owns all nodes below the path. It cannot manage `service https`.

Phase 1 starts with `vyos_interface_dummy`. This resource is small and safe. It proves the full sequence from the schema to the plan.

Example:

```hcl
resource "vyos_interface_ethernet" "lan" {
  name        = "eth1"
  description = "LAN"
  addresses   = ["192.0.2.1/24"]

  vif = {
    "10" = { addresses = ["198.51.100.1/24"] }
  }
}
```

## 5. Ownership

1. A resource owns the nodes in its overlay. The plan shows each manual change to these nodes.
2. A resource does not own a node that is not in its overlay. The provider shows a warning for this node and does not change it.
3. A resource does not own the path of a different resource type. For example, `vyos_bgp` does not read or delete `neighbor`.
4. The provider does not delete router configuration that is not in OpenTofu.
5. The destroy operation deletes the full path of the resource. This includes the nodes from rule 2.
6. There are exceptions to rule 5:
   - The last `vyos_dhcp_server_network` also deletes `service dhcp-server`, if it has no other content. VyOS rejects a DHCP server without a network.
   - `vyos_interface_ethernet` always keeps `hw-id`. VyOS 1.5 uses this value to identify the physical port. This node is not in the rolling version of the test router.
   - `vyos_bgp` gives an error if neighbors stay on the router.
7. A create operation gives an error if the path exists. The error tells the user to import the path. `vyos_interface_ethernet` and `vyos_interface_loopback` permit an entry that contains only `hw-id` or empty nodes, because VyOS makes these entries itself.
8. When you destroy an ethernet or loopback resource, the provider removes the content of the entry. The entry stays on the router.

A bond member must not have addresses or a VRF. If a `vyos_interface_ethernet` resource manages the member, the bonding resource must refer to it (or use `depends_on`), so that OpenTofu changes the member first.

Do not manage one path with `vyos_config` and a typed resource at the same time. The provider cannot find this conflict.

## 6. Data flow

### Write

1. Get the write lock of the provider.
2. Read the current configuration of the path.
3. Calculate the `set` and `delete` commands.
4. Send all commands of the resource in one `/configure` request. VyOS validates related nodes together, thus they must be in one request.
5. Save the configuration with `/config-file`, unless `save = false`.
6. Read the path again and compare it with the plan.
7. Write the state.

Each resource causes one commit. OpenTofu does not tell a provider when an apply operation ends, thus the provider cannot make one commit for all resources.

### Failed commit

A failed commit is not always atomic. VyOS can keep the changes to one component when a different component rejects its changes. This behavior was seen on the test router.

1. After an error from `/configure`, the provider reads the path again.
2. The provider writes the actual configuration in the state.
3. The provider gives the error to the user. The subsequent plan shows the difference.

One request changes only one resource. Thus a request usually changes only one component.

### Read

The API returns an error for an empty path. The provider sends an `exists` request before the `showConfig` request. If the path does not exist, the provider removes the resource from the state.

An attribute that is not in the configuration stays null. A flag becomes `false`. The provider does not write the VyOS default value in the state. The documentation shows the default value.

## 7. Provider configuration

```hcl
provider "vyos" {
  url          = "https://192.0.2.10"
  ca_cert_file = "router.pem"
}
```

| Argument | Environment variable | Default |
|---|---|---|
| `url` | `VYOS_URL` | None |
| `api_key` (sensitive) | `VYOS_API_KEY` | None |
| `ca_cert_file` | `VYOS_CA_CERT_FILE` | System certificates |
| `tls_server_name` | `VYOS_TLS_SERVER_NAME` | Host in `url` |
| `insecure` | `VYOS_INSECURE` | `false` |
| `save` | None | `true` |
| `timeout` | None | `120s` |

One provider block configures one router. Use an alias for each additional router.

**Warning:** The API key gives full access to the router. Do not write the key in a file that is in version control.

Pre-shared keys and passwords are sensitive attributes. OpenTofu does not show them in the plan, but it writes them in the state. Use [state encryption](https://opentofu.org/docs/language/state/encryption/).

## 8. Errors

| Condition | Provider action |
|---|---|
| VyOS rejects the commit | Read the path again. Write the actual configuration in the state. Show the VyOS message and the resource path. |
| Timeout, lost connection or HTTP 5xx during a write | Do not send the request again. Read the path until it agrees with the plan, or until a second time limit. Then give an error. If the reads also fail, write the planned values in the state, so that the next refresh corrects them. |
| Save fails after a commit | Try three times. Then write the state. Give a warning for a create operation, because an error causes a replacement of the resource. Give an error for an update or destroy operation. Tell the user that a restart removes the change, and that the next successful write saves the full configuration. |
| Configuration differs after the write | Give an error that contains the paths. Do not show sensitive values. |
| Incorrect API key | Give an error that names `api_key` and `VYOS_API_KEY`. |

The provider never writes the API key or a sensitive value to a log.

## 9. Tests

- **Unit tests** examine the generator, the catalog, the command calculation and the conversion of the models.
- **Provider tests** use the `tofu` command and a simulated API server in Go. For each resource they do these steps: create, plan again (the plan must be empty), update, import, destroy.
- **Acceptance tests** use a real router. They start only if `VYOS_URL` and `VYOS_API_KEY` are set. They do the same steps as the provider tests.

The simulated server knows the node types from the catalog. It does not do the commit validation of VyOS. Only the acceptance tests prove that VyOS accepts a configuration.

The test router is a KVM virtual machine in an isolated network. It has one management interface and three interfaces for tests. It runs VyOS `2026.12.21-1345-rolling`. An SSH tunnel connects the development computer to the API.

The test router does not run VyOS 1.5. The structure of most v1 resources is almost the same in the two versions, but there are differences in `hw-id`, BGP and IPsec. The overlays use only nodes that are in VyOS 1.5. Compare the two catalogs before each release of the provider.

## 10. API behavior

These items were verified on the test router on 2026-12-23 and 2026-12-24.

| Item | Result |
|---|---|
| Leaf with many values | The API returns a string for one value, and a list for two or more values. The engine must accept the two formats. |
| Leaf without a value | The API returns an empty object: `"disable": {}`. |
| Tag node | `showConfig` for `interfaces dummy dum7` returns the content of `dum7`. `showConfig` for `interfaces dummy` returns the content in a `dummy` key. |
| Default values | `showConfig` did not return the default `mtu` value of a dummy interface. |
| Pre-shared keys | The API returns the key without a mask. Drift detection is possible. |
| `set` for a value that exists | No error. |
| `delete` for a node that does not exist | No error, if `service https api rest strict` is not set. The provider does not send such commands. |
| Request without a change | No error. |
| `showConfig` for an empty path | HTTP 400: `Configuration under specified path is empty`. |
| Value that is not permitted | HTTP 400. |
| Incorrect API key | HTTP 401. |
| Commit that fails in one component | HTTP 400. The change to a different component stayed in the configuration. |
| `delete` for the last child of a node | The empty parent node stays, for example `"ip": {}`. The provider deletes the parent if it contains no other nodes. |
| `exists` for a value | `true` if the value exists. But the result is `false` for a value that contains a space. The provider sends `exists` only for the path of a resource. |
| `showConfig` for a leaf | The API returns the value in a key with the leaf name: `{"mtu": "1400"}`. |
| Value with a double quote | HTTP 400. The provider rejects this value during the plan. |
| Sequence of many values | The router keeps the sequence of the `set` commands. A new value goes to the end. |
| Empty value | VyOS accepts and keeps an empty description. The provider rejects empty values. |
| VRF that does not exist | HTTP 400. |
| VRF name that starts with an interface type or a digit, for example `branch` | HTTP 400. The provider rejects this value during the plan. |
| IPv4 network address or broadcast address | HTTP 400. The provider rejects this value during the plan. The prefix lengths 31 and 32 are permitted, and all IPv6 addresses with a prefix length. |
| `delete` of the old value and `set` of the new value in one request | Correct, also for a leaf with one value. |
| `set` for a node that can have children, without a child | The empty node stays, for example `"ip": {}`. |
| `showConfig` for a node with one child that has the same name | Ambiguous, because a leaf and a tag node give the same format. `vyos_config` then reads the first item of the path. |

These items are not verified:

1. The format of passwords for users and BGP neighbors.
2. The behavior of simultaneous requests.
3. The behavior of IPsec and VRRP resources during a commit.

## 11. Local installation

The user builds the binary. The project file `dev.tfrc` contains a `dev_overrides` block. The user selects this file with the `TF_CLI_CONFIG_FILE` variable. The provider address is `registry.opentofu.org/freezippo/vyos`, thus the configuration must contain `source = "freezippo/vyos"`.

**Caution:** Do not make a `~/.tofurc` file for this provider. If this file exists, OpenTofu ignores `~/.terraformrc` and the credentials in it.

## 12. License

The upstream schema comes from vyos-1x, which contains GPL and LGPL license files. Local use is the only use in v1. Examine the license effect on the generated files before you publish the provider.
