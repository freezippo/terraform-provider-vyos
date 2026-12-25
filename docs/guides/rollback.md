---
page_title: "Rollback"
---

# Rollback

This guide shows how to go back to the old configuration if a change causes a problem.

| Problem | Solution |
|---|---|
| VyOS rejects the change | Nothing to do. VyOS does not keep a rejected commit. Correct the configuration and apply again. |
| The change stops the access to the router | [Automatic rollback](#automatic-rollback) with `confirm_minutes` |
| The change is active, but the network does not operate correctly | [Go back with Git](#go-back-with-git) |
| You must go back immediately, or many resources changed | [Go back to a checkpoint](#go-back-to-a-checkpoint) |

OpenTofu itself has no rollback. If an apply stops after an error, the resources that were complete before the error stay changed.

## Automatic rollback

Set `confirm_minutes` in the provider:

```hcl
provider "vyos" {
  url             = "https://10.0.0.1"
  ca_cert_file    = "router-ca.pem"
  confirm_minutes = 2
}
```

Or set it only for one dangerous change:

```bash
VYOS_CONFIRM_MINUTES=2 tofu apply change.tfplan
```

Each commit then has these steps:

1. The provider sends the change, and VyOS starts a timer (`commit-confirm`).
2. The provider makes a **new** connection to the router and confirms the change. Then it saves the configuration.
3. If the provider cannot connect, VyOS restores the old configuration after 2 minutes. The provider waits for this, reads the router again, and gives this error:

   ```text
   after the commit, the provider could not connect to the router again. VyOS restored the old configuration
   ```

The state then agrees with the router. Correct the configuration and apply again.

### Prepare the router

VyOS can restore the configuration in two ways. The default is a **reboot**, which stops all traffic for some minutes. Set the action to `reload` before you use `confirm_minutes`. VyOS then restores the configuration without a reboot:

```hcl
resource "vyos_config" "commit_confirm" {
  path   = ["system", "config-management", "commit-confirm"]
  config = jsonencode({ action = "reload" })
}
```

`reload` needs the archive of the old configurations. A standard installation has it: `system config-management commit-revisions 100`. If it is absent, VyOS rejects the action `reload`: set `commit-revisions` first.

### Limits

- The provider examines only its own access to the API. It does not know if the users have a connection to the internet. For other conditions, use [checks](vpn-with-checks.md), and [go back with Git](#go-back-with-git).
- The rollback applies to one commit, thus to one resource. The resources that OpenTofu changed before in the same apply stay changed.
- Each commit needs some more seconds for the confirmation.
- With the action `reboot`, do not use `save = false`. The reboot restores the last **saved** configuration, and removes all changes after it.
- Do not use `commit-confirm` on the router during an apply. VyOS permits only one timer. The provider then gives the error `Another confirm is pending`, and does not confirm the change of the other person.

## Go back with Git

This is the usual solution if you still have the access to the router. The old configuration is in Git, and OpenTofu calculates the difference:

```bash
git revert <commit>
tofu plan -out=rollback.tfplan
tofu apply rollback.tfplan
```

Read the plan before you apply it. To go back faster, limit the plan to the resources with the problem: `tofu plan -target=vyos_firewall_ipv4_input.main -out=rollback.tfplan`.

Do not restore an old state file. The state must agree with the router, and not with the old configuration.

## Go back to a checkpoint

A checkpoint is a file on the router with the full configuration. Make it before a large change:

```bash
curl --cacert router-ca.pem https://10.0.0.1/config-file \
  --form-string key="$VYOS_API_KEY" \
  --form-string data='{"op": "save", "file": "/config/before-change.boot"}'
```

To go back, load the file. VyOS replaces the full configuration in one commit, without a reboot:

```bash
curl --cacert router-ca.pem https://10.0.0.1/config-file \
  --form-string key="$VYOS_API_KEY" \
  --form-string data='{"op": "load", "file": "/config/before-change.boot"}'
```

Then do these steps:

1. Save the configuration. The `load` operation changes only the active configuration:

   ```bash
   curl --cacert router-ca.pem https://10.0.0.1/config-file \
     --form-string key="$VYOS_API_KEY" --form-string data='{"op": "save"}'
   ```

2. Go back to the old configuration in Git also. If you do not do this, the next `tofu apply` makes the change again.
3. Run `tofu plan`. It must show no changes.

If you have no access to the API, use the console of the router: `configure`, `load /config/before-change.boot`, `commit`, `save`.

**Caution:** The file contains all secrets of the router. It also restores changes that other persons made after the checkpoint to their old values.

## Related documents

- [Safe changes](safe-changes.md)
- [VPN and BGP with checks](vpn-with-checks.md)
