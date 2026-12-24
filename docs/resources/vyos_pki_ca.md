# vyos_pki_ca

<!-- cmd/gen makes this file. Do not change it. -->

Certificate Authority.

VyOS path: `pki ca {name}`

## Import

```bash
tofu import vyos_pki_ca.example '<name>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `name` | string, required | Certificate Authority. A change replaces the resource. Rule: the pattern ^(?:[-_a-zA-Z0-9][\w\-\.\+]\*)$. |
| `certificate` | string | Certificate in PEM format. |
| `crls` | set of string | Certificate revocation list in PEM format. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `private_key` | string, sensitive | Private key in PEM format. |
| `private_password_protected` | bool | Private key portion is password protected. |
| `revoke` | bool | Include certificate in parent CRL. |
| `system_install` | bool | Add this certificate authority to the trusted certificates of the operating system. |
