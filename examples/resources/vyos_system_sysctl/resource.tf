resource "vyos_system_sysctl" "main" {
  parameters = {
    "net.core.rmem_max"                 = { value = "16777216" }
    "net.ipv4.neigh.default.gc_thresh3" = { value = "8192" }
  }
}
