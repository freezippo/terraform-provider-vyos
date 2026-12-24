# vyos_pki_certificate

<!-- cmd/gen makes this file. Do not change it. -->

Certificate.

VyOS path: `pki certificate {name}`

## Import

```bash
tofu import vyos_pki_certificate.example '<name>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `name` | string, required | Certificate. A change replaces the resource. Rule: the pattern ^(?:[-_a-zA-Z0-9][\w\-\.\+]\*)$. |
| `acme` | object | Automatic Certificate Management Environment (ACME) request. See the section below. |
| `certificate` | string | Certificate in PEM format. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `private_key` | string, sensitive | Private key in PEM format. |
| `private_password_protected` | bool | Private key portion is password protected. |
| `revoke` | bool | Include certificate in parent CRL. |

### `acme`

| Attribute | Type | Description |
|---|---|---|
| `domain_names` | set of string | Domain Name. Rule: Invalid domain name (RFC 1123 section 2). May only contain letters, numbers and .-_. |
| `email` | string | Email address to associate with certificate. Rule: the pattern ^(?:[^\s@]+@([^\s@.,]+\.)+[^\s@.,]{2,})$. |
| `listen_address` | string | Local IPv4 addresses to listen on. Rule: the VyOS format ipv4-address. |
| `rsa_key_size` | string | Size of the RSA key. Rule: the pattern ^(?:(2048\|3072\|4096))$. VyOS default: `2048`. |
| `url` | string | Remote URL. VyOS default: `https://acme-v02.api.letsencrypt.org/directory`. |
