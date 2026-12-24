---
page_title: "vyos_qos_interface Resource"
subcategory: "QoS"
description: |-
  Connects QoS policies to an interface, for the traffic that goes out (`egress`) and that comes in (`ingress`).
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_qos_interface

Connects QoS policies to an interface, for the traffic that goes out (`egress`) and that comes in (`ingress`).

VyOS path: `qos interface {name}`

## Example Usage

```hcl
# The upload uses a shaper with CAKE. The limiter controls the download.
resource "vyos_qos_policy_cake" "upload" {
  name      = "UPLOAD"
  bandwidth = "40mbit"
}

resource "vyos_qos_policy_limiter" "download" {
  name              = "DOWNLOAD"
  default_bandwidth = "200mbit"
}

resource "vyos_qos_interface" "wan" {
  name    = "eth0"
  egress  = vyos_qos_policy_cake.upload.name
  ingress = vyos_qos_policy_limiter.download.name
}
```

## Dependencies

VyOS needs these items first. Refer to them, or write `depends_on`:

- The interface and the QoS policies

## Notes

- Only `vyos_qos_policy_limiter` can control the traffic that comes in.

## Schema

### Required

- `name` (String) Interface to apply QoS policy. A change replaces the resource.

### Optional

- `egress` (String) Interface egress traffic policy. Value: a name with letters, digits, `-` and `_`.
- `ingress` (String) Interface ingress traffic policy. Value: a name with letters, digits, `-` and `_`.

## Import

The ID is the value of `name`.

```bash
tofu import vyos_qos_interface.wan 'eth0'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_qos_interface.wan
  id = "eth0"
}
```

## Related documents

- [`vyos_qos_policy_shaper`](vyos_qos_policy_shaper.md)
- [`vyos_qos_policy_cake`](vyos_qos_policy_cake.md)
- [`vyos_qos_policy_limiter`](vyos_qos_policy_limiter.md)
