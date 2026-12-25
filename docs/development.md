# Development

This document tells you how to build, install and test the provider.

## Requirements

- Go 1.25 or later. The Go tool downloads the necessary version automatically.
- OpenTofu 1.10 or later.
- Python 3, only to update the upstream schema.

## Commands

| Command | Result |
|---|---|
| `make build` | Builds `bin/terraform-provider-vyos` |
| `make gen` | Writes `internal/schema/definitions.json`, `docs/resources`, `docs/data-sources` and the `import.sh` files, and puts the examples into the guides |
| `make test` | Runs the unit tests and the provider tests with a simulated router |
| `make testacc` | Runs the acceptance tests on a real router |
| `make lint` | Examines the code |

## Install the provider on your computer

1. Run `make build`.
2. Make the file `dev.tfrc` in the root of the repository. Use the full path of the `bin` directory:

   ```hcl
   provider_installation {
     dev_overrides {
       "registry.opentofu.org/freezippo/vyos" = "/full/path/terraform-provider-vyos/bin"
     }
     direct {}
   }
   ```

3. Select this file: `export TF_CLI_CONFIG_FILE=/full/path/terraform-provider-vyos/dev.tfrc`.
4. Set the router address and the API key: `VYOS_URL` and `VYOS_API_KEY`.
5. Write a configuration:

   ```hcl
   terraform {
     required_providers {
       vyos = { source = "freezippo/vyos" }
     }
   }

   resource "vyos_interface_dummy" "example" {
     name        = "dum0"
     description = "Example"
     addresses   = ["192.0.2.1/32"]
   }
   ```

6. Run `tofu plan`. Do not run `tofu init`. OpenTofu shows a warning about the development override. This is correct.

**Caution:** Do not make a `~/.tofurc` file. If this file exists, OpenTofu ignores `~/.terraformrc` and the credentials in it.

**Caution:** While `TF_CLI_CONFIG_FILE` is set, OpenTofu does not read `~/.terraformrc`. Set the variable only in the shell that you use for this provider.

## Run the acceptance tests

**Warning:** Use a test router only. The tests add and remove the interfaces from `dum900` to `dum999`. If `VYOS_TEST_PORTS=1` is set, they also change and remove the configuration of `lo`, `eth1`, `eth2`, `eth3`, `bond900`, `br900`, `wg900` and `tun900`. If `VYOS_TEST_NAT=1` is set, they add and remove NAT rules, the firewall groups `tf-test` and `tf-test2`, `policy access-list 150` and `policy access-list6 tf-test`. If `VYOS_TEST_MONITORING=1` is set, they add and remove telegraf and the exporters below `service monitoring`. If `VYOS_TEST_SYSTEM=1` is set, they change and then **remove** the host name, the domain name, the domain search list, the DNS servers, the time zone, all static host mappings, `service ntp`, `service ssh` and `system syslog`, and they add and remove the user `tf-test`, the login settings, `system sysctl` and `system conntrack`. They also change and remove the settings below `system option`. If `VYOS_TEST_POLICIES=1` is set, they add and remove `protocols bfd`, the policy lists with the name `tf-test` and `policy community-list 150`. If `VYOS_TEST_ROUTING=1` is set, they add and remove `protocols ospf`, `protocols ospfv3`, the VRF `tf-red` and the names `tf-test` below `pki`. If `VYOS_TEST_AREAS=1` is set, they add and remove all paths in `internal/provider/areas_test.go`, for example `load-balancing`, `service snmp`, `protocols isis` and `vpn openconnect`. Use a temporary router with the ports `eth2` and `eth3`. If `VYOS_TEST_EXAMPLES=1` is set, they apply all configurations in `examples`, and then give the router its first configuration again. This needs a temporary router with the ports from `eth0` to `eth4` and the address of the API on `eth4`. If `VYOS_TEST_FIREWALL=1` is set, they add and remove the chains `forward` and `input`, the global options, zones, groups and rulesets with names that start with `tf-`. During this test, the router accepts only HTTPS from `10.99.77.0/24`. If `VYOS_TEST_VRRP=1` is set, they add and remove `high-availability`. If `VYOS_TEST_IPSEC=1` is set, they add and remove the names `tf-test`, the options and the log settings below `vpn ipsec`, and `vti900`. If `VYOS_TEST_BGP=1` is set, they add and remove `protocols bgp` and the policies with the name `tf-test`. If `VYOS_TEST_SERVICES=1` is set, they add and remove `service dhcp-server` and `service dns forwarding`. If `VYOS_TEST_ROUTES=1` is set, they add and remove the static routes `198.51.100.0/24` and `2001:db8:100::/48`.

1. Open an SSH tunnel to the API of the test router. Replace the values in angle brackets:

   ```bash
   ssh -N -p <port> -i <key> -L 127.0.0.1:8443:10.99.77.2:443 root@<server>
   ```

2. Write the API key in the file `.env` with the format `VYOS_API_KEY=<key>`. Then run `chmod 600 .env`. Git ignores this file.
3. Run the tests:

   ```bash
   set -a; . ./.env; set +a
   VYOS_URL=https://127.0.0.1:8443 VYOS_INSECURE=true make testacc
   ```

`VYOS_INSECURE=true` is permitted here because the SSH tunnel protects the connection. For other routers, use `VYOS_CA_CERT_FILE`.

## Add a resource

1. Write an overlay in `schema/overlays`. Use `interface_dummy.yaml` as an example.
2. Run `make gen`. Read each note:
   - `not in the overlay`: the resource does not manage this node.
   - `no constraint`: the provider cannot examine the value. VyOS examines it during the commit. If a validator has no Go function, you can add one in `internal/schema/constraint.go`.
   - `the node is not in the XML`: the provider cannot examine the value.
   - `no help text`: write a text in `schema/help.yaml`.
3. If the generator tells you that a node can be a secret, set `sensitive` in the overlay.
4. Write the documentation. See [Documentation](#documentation).
5. Write the provider tests and the acceptance tests.
6. If the resource needs a rule between two attributes, add a function in `internal/provider/hooks.go`.

## Add a data source

1. Write the model, the attributes and the read function in `internal/provider/data_*.go`. Use `dataSource`, and `waitFor` if the user can wait for a state.
2. Prefer a `show` command with JSON. Ignore unknown fields. If a text has an unknown format, give `errFormat` and not a guess.
3. Do not give counters or times, because they change in each plan.
4. Add the function to `DataSources` in `internal/provider/provider.go`.
5. Write `data_sources` in `schema/docs.yaml` and the example in `examples/data-sources/<name>/data-source.tf`. Then run `make gen`.
6. Put a real output in `internal/provider/testdata`, and use it in the tests.

### Overlay items

| Item | Function |
|---|---|
| `attributes` in a tag node | The nodes of one entry. The attribute becomes a map. See `vif` in `interface_ethernet.yaml`. |
| `attributes` in a different node | The attribute becomes an object. Use this only for a node that has a function without content, for example `blackhole`. |
| `common` | A place for a YAML anchor. The generator ignores it. Use `<<: *common` to use the same attributes two times. |
| `preset: true` | VyOS makes the entry itself, for example `eth1`. The destroy operation removes only the content. |
| `prune` | The start of the resource path, which can contain a key. A path that the destroy operation removes if the resource is its only content. Use it if VyOS rejects a service without content. |
| `kind: list` | Many values with a sequence, for example DNS servers. The default for many values is a set. |
| `kind: int` | A number that has no constraint in the XML. |
| `help` | The help text of a node that is not in the XML. |
| `any_value: true` | Do not use the constraint from the XML, because it is older than the VyOS image and rejects correct values. VyOS examines the value. |
| `partial: true` | The path belongs to many resources, for example `system`. The resource reads, changes and removes only its attributes. |
| `keep` | Paths that the provider never removes, for example `hw-id`. |
| `exclude` | Paths that a different resource type manages. |

## Attributes in maps and objects

**Warning:** OpenTofu ignores an unknown attribute name in a map entry or an object, and gives no error. For example, `vif = { "10" = { adresses = [...] } }` makes a VLAN without an address. The provider cannot find this mistake, because OpenTofu does not send the unknown name. Examine the plan before you apply it.

## Documentation

The generator makes each page in `docs/data-sources` from `schema/docs.yaml`, the example and the Go code. It makes each page in `docs/resources` from these sources:

| Source | Contents |
|---|---|
| `schema/docs.yaml` | The category, the description, dependencies, notes, warnings and related documents |
| `examples/resources/<name>/resource.tf` | The example |
| `schema/overlays` and the VyOS XML | The attributes, their rules and help texts |
| `schema/help.yaml` | Help texts for nodes that have none in the XML |

- `make gen` stops if a resource has no description or no example, or if an example contains an unknown attribute.
- The import ID comes from the first resource of the correct type in the example.
- In a guide, the generator replaces the code block after `<!-- file: <path> -->` with the contents of the file.
- `go test ./...` applies all examples on the simulated router and examines all relative links.
- Write in Simplified Technical English. Use only addresses for documentation or private addresses.

## Checks on GitHub

| Workflow | Function |
|---|---|
| Tests | Builds the provider and runs all tests with the oldest OpenTofu version that the provider supports, and with the newest |
| Lint | Runs `golangci-lint` and examines the format of the examples |
| Docs Drift | Runs `make gen` and fails if a generated file changes |
| Release | Makes a signed release for a tag that starts with `v` |

## Make a release

The repository needs the secrets `GPG_PRIVATE_KEY` and `PASSPHRASE`. The registry must know the public key.

1. Write each commit message as a [Conventional Commit](https://www.conventionalcommits.org). `fix` and `deps` increase the last number of the version, `feat` increases the second number. Before 1.0.0, a change with `!` also increases the second number.
2. release-please keeps a pull request open with the next version and `CHANGELOG.md`. Examine it. GitHub does not run the checks on this pull request, thus make sure that all checks on `main` pass.
3. Merge the pull request. The workflow makes the tag, builds and signs the files, and publishes the release.
4. If the build fails, correct the cause and start the workflow "Release" by hand with the tag.

**Caution:** The registry does not remove or change a version. Do not use a version number two times.

## Update the upstream schema

1. Get `cache.py` from a VyOS 1.5 image. Put it in `schema/upstream/<version>`.
2. Run `python3 -I schema/tools/cache2json.py cache.py > tree.json` in this directory.
3. Correct the path in `schema/embed.go`.
4. Copy `interface-definitions` from the applicable vyos-1x revision to `schema/upstream/xml`. Correct `SOURCE.md`.
5. Run `make gen lint test`. Examine the differences in `definitions.json`.
