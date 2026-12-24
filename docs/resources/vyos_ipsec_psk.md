# vyos_ipsec_psk

<!-- cmd/gen makes this file. Do not change it. -->

Pre-shared key name.

VyOS path: `vpn ipsec authentication psk {name}`

## Import

```bash
tofu import vyos_ipsec_psk.example '<name>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `name` | string, required | Pre-shared key name. A change replaces the resource. |
| `dhcp_interfaces` | set of string | DHCP interface supplying next-hop IP address. |
| `ids` | set of string, required | ID for authentication. |
| `secret` | string, required, sensitive | IKE pre-shared secret key. |
| `secret_type` | string | VyOS default: `plaintext`. |
