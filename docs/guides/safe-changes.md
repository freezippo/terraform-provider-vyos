# Safe changes

The provider uses the network to change the network. Thus an incorrect change can stop the access to the router. This guide shows how to prevent this, and how to correct errors.

## Which changes are dangerous

| Change | Risk |
|---|---|
| [`vyos_firewall_ipv4_input`](../resources/vyos_firewall_ipv4_input.md) with `default_action = "drop"` | No rule accepts TCP port 443 from your network |
| [`vyos_firewall_ipv4_output`](../resources/vyos_firewall_ipv4_output.md) with `default_action = "drop"` | The firewall drops the replies of the router |
| [`vyos_firewall_zones`](../resources/vyos_firewall_zones.md) with a local zone | A direction between the management zone and the local zone has no ruleset |
| `vyos_firewall_*_raw` with `default_action = "drop"`, or `notrack` for the management traffic | These chains operate before `input` |
| [`vyos_firewall_bridge_*`](../resources/vyos_firewall_bridge_forward.md) with `default_action = "drop"` | The management traffic goes through a bridge |
| [`vyos_firewall_global_options`](../resources/vyos_firewall_global_options.md) | A state policy drops established connections |
| [`vyos_interface_ethernet`](../resources/vyos_interface_ethernet.md) of the management port | The address, the VLAN or the VRF changes |
| [`vyos_policy_route`](../resources/vyos_policy_route.md) on the management port | The replies use a different routing table |
| [`vyos_failover_route`](../resources/vyos_failover_route.md) or [`vyos_static_route`](../resources/vyos_static_route.md) for `0.0.0.0/0` | The path to your computer changes |
| OpenConnect, SSTP, HAProxy or a virtual server on TCP port 443 | The service takes the port of the HTTPS API |
| Destroy of [`vyos_ssh`](../resources/vyos_ssh.md) or [`vyos_system_login_user`](../resources/vyos_system_login_user.md) | SSH stops, or the account is lost |

## Before the change

1. Read the plan fully. Look for `destroy` and `must be replaced`. A replacement removes the old object first, and the service stops for a short time.
2. Save the plan and apply exactly this plan:

   ```bash
   tofu plan -out=change.tfplan
   tofu apply change.tfplan
   ```

3. For a dangerous change, make sure that you have a different access, for example the console of the server.
4. Protect important resources from removal:

   ```hcl
   resource "vyos_ssh" "main" {
     ports = ["22"]
     lifecycle { prevent_destroy = true }
   }
   ```

## Automatic return after an error

You can make the router return to the old configuration if you lose the access:

1. Set `save = false` in the provider. The provider then changes only the active configuration, not the file on the disk:

   ```hcl
   provider "vyos" {
     url          = "https://10.0.0.1"
     ca_cert_file = "router-ca.pem"
     save         = false
   }
   ```

2. On the router, schedule a reboot: `reboot in 10`. The time is in minutes.
3. Run `tofu apply`, and make sure that you still have the access.
4. If all is correct, stop the reboot with `reboot cancel`. Then save the configuration: `configure`, `save`, `exit`.
5. If you lost the access, wait. The router starts again with the last saved configuration. The next `tofu plan` shows the difference.

**Caution:** The reboot stops all traffic for some minutes. Before you start, make sure that the active configuration is saved.

## Changes that need two steps

VyOS rejects a commit that removes an object that is in use. OpenTofu removes a resource before it changes the resource that refers to it. Thus:

- **To change the name of an object that is in use** (a group, a ruleset, a prefix list, a route map, a profile), set `create_before_destroy` in it:

  ```hcl
  resource "vyos_firewall_port_group" "web" {
    name  = "WEB2"
    ports = ["80", "443"]
    lifecycle { create_before_destroy = true }
  }
  ```

- **To remove an object together with the reference to it**, first add `create_before_destroy = true` and apply. Then remove the object and the reference in one apply. As an alternative, remove the reference first, apply, and then remove the object.
- **To change the name of a VRF**, first remove `vrf` from the interfaces and apply.
- **To move an interface into a bond or a bridge**, first remove its addresses and apply.

## Error messages

| Message | Cause and correction |
|---|---|
| `The path exists on the router` | A person or an installation made this path. [Import it](import-existing-router.md) with the ID in the message. |
| `VyOS rejected the request (HTTP 400): ...` | VyOS examined the commit and rejected it. The text after the colon comes from VyOS. The router did not change. Frequently, a dependency is absent: add a reference or `depends_on`. |
| `VyOS rejected the API key` | The key is incorrect, or `service https api rest` is absent on the router. |
| `x509: certificate signed by unknown authority` | Set `ca_cert_file`. See [TLS](../index.md#tls). |
| `x509: certificate is valid for ..., not ...` | Set `tls_server_name`, or make a certificate with the correct name. |
| `the result of the request is not known` | The connection stopped during the commit. The provider reads the router again. Run `tofu plan` to see the difference. |
| `the configuration on the router is not the same as the plan after the commit` | VyOS changed a value, for example a plain password. Write the value in the format that VyOS keeps. |
| `the path contains ..., which a different resource type manages` | Remove the other resource first. |
| `The router did not save the configuration` | The change is active, but a reboot removes it. Examine the disk of the router, and run `save` in the configuration mode. |
| `The resource has no content` | Set at least one attribute. A flag must have the value `true`. |

To see the commits on the router, use `show system commit` and `show log`.

**Warning:** The log of OpenTofu with `TF_LOG=DEBUG` can contain secrets. Do not send it to other persons without an examination.
