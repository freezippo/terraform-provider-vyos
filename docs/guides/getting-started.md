---
page_title: "Getting started"
---

# Getting started

This guide installs the provider, connects it to a router and makes the first resource. Use a test router, not a router in production.

## What you need

- [OpenTofu](https://opentofu.org/docs/intro/install/) 1.10 or later.
- A VyOS 1.5 router that you can reach with HTTPS. The guide uses the address `10.0.0.1`.

## 1. Prepare the router

Make an API key and a certificate on the router. See [Prepare the router](../index.md#prepare-the-router) and [TLS](../index.md#tls). Then set the key in your shell:

```bash
export VYOS_API_KEY='<the key>'
```

## 2. Write a configuration

Make a new directory with the file `main.tf`:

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

A dummy interface does not depend on a port, thus this change is safe.

## 3. Install the provider

```bash
tofu init
```

OpenTofu downloads the provider from the registry and examines its signature. It writes the version in the file `.terraform.lock.hcl`. Put this file in version control, then all users get the same version.

To permit only compatible versions, add a constraint to `required_providers`:

```hcl
vyos = { source = "freezippo/vyos", version = "~> 0.1.0" }
```

To use the provider from its source code, see [Development](https://github.com/freezippo/terraform-provider-vyos/blob/main/docs/development.md).

## 4. Plan and apply

```bash
tofu plan
```

Examine the plan. It must contain only one new resource. Then apply it:

```bash
tofu apply
```

Look at the result on the router:

```text
vyos@router:~$ show interfaces
```

## 5. Change and remove

Change `description` in `main.tf` and run `tofu apply` again. The provider changes only this value.

To remove the interface, delete the resource from `main.tf` and run `tofu apply`, or run `tofu destroy`.

## Next steps

- If the router already has a configuration, read [Import an existing router](import-existing-router.md).
- Before you change the firewall or the management interface, read [Safe changes](safe-changes.md).
- For a full example, see [Internet gateway](internet-gateway.md).
- For all resources, see the [catalog](resources.md).
