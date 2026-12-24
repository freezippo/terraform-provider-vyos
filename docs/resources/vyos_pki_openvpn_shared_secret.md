# vyos_pki_openvpn_shared_secret

<!-- cmd/gen makes this file. Do not change it. -->

OpenVPN shared secret key.

VyOS path: `pki openvpn shared-secret {name}`

## Import

```bash
tofu import vyos_pki_openvpn_shared_secret.example '<name>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `name` | string, required | OpenVPN shared secret key. A change replaces the resource. |
| `key` | string, required, sensitive | OpenVPN shared secret key data. |
| `version` | string | OpenVPN shared secret key version. |
