# vyos_ssh

<!-- cmd/gen makes this file. Do not change it. -->

Secure Shell (SSH).

VyOS path: `service ssh`

## Import

```bash
tofu import vyos_ssh.example 'service ssh'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `allow_groups` | set of string | Allow members of a group to login. Rule: illegal characters or more than 32 characters. |
| `allow_users` | set of string | Allow specific users to login. Rule: Illegal characters or more than 100 characters. |
| `ciphers` | set of string | Allowed ciphers. |
| `client_keepalive_interval` | number | Enable transmission of keepalives from server to client. Rule: the range 1 to 65535. |
| `deny_groups` | set of string | Allow members of a group to login. Rule: illegal characters or more than 32 characters. |
| `deny_users` | set of string | Allow specific users to login. Rule: Illegal characters or more than 100 characters. |
| `disable_host_validation` | bool | Disable IP Address to Hostname lookup. |
| `disable_password_authentication` | bool | Disable password-based authentication. |
| `dynamic_protection` | object | Allow dynamic protection. See the section below. |
| `fido_pin_required` | bool | A FIDO key must ask for its PIN. |
| `fido_touch_required` | bool | A person must touch the FIDO key. |
| `hostkey_algorithms` | set of string | Allowed host key signature algorithms. Rule: the pattern ^(?:(ssh-ed25519\|ssh-ed25519-cert-v01@openssh.com\|sk-ssh-ed25519@openssh.com\|sk-ssh-ed25519-cert-v01@openssh.com\|ssh-rsa\|rsa-sha2-256\|rsa-sha2-512\|ssh-dss\|ecdsa-sha2-nistp256\|ecdsa-sha2-nistp384\|ecdsa-sha2-nistp521\|sk-ecdsa-sha2-nistp256@openssh.com\|webauthn-sk-ecdsa-sha2-nistp256@openssh.com\|ssh-rsa-cert-v01@openssh.com\|rsa-sha2-256-cert-v01@openssh.com\|rsa-sha2-512-cert-v01@openssh.com\|ssh-dss-cert-v01@openssh.com\|ecdsa-sha2-nistp256-cert-v01@openssh.com\|ecdsa-sha2-nistp384-cert-v01@openssh.com\|ecdsa-sha2-nistp521-cert-v01@openssh.com\|sk-ecdsa-sha2-nistp256-cert-v01@openssh.com))$. |
| `key_exchanges` | set of string | Allowed key exchange (KEX) algorithms. Rule: the pattern ^(?:(diffie-hellman-group1-sha1\|diffie-hellman-group14-sha1\|diffie-hellman-group14-sha256\|diffie-hellman-group16-sha512\|diffie-hellman-group18-sha512\|diffie-hellman-group-exchange-sha1\|diffie-hellman-group-exchange-sha256\|ecdh-sha2-nistp256\|ecdh-sha2-nistp384\|ecdh-sha2-nistp521\|curve25519-sha256\|curve25519-sha256@libssh.org))$. |
| `listen_addresses` | set of string | Local IP addresses to listen on. |
| `loglevel` | string | Log level. Rule: the pattern ^(?:(quiet\|fatal\|error\|info\|verbose))$. VyOS default: `info`. |
| `macs` | set of string | Allowed message authentication code (MAC) algorithms. Rule: the pattern ^(?:(hmac-sha1\|hmac-sha1-96\|hmac-sha2-256\|hmac-sha2-512\|hmac-md5\|hmac-md5-96\|umac-64@openssh.com\|umac-128@openssh.com\|hmac-sha1-etm@openssh.com\|hmac-sha1-96-etm@openssh.com\|hmac-sha2-256-etm@openssh.com\|hmac-sha2-512-etm@openssh.com\|hmac-md5-etm@openssh.com\|hmac-md5-96-etm@openssh.com\|umac-64-etm@openssh.com\|umac-128-etm@openssh.com))$. |
| `ports` | set of string | Port for SSH service. Rule: the range 1 to 65535. VyOS default: `22`. |
| `pubkey_accepted_algorithms` | set of string | Allowed pubkey signature algorithms. Rule: the pattern ^(?:(ssh-ed25519\|ssh-ed25519-cert-v01@openssh.com\|sk-ssh-ed25519@openssh.com\|sk-ssh-ed25519-cert-v01@openssh.com\|ecdsa-sha2-nistp256\|ecdsa-sha2-nistp256-cert-v01@openssh.com\|ecdsa-sha2-nistp384\|ecdsa-sha2-nistp384-cert-v01@openssh.com\|ecdsa-sha2-nistp521\|ecdsa-sha2-nistp521-cert-v01@openssh.com\|sk-ecdsa-sha2-nistp256@openssh.com\|sk-ecdsa-sha2-nistp256-cert-v01@openssh.com\|webauthn-sk-ecdsa-sha2-nistp256@openssh.com\|ssh-dss\|ssh-dss-cert-v01@openssh.com\|ssh-rsa\|ssh-rsa-cert-v01@openssh.com\|rsa-sha2-256\|rsa-sha2-256-cert-v01@openssh.com\|rsa-sha2-512\|rsa-sha2-512-cert-v01@openssh.com))$. |
| `rekey_data` | number | Threshold data in megabytes. Rule: the range 1 to 65535. |
| `rekey_time` | number | Threshold time in minutes. Rule: the range 1 to 65535. |
| `trusted_user_ca` | string | Name of the PKI OpenSSH certificate authority for user certificates. |
| `vrfs` | set of string | VRF instance name. Rule: VRF instance name must be 15 characters or less and can not be named as regular network interfaces. A name must starts from a letter. VyOS default: `default`. |

### `dynamic_protection`

| Attribute | Type | Description |
|---|---|---|
| `allow_from` | set of string | Always allow inbound connections from these systems. Rule: the VyOS format ip-address or the VyOS format ip-prefix. |
| `block_time` | number | Block source IP in seconds. Subsequent blocks increase by a factor of 1.5. Rule: the range 1 to 65535. VyOS default: `120`. |
| `detect_time` | number | Remember source IP in seconds before reset their score. Rule: the range 1 to 65535. VyOS default: `1800`. |
| `threshold` | number | Block source IP when their cumulative attack score exceeds threshold. Rule: the range 1 to 65535. VyOS default: `30`. |
