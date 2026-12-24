# vyos_pki_dh

<!-- cmd/gen makes this file. Do not change it. -->

Diffie-Hellman parameters.

VyOS path: `pki dh {name}`

## Import

```bash
tofu import vyos_pki_dh.example '<name>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `name` | string, required | Diffie-Hellman parameters. A change replaces the resource. Rule: the pattern ^(?:[-_a-zA-Z0-9][\w\-\.\+]\*)$. |
| `parameters` | string, required | DH parameters in PEM format. |
