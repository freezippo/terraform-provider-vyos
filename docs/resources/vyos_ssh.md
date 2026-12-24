---
page_title: "vyos_ssh Resource"
subcategory: "Services"
description: |-
  Configures the SSH server of the router.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_ssh

Configures the SSH server of the router.

VyOS path: `service ssh`

> **Warning:** The destroy operation stops the SSH access to the router. Make sure that you have a different access. To prevent a mistake, set `lifecycle { prevent_destroy = true }`.

> **Warning:** Before you set `disable_password_authentication = true`, make sure that your public key is in `vyos_system_login_user`.

## Example Usage

```hcl
resource "vyos_ssh" "main" {
  ports                           = ["22"]
  listen_addresses                = ["10.0.0.1"]
  disable_password_authentication = true
  dynamic_protection              = { threshold = 30, block_time = 600 }
}
```

## Notes

- A router has only one resource of this type.

## Schema

### Optional

- `allow_groups` (Set of String) Allow members of a group to login. Rule: illegal characters or more than 32 characters.
- `allow_users` (Set of String) Allow specific users to login. Rule: Illegal characters or more than 100 characters.
- `ciphers` (Set of String) Allowed ciphers.
- `client_keepalive_interval` (Number) Enable transmission of keepalives from server to client. Value: 1 to 65535.
- `deny_groups` (Set of String) Allow members of a group to login. Rule: illegal characters or more than 32 characters.
- `deny_users` (Set of String) Allow specific users to login. Rule: Illegal characters or more than 100 characters.
- `disable_host_validation` (Boolean) Disable IP Address to Hostname lookup.
- `disable_password_authentication` (Boolean) Disable password-based authentication.
- `dynamic_protection` (Object) Allow dynamic protection. See the [nested schema](#nested--dynamic_protection).
- `fido_pin_required` (Boolean) A FIDO key must ask for its PIN.
- `fido_touch_required` (Boolean) A person must touch the FIDO key.
- `hostkey_algorithms` (Set of String) Allowed host key signature algorithms. Values: `ssh-ed25519`, `ssh-ed25519-cert-v01@openssh.com`, `sk-ssh-ed25519@openssh.com`, `sk-ssh-ed25519-cert-v01@openssh.com`, `ssh-rsa`, `rsa-sha2-256`, `rsa-sha2-512`, `ssh-dss`, `ecdsa-sha2-nistp256`, `ecdsa-sha2-nistp384`, `ecdsa-sha2-nistp521`, `sk-ecdsa-sha2-nistp256@openssh.com`, `webauthn-sk-ecdsa-sha2-nistp256@openssh.com`, `ssh-rsa-cert-v01@openssh.com`, `rsa-sha2-256-cert-v01@openssh.com`, `rsa-sha2-512-cert-v01@openssh.com`, `ssh-dss-cert-v01@openssh.com`, `ecdsa-sha2-nistp256-cert-v01@openssh.com`, `ecdsa-sha2-nistp384-cert-v01@openssh.com`, `ecdsa-sha2-nistp521-cert-v01@openssh.com` or `sk-ecdsa-sha2-nistp256-cert-v01@openssh.com`.
- `key_exchanges` (Set of String) Allowed key exchange (KEX) algorithms. Values: `diffie-hellman-group1-sha1`, `diffie-hellman-group14-sha1`, `diffie-hellman-group14-sha256`, `diffie-hellman-group16-sha512`, `diffie-hellman-group18-sha512`, `diffie-hellman-group-exchange-sha1`, `diffie-hellman-group-exchange-sha256`, `ecdh-sha2-nistp256`, `ecdh-sha2-nistp384`, `ecdh-sha2-nistp521`, `curve25519-sha256` or `curve25519-sha256@libssh.org`.
- `listen_addresses` (Set of String) Local IP addresses to listen on.
- `loglevel` (String) Log level. Values: `quiet`, `fatal`, `error`, `info` or `verbose`. VyOS default: `info`.
- `macs` (Set of String) Allowed message authentication code (MAC) algorithms. Values: `hmac-sha1`, `hmac-sha1-96`, `hmac-sha2-256`, `hmac-sha2-512`, `hmac-md5`, `hmac-md5-96`, `umac-64@openssh.com`, `umac-128@openssh.com`, `hmac-sha1-etm@openssh.com`, `hmac-sha1-96-etm@openssh.com`, `hmac-sha2-256-etm@openssh.com`, `hmac-sha2-512-etm@openssh.com`, `hmac-md5-etm@openssh.com`, `hmac-md5-96-etm@openssh.com`, `umac-64-etm@openssh.com` or `umac-128-etm@openssh.com`.
- `ports` (Set of String) Port for SSH service. Value: 1 to 65535. VyOS default: `22`.
- `pubkey_accepted_algorithms` (Set of String) Allowed pubkey signature algorithms. Values: `ssh-ed25519`, `ssh-ed25519-cert-v01@openssh.com`, `sk-ssh-ed25519@openssh.com`, `sk-ssh-ed25519-cert-v01@openssh.com`, `ecdsa-sha2-nistp256`, `ecdsa-sha2-nistp256-cert-v01@openssh.com`, `ecdsa-sha2-nistp384`, `ecdsa-sha2-nistp384-cert-v01@openssh.com`, `ecdsa-sha2-nistp521`, `ecdsa-sha2-nistp521-cert-v01@openssh.com`, `sk-ecdsa-sha2-nistp256@openssh.com`, `sk-ecdsa-sha2-nistp256-cert-v01@openssh.com`, `webauthn-sk-ecdsa-sha2-nistp256@openssh.com`, `ssh-dss`, `ssh-dss-cert-v01@openssh.com`, `ssh-rsa`, `ssh-rsa-cert-v01@openssh.com`, `rsa-sha2-256`, `rsa-sha2-256-cert-v01@openssh.com`, `rsa-sha2-512` or `rsa-sha2-512-cert-v01@openssh.com`.
- `rekey_data` (Number) Threshold data in megabytes. Value: 1 to 65535.
- `rekey_time` (Number) Threshold time in minutes. Value: 1 to 65535.
- `trusted_user_ca` (String) Name of the PKI OpenSSH certificate authority for user certificates.
- `vrfs` (Set of String) VRF instance name. Value: a VRF name. VyOS default: `default`.

<a id="nested--dynamic_protection"></a>
### Nested schema for `dynamic_protection`

Optional:

- `allow_from` (Set of String) Always allow inbound connections from these systems. Values: an IP address or a network, for example `192.0.2.0/24`.
- `block_time` (Number) Block source IP in seconds. Subsequent blocks increase by a factor of 1.5. Value: 1 to 65535. VyOS default: `120`.
- `detect_time` (Number) Remember source IP in seconds before reset their score. Value: 1 to 65535. VyOS default: `1800`.
- `threshold` (Number) Block source IP when their cumulative attack score exceeds threshold. Value: 1 to 65535. VyOS default: `30`.

## Import

The ID is always `service ssh`.

```bash
tofu import vyos_ssh.main 'service ssh'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_ssh.main
  id = "service ssh"
}
```

## Related documents

- [`vyos_system_login_user`](vyos_system_login_user.md)
- [`vyos_firewall_ipv4_input`](vyos_firewall_ipv4_input.md)
