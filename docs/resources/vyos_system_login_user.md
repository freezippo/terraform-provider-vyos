# vyos_system_login_user

<!-- cmd/gen makes this file. Do not change it. -->

Local user account information.

VyOS path: `system login user {name}`

## Import

```bash
tofu import vyos_system_login_user.example '<name>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `name` | string, required | Local user account information. A change replaces the resource. Rule: Username contains illegal characters or exceeds 100 character limitation. |
| `disable` | bool | Disable instance. |
| `encrypted_password` | string, sensitive | Encrypted password. Rule: Invalid encrypted password for $VAR(../../@). VyOS default: `!`. |
| `full_name` | string | Full name of the user (use quotes for names with spaces). Rule: Cannot use ':' in full name. |
| `home_directory` | string | Home directory. Rule: the pattern ^(?:\/$\|(\/[a-zA-Z_0-9-.]+)+)$. |
| `otp_key` | string, sensitive | Key/secret the token algorithm (see RFC4226). |
| `otp_rate_limit` | number | Limit number of logins (rate-limit) per rate-time. Rule: Number of login attempts must me between 1 and 10. VyOS default: `3`. |
| `otp_rate_time` | number | Limit number of logins (rate-limit) per rate-time. Rule: Rate limit time interval must be between 15 and 600 seconds. VyOS default: `30`. |
| `otp_window_size` | number | Set window of concurrently valid codes. Rule: Window of concurrently valid codes must be between 1 and 21. VyOS default: `3`. |
| `principals` | set of string | Principals that a user certificate can contain. |
| `public_keys` | map of objects | Remote access public keys. See the section below. |

### `public_keys.<key>`

| Attribute | Type | Description |
|---|---|---|
| `key` | string, required | Public key value (Base64 encoded). |
| `options` | string | Optional public key options. |
| `type` | string, required | SSH public key type. Rule: the pattern ^(?:(ssh-dss\|ssh-rsa\|ecdsa-sha2-nistp256\|ecdsa-sha2-nistp384\|ecdsa-sha2-nistp521\|ssh-ed25519\|sk-ecdsa-sha2-nistp256@openssh.com\|sk-ssh-ed25519@openssh.com))$. |
