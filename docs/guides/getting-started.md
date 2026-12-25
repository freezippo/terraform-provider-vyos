---
page_title: "Getting started"
---

# Getting started

This guide installs the provider, connects it to a router and makes the first resource. Use a test router, not a router in production.

## What you need

- [OpenTofu](https://opentofu.org/docs/intro/install/) 1.10 or later.
- Go 1.25 or later, to build the provider.
- A VyOS 1.5 router that you can reach with HTTPS. The guide uses the address `10.0.0.1`.

## 1. Build the provider

The provider has no release in the OpenTofu registry yet. Build it from the source:

```bash
git clone https://github.com/freezippo/terraform-provider-vyos.git
cd terraform-provider-vyos
make build
```

Tell OpenTofu where the program is. Write the file `dev.tfrc`, with the full path of the `bin` directory:

```text
provider_installation {
  dev_overrides {
    "registry.opentofu.org/freezippo/vyos" = "/full/path/terraform-provider-vyos/bin"
  }
  direct {}
}
```

Select this file in your shell:

```bash
export TF_CLI_CONFIG_FILE=/full/path/dev.tfrc
```

## 2. Prepare the router

Make an API key and a certificate on the router. See [Prepare the router](../index.md#prepare-the-router) and [TLS](../index.md#tls). Then set the key in your shell:

```bash
export VYOS_API_KEY='<the key>'
```

## 3. Write a configuration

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

## 4. Plan and apply

```bash
tofu plan
```

Do not run `tofu init`. A development override does not need it, and `tofu init` looks for the provider in the registry and gives an error. OpenTofu shows a warning about the development override. This is correct.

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
