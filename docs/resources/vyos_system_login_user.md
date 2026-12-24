---
page_title: "vyos_system_login_user Resource"
subcategory: "System"
description: |-
  Configures one local user account with its password and its SSH keys.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_system_login_user

Configures one local user account with its password and its SSH keys.

VyOS path: `system login user {name}`

> **Warning:** The destroy operation removes the account. Make sure that you have a different access. To prevent a mistake, set `lifecycle { prevent_destroy = true }`.

## Example Usage

```hcl
resource "vyos_system_login_user" "alice" {
  name               = "alice"
  full_name          = "Alice Example"
  encrypted_password = var.alice_password_hash # openssl passwd -6

  public_keys = {
    "alice@laptop" = {
      type = "ssh-ed25519"
      key  = "AAAAC3NzaC1lZDI1NTE5AAAAIAABAgMEBQYHCAkKCwwNDg8QERITFBUWFxgZGhscHR4f"
    }
  }
}
```

Declare `var.alice_password_hash` as an input variable with `sensitive = true`. Do not write secrets in the configuration.

## Notes

- Set `encrypted_password`, because VyOS changes a plain password during the commit. To make the value, use `openssl passwd -6` (OpenSSL 1.1.1 or later, not the `openssl` of macOS). VyOS Stream 2026.03 rejects yescrypt hashes (`$y$`).
- `key` of a public key is only the middle part of the line in the `.pub` file, without the type and the comment.
- A new VyOS installation contains the user that you selected. Import it first.

## Schema

### Required

- `name` (String) Local user account information. A change replaces the resource. Rule: Username contains illegal characters or exceeds 100 character limitation.

### Optional

- `disable` (Boolean) Disable instance.
- `encrypted_password` (String, Sensitive) Encrypted password. Rule: Invalid encrypted password. VyOS default: `!`.
- `full_name` (String) Full name of the user (use quotes for names with spaces). Rule: Cannot use ':' in full name.
- `home_directory` (String) Home directory. Value: a text that matches `\/$|(\/[a-zA-Z_0-9-.]+)+`.
- `otp_key` (String, Sensitive) Key/secret the token algorithm (see RFC4226).
- `otp_rate_limit` (Number) Limit number of logins (rate-limit) per rate-time. Value: 1 to 10. VyOS default: `3`.
- `otp_rate_time` (Number) Limit number of logins (rate-limit) per rate-time. Value: 15 to 600. VyOS default: `30`.
- `otp_window_size` (Number) Set window of concurrently valid codes. Value: 1 to 21. VyOS default: `3`.
- `principals` (Set of String) Principals that a user certificate can contain.
- `public_keys` (Map of Object) Remote access public keys. See the [nested schema](#nested--public_keys).

<a id="nested--public_keys"></a>
### Nested schema for `public_keys.<key>`

Required:

- `key` (String) Public key value (Base64 encoded).
- `type` (String) SSH public key type. Values: `ssh-dss`, `ssh-rsa`, `ecdsa-sha2-nistp256`, `ecdsa-sha2-nistp384`, `ecdsa-sha2-nistp521`, `ssh-ed25519`, `sk-ecdsa-sha2-nistp256@openssh.com` or `sk-ssh-ed25519@openssh.com`.

Optional:

- `options` (String) Optional public key options.

## Import

The ID is the value of `name`.

```bash
tofu import vyos_system_login_user.alice 'alice'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_system_login_user.alice
  id = "alice"
}
```

## Related documents

- [`vyos_ssh`](vyos_ssh.md)
- [`vyos_system_login`](vyos_system_login.md)
