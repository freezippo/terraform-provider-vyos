# vyos_pki_openssh

<!-- cmd/gen makes this file. Do not change it. -->

OpenSSH public and private keys.

VyOS path: `pki openssh {name}`

## Import

```bash
tofu import vyos_pki_openssh.example '<name>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `name` | string, required | OpenSSH public and private keys. A change replaces the resource. |
| `private_key` | string, sensitive | Private key in PEM format. |
| `private_password_protected` | bool | Private key portion is password protected. |
| `public_key` | string | Public key in PEM format. |
| `public_type` | string | SSH public key type. Rule: the pattern ^(?:(ssh-rsa))$. |
