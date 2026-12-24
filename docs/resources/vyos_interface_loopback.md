# vyos_interface_loopback

<!-- cmd/gen makes this file. Do not change it. -->

Loopback Interface.

VyOS path: `interfaces loopback {name}`

VyOS makes this entry itself. The destroy operation removes the content of the entry, and the entry stays.

## Import

```bash
tofu import vyos_interface_loopback.example '<name>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `name` | string, required | Loopback Interface. A change replaces the resource. Rule: Loopback interface must be named lo. |
| `addresses` | set of string | IP address. Rule: the VyOS format ip-host. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `ip_source_validation` | string | Source validation by reversed path (RFC3704). Rule: the pattern ^(?:(strict\|loose\|disable))$. |
