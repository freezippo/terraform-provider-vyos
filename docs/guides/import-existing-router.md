# Import an existing router

The provider does not overwrite a path that exists on the router. To manage it, import it into the state. The import does not change the router.

Also a new VyOS installation has some configuration. Import at least these resources first:

| Path on the router | Resource | Import ID |
|---|---|---|
| `interfaces ethernet eth0` | [`vyos_interface_ethernet`](../resources/vyos_interface_ethernet.md) | `eth0` |
| `interfaces loopback lo` | [`vyos_interface_loopback`](../resources/vyos_interface_loopback.md) | `lo` |
| `service ntp` | [`vyos_ntp`](../resources/vyos_ntp.md) | `service ntp` |
| `service ssh` | [`vyos_ssh`](../resources/vyos_ssh.md) | `service ssh` |
| `system host-name` and others | [`vyos_system`](../resources/vyos_system.md) | `system` |
| `system login user vyos` | [`vyos_system_login_user`](../resources/vyos_system_login_user.md) | `vyos` |
| `system option` | [`vyos_system_option`](../resources/vyos_system_option.md) | `system option` |
| `system syslog` | [`vyos_system_syslog`](../resources/vyos_system_syslog.md) | `system syslog` |

You can import the router step by step. The provider ignores all paths that no resource manages.

## 1. Look at the configuration

```text
vyos@router:~$ show configuration commands
```

For each part, find the resource in the [catalog](../resources/README.md). The first words of the command agree with the *VyOS path* on the page of the resource.

## 2. Write import blocks

Write an `import` block for each resource in the file `imports.tf`. The page of each resource shows the format of the ID:

```hcl
import {
  to = vyos_interface_ethernet.wan
  id = "eth0"
}

import {
  to = vyos_system.main
  id = "system"
}

import {
  to = vyos_nat_source_rule.internet
  id = "100"
}
```

## 3. Generate the configuration

OpenTofu can write the resources for you:

```bash
tofu plan -generate-config-out=generated.tf
```

Examine `generated.tf` before you use it:

- Remove the lines with `= null` and `= false`. They have no function.
- Replace names with references, for example `"GUESTS"` with `vyos_firewall_ipv4_ruleset.guests.name`. OpenTofu then uses the correct sequence.
- Replace secrets with variables. OpenTofu writes a sensitive value as `null`, thus you must add it.

You can also write the resources yourself. Then compare them with the plan.

## 4. Correct the configuration until the plan is empty

```bash
tofu plan
```

The plan must show only imports: `Plan: 5 to import, 0 to add, 0 to change, 0 to destroy`. If it shows a change, the configuration does not agree with the router. Correct the configuration, not the router.

If the plan shows the warning *The router contains configuration that this resource does not manage*, the resource does not know these nodes. The provider does not change them, but the destroy operation removes them.

## 5. Apply

```bash
tofu apply
```

This writes only the state. After this, remove `imports.tf`.

## Paths without a resource

For a path that has no typed resource, use [`vyos_config`](../resources/vyos_config.md). To find the structure, use this command on the router:

```text
vyos@router:~$ show configuration json pretty
```

```hcl
import {
  to = vyos_config.lldp
  id = "service lldp"
}

resource "vyos_config" "lldp" {
  path   = ["service", "lldp"]
  config = jsonencode({ interface = { eth1 = {} } })
}
```
