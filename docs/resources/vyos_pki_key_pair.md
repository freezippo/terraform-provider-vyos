# vyos_pki_key_pair

<!-- cmd/gen makes this file. Do not change it. -->

Public and private keys.

VyOS path: `pki key-pair {name}`

## Import

```bash
tofu import vyos_pki_key_pair.example '<name>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `name` | string, required | Public and private keys. A change replaces the resource. |
| `private_key` | string, sensitive | Private key in PEM format. |
| `private_password_protected` | bool | Private key portion is password protected. |
| `public_key` | string | Public key in PEM format. |
