# vyos_static_arp

<!-- cmd/gen makes this file. Do not change it. -->

Interface configuration.

VyOS path: `protocols static arp interface {interface}`

The destroy operation also removes `protocols static`, if it has no other content.

## Import

```bash
tofu import vyos_static_arp.example '<interface>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `interface` | string, required | Interface configuration. A change replaces the resource. |
| `addresses` | map of objects, required | IP address for static ARP entry. Key rule: the VyOS format ipv4-address. See the section below. |

### `addresses.<key>`

| Attribute | Type | Description |
|---|---|---|
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `mac` | string, required | Media Access Control (MAC) address. Rule: the VyOS format mac-address. |
