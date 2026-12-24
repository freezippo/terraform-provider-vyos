# vyos_system_option

<!-- cmd/gen makes this file. Do not change it. -->

System Options.

VyOS path: `system option`

This resource manages only the attributes below. It ignores all other nodes of the path. The destroy operation removes only these attributes.

## Import

```bash
tofu import vyos_system_option.example 'system option'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `ctrl_alt_delete` | string | System action on Ctrl-Alt-Delete keystroke. Rule: Must be ignore, reboot, or poweroff. |
| `disable_usb_autosuspend` | bool | Disable autosuspend for all USB devices. |
| `http_client_source_address` | string | Source IP address used to initiate connection. Rule: the VyOS format ip-address. |
| `http_client_source_interface` | string | Interface used to establish connection. |
| `kernel_amd_pstate_driver` | string | Enables and configures pstate driver for AMD Ryzen and Epyc CPUs. |
| `kernel_cpu_disable_nmi_watchdog` | bool | Disable the NMI watchdog, which finds hard CPU lockups. |
| `kernel_cpu_isolate_cpus` | string | CPUs that the scheduler does not use, for example 1,2-5. |
| `kernel_cpu_nohz_full` | string | CPUs in full tickless mode, for example 1,2-5. |
| `kernel_cpu_rcu_no_cbs` | string | CPUs that do not process RCU callbacks, for example 1,2-5. |
| `kernel_debug_wireguard` | bool | Dynamic debugging for Wireguard module. |
| `kernel_disable_hpet` | bool | Disable the High Precision Event Timer (HPET). |
| `kernel_disable_mce` | bool | Disable the Machine Check Exceptions (MCE). |
| `kernel_disable_mitigations` | bool | Disable all optional CPU mitigations. |
| `kernel_disable_power_saving` | bool | Disable CPU power saving mechanisms also known as C states. |
| `kernel_disable_softlockup` | bool | Disable the soft lockup detector for kernel threads. |
| `kernel_memory_default_hugepage_size` | string | Default hugepage size: 2M or 1G. |
| `kernel_memory_disable_numa_balancing` | bool | Disable automatic NUMA memory balancing. |
| `kernel_memory_hugepages` | map of objects | See the section below. |
| `kernel_quiet` | bool | Disable most kernel log messages. |
| `keyboard_layout` | string | System keyboard layout, type ISO2. Rule: Invalid keyboard layout. VyOS default: `us`. |
| `performance_profiles` | list of string | Tune system performance. |
| `reboot_on_panic` | bool | Reboot system on kernel panic. |
| `reboot_on_upgrade_failure` | number | Minutes before a reboot into the previous image after an unsuccessful upgrade: 5 to 30. |
| `resource_limits_max_map_count` | string | Maximum number of memory map areas of a process: auto, or 65530 to 2147483647. VyOS default: `auto`. |
| `resource_limits_shmmax` | string | Maximum size of a shared memory segment in bytes: auto, or a minimum of 8589934592. VyOS default: `auto`. |
| `root_partition_auto_resize` | bool | Enable root partition auto-extention on system boot. |
| `ssh_client_source_address` | string | Source IP address used to initiate connection. Rule: the VyOS format ip-address. |
| `ssh_client_source_interface` | string | Interface used to establish connection. |
| `startup_beep` | bool | plays sound via system speaker when you can login. |
| `time_format` | string | System time-format. Rule: the pattern ^(?:(12-hour\|24-hour))$. VyOS default: `12-hour`. |

### `kernel_memory_hugepages.<key>`

| Attribute | Type | Description |
|---|---|---|
| `hugepage_count` | number, required | Number of hugepages of this size. |
