---
page_title: "vyos_system_option Resource"
subcategory: "System"
description: |-
  Configures different options of the system, for example the performance profile, the keyboard and the kernel options.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_system_option

Configures different options of the system, for example the performance profile, the keyboard and the kernel options.

VyOS path: `system option`

## Example Usage

```hcl
resource "vyos_system_option" "main" {
  reboot_on_upgrade_failure = 5
  reboot_on_panic           = true
  performance_profiles      = ["virtual-guest", "network-throughput"]
  time_format               = "24-hour"
}
```

## Notes

- This resource manages only the attributes below. It ignores all other nodes of the path. The destroy operation removes only these attributes.
- A router has only one resource of this type.
- A new VyOS installation contains `reboot-on-upgrade-failure`. Import this resource first.
- In `performance_profiles`, the sequence is important. VyOS applies the profiles one after the other.
- The `kernel_*` attributes, other than `kernel_debug_wireguard`, change the boot parameters. They have an effect after a reboot.

## Schema

### Optional

- `ctrl_alt_delete` (String) System action on Ctrl-Alt-Delete keystroke. Values: `ignore`, `reboot` or `poweroff`.
- `disable_usb_autosuspend` (Boolean) Disable autosuspend for all USB devices.
- `http_client_source_address` (String) Source IP address used to initiate connection. Value: an IP address.
- `http_client_source_interface` (String) Interface used to establish connection.
- `kernel_amd_pstate_driver` (String) Enables and configures pstate driver for AMD Ryzen and Epyc CPUs.
- `kernel_cpu_disable_nmi_watchdog` (Boolean) Disable the NMI watchdog, which finds hard CPU lockups.
- `kernel_cpu_isolate_cpus` (String) CPUs that the scheduler does not use, for example 1,2-5.
- `kernel_cpu_nohz_full` (String) CPUs in full tickless mode, for example 1,2-5.
- `kernel_cpu_rcu_no_cbs` (String) CPUs that do not process RCU callbacks, for example 1,2-5.
- `kernel_debug_wireguard` (Boolean) Dynamic debugging for Wireguard module.
- `kernel_disable_hpet` (Boolean) Disable the High Precision Event Timer (HPET).
- `kernel_disable_mce` (Boolean) Disable the Machine Check Exceptions (MCE).
- `kernel_disable_mitigations` (Boolean) Disable all optional CPU mitigations.
- `kernel_disable_power_saving` (Boolean) Disable CPU power saving mechanisms also known as C states.
- `kernel_disable_softlockup` (Boolean) Disable the soft lockup detector for kernel threads.
- `kernel_memory_default_hugepage_size` (String) Default hugepage size: 2M or 1G.
- `kernel_memory_disable_numa_balancing` (Boolean) Disable automatic NUMA memory balancing.
- `kernel_memory_hugepages` (Map of Object) Size of the huge pages, for example 2M or 1G. See the [nested schema](#nested--kernel_memory_hugepages).
- `kernel_quiet` (Boolean) Disable most kernel log messages.
- `keyboard_layout` (String) System keyboard layout, type ISO2. Values: `us`, `uk`, `fr`, `de`, `es`, `fi`, `it`, `jp106`, `no`, `dk`, `se-latin1` or `dvorak`. VyOS default: `us`.
- `performance_profiles` (List of String) Tune system performance.
- `reboot_on_panic` (Boolean) Reboot system on kernel panic.
- `reboot_on_upgrade_failure` (Number) Minutes before a reboot into the previous image after an unsuccessful upgrade: 5 to 30.
- `resource_limits_max_map_count` (String) Maximum number of memory map areas of a process: auto, or 65530 to 2147483647. VyOS default: `auto`.
- `resource_limits_shmmax` (String) Maximum size of a shared memory segment in bytes: auto, or a minimum of 8589934592. VyOS default: `auto`.
- `root_partition_auto_resize` (Boolean) Enable root partition auto-extention on system boot.
- `ssh_client_source_address` (String) Source IP address used to initiate connection. Value: an IP address.
- `ssh_client_source_interface` (String) Interface used to establish connection.
- `startup_beep` (Boolean) plays sound via system speaker when you can login.
- `time_format` (String) System time-format. Values: `12-hour` or `24-hour`. VyOS default: `12-hour`.

<a id="nested--kernel_memory_hugepages"></a>
### Nested schema for `kernel_memory_hugepages.<key>`

Required:

- `hugepage_count` (Number) Number of hugepages of this size.

## Import

The ID is always `system option`.

```bash
tofu import vyos_system_option.main 'system option'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_system_option.main
  id = "system option"
}
```

## Related documents

- [`vyos_system_sysctl`](vyos_system_sysctl.md)
