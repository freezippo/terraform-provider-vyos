package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// adopt imports a resource and keeps it in the state, because VyOS has this configuration after the installation.
func (b bench) adopt(config, address, id string) resource.TestStep {
	return resource.TestStep{Config: config, ResourceName: address, ImportState: true, ImportStateId: id, ImportStatePersist: true}
}

// system has the steps for the simulated server and for the test router. The router must have a host name.
func (b bench) system() {
	b.t.Helper()
	root := []string{"system"}
	config := func(lines ...string) string { return b.config(block("system", "test", lines...)) }
	first := config(`host_name = "tf-test"`, `domain_name = "example.com"`, `domain_search = ["example.net", "example.com"]`,
		`name_servers = ["192.0.2.53", "192.0.2.52"]`, `time_zone = "Europe/Berlin"`,
		`static_host_mapping = { "printer.example.com" = { addresses = ["192.0.2.30"], aliases = ["printer"] } }`)
	b.testPaths([][]string{{"system", "host-name"}, {"system", "domain-name"}, {"system", "static-host-mapping", "host-name", "printer.example.com"}},
		resource.TestStep{Config: first, ExpectError: matches("import it with this ID: system")},
		b.adopt(first, "vyos_system.test", "system"),
		resource.TestStep{
			Config: first,
			Check: b.on(root, "host-name tf-test", "domain-search example.net", "name-server 192.0.2.53", "time-zone Europe/Berlin",
				"static-host-mapping host-name printer.example.com alias printer", "login"),
		},
		b.importBy("vyos_system.test", "system", "host_name"),
		resource.TestStep{
			Config: config(`host_name = "tf-test2"`, `name_servers = ["192.0.2.52", "192.0.2.53"]`),
			Check: b.on(root, "host-name tf-test2", "name-server 192.0.2.52", "!domain-name", "!domain-search", "!time-zone",
				"!static-host-mapping host-name", "login"),
		},
		resource.TestStep{Config: b.config(), Check: b.on(root, "!host-name", "!name-server", "login")}, // the users stay
	)
}

// login has the steps for the simulated server and for the test router.
func (b bench) login() {
	b.t.Helper()
	root := []string{"system", "login"}
	const hash = "$6$tftest$" + "0123456789012345678901234567890123456789012345678901234567890123456789012345678901234."
	const key = "AAAAC3NzaC1lZDI1NTE5AAAAIAABAgMEBQYHCAkKCwwNDg8QERITFBUWFxgZGhscHR4f"
	user := func(lines ...string) string {
		return block("system_login_user", "test", append([]string{`name = "tf-test"`}, lines...)...)
	}
	b.testPaths([][]string{append(root[:2:2], "user", "tf-test"), append(root[:2:2], "banner"), append(root[:2:2], "radius", "server")},
		resource.TestStep{
			Config: b.config(user(`full_name = "one two"`, fmt.Sprintf("encrypted_password = %q", hash),
				fmt.Sprintf(`public_keys = { "a@example.com" = { type = "ssh-ed25519", key = %q } }`, key)),
				block("system_login", "test", `banner_pre_login = "Test router\\nsecond line"`, "timeout = 3600",
					`radius_server = { "192.0.2.60" = { key = "tf-secret", timeout = 3 } }`)),
			Check: b.on(root, "user tf-test authentication public-keys a@example.com type ssh-ed25519", "user tf-test full-name",
				"banner pre-login", "timeout 3600", "radius server 192.0.2.60 key tf-secret"),
		},
		b.importStep("vyos_system_login_user.test", "tf-test"), b.importBy("vyos_system_login.test", "system login", "timeout"),
		resource.TestStep{
			Config: b.config(user("disable = true"), block("system_login", "test", "timeout = 600")),
			Check: b.on(root, "user tf-test disable", "!user tf-test full-name", "!user tf-test authentication public-keys a@example.com",
				"timeout 600", "!banner pre-login", "!radius server"),
		},
		resource.TestStep{Config: b.config(user()), Check: b.on(root, "user tf-test", "!timeout")}, // the users stay
	)
}

// systemServices has the steps for the simulated server and for the test router. The router must have NTP and syslog, but not SSH.
func (b bench) systemServices() {
	b.t.Helper()
	var root []string
	first := b.config(
		block("ntp", "test", `server = { "192.0.2.5" = { prefer = true }, "ntp.example.com" = { pool = true } }`, `allow_clients = ["192.0.2.0/24"]`),
		block("ssh", "test", `ports = ["22", "2222"]`, "disable_host_validation = true", `loglevel = "verbose"`, "dynamic_protection = {}"),
		block("system_syslog", "test", `local_facility = { all = { level = "info" }, local7 = { level = "debug" } }`,
			`remote = { "192.0.2.7" = { facility = { all = { level = "warning" } }, port = 1514, protocol = "tcp", format_octet_counted = true } }`))
	b.testPaths([][]string{{"service", "ntp"}, {"service", "ssh"}, {"system", "syslog"}},
		b.adopt(first, "vyos_ntp.test", "service ntp"), b.adopt(first, "vyos_system_syslog.test", "system syslog"),
		resource.TestStep{
			Config: first,
			Check: b.on(root, "service ntp server 192.0.2.5 prefer", "service ntp allow-client address 192.0.2.0/24", "service ssh port 2222",
				"service ssh dynamic-protection", "system syslog remote 192.0.2.7 facility all level warning", "system syslog local facility local7"),
		},
		b.importBy("vyos_ssh.test", "service ssh", "loglevel"),
		resource.TestStep{
			Config: b.config(block("ntp", "test", `server = { "192.0.2.6" = {} }`), block("ssh", "test", `ports = ["22"]`, "dynamic_protection = { threshold = 40 }"),
				block("system_syslog", "test", `local_facility = { all = { level = "info" } }`)),
			Check: b.on(root, "service ntp server 192.0.2.6", "!service ntp server 192.0.2.5", "!service ntp allow-client address", "!service ssh port 2222",
				"service ssh dynamic-protection threshold 40", "!service ssh loglevel", "!system syslog remote 192.0.2.7", "!system syslog local facility local7"),
		},
	)
}

// lists has the steps for the simulated server and for the test router.
func (b bench) lists() {
	b.t.Helper()
	root := []string{"policy"}
	kinds := []struct{ kind, node, first, second string }{
		{"as_path_list", "as-path-list", "^65001_", "_65002$"},
		{"community_list", "community-list", "65000:100", "65000:1.."},
		{"extcommunity_list", "extcommunity-list", "65000:100", "65000:200"},
		{"large_community_list", "large-community-list", "65000:1:1", "65000:1:2"},
	}
	names := map[string]string{"community_list": "150", "extcommunity_list": "tf-test", "large_community_list": "tf-test", "as_path_list": "tf-test"}
	var absent [][]string
	var first, second string
	var checks1, checks2 []string
	imports := []resource.TestStep{}
	for _, k := range kinds {
		name := names[k.kind]
		absent = append(absent, []string{"policy", k.node, name})
		first += block(k.kind, "test", fmt.Sprintf("name = %q", name), `description = "one two"`, fmt.Sprintf(`rule = {
			10 = { action = "permit", regex = %q }
			20 = { action = "deny", regex = %q }
		}`, k.first, k.second))
		second += block(k.kind, "test", fmt.Sprintf("name = %q", name), fmt.Sprintf(`rule = { 20 = { action = "permit", regex = %q } }`, k.second))
		checks1 = append(checks1, k.node+" "+name+" rule 10 regex "+k.first, k.node+" "+name+" rule 20 action deny")
		checks2 = append(checks2, k.node+" "+name+" rule 20 action permit", "!"+k.node+" "+name+" rule 10", "!"+k.node+" "+name+" description")
		imports = append(imports, b.importStep("vyos_"+k.kind+".test", name))
	}
	steps := append([]resource.TestStep{{Config: b.config(first), Check: b.on(root, checks1...)}}, imports...)
	b.testPaths(absent, append(steps, resource.TestStep{Config: b.config(second), Check: b.on(root, checks2...)})...)
}

// bfd has the steps for the simulated server and for the test router.
func (b bench) bfd() {
	b.t.Helper()
	root := []string{"protocols", "bfd"}
	profile := func(lines ...string) string {
		return block("bfd_profile", "test", append([]string{`name = "tf-test"`}, lines...)...)
	}
	peer := func(lines ...string) string {
		return block("bfd_peer", "test", append([]string{`address = "192.0.2.250"`}, lines...)...)
	}
	b.testPaths([][]string{append(root[:2:2], "profile", "tf-test"), append(root[:2:2], "peer", "192.0.2.250")},
		resource.TestStep{
			Config: b.config(profile("interval_receive = 200", "interval_transmit = 200", "interval_multiplier = 4"),
				peer("profile = vyos_bfd_profile.test.name", "multihop = true", `source_address = "192.0.2.1"`)),
			Check: b.on(root, "profile tf-test interval multiplier 4", "peer 192.0.2.250 profile tf-test", "peer 192.0.2.250 multihop"),
		},
		b.importStep("vyos_bfd_profile.test", "tf-test"), b.importBy("vyos_bfd_peer.test", "192.0.2.250", "address"),
		resource.TestStep{
			Config: b.config(profile("passive = true"), peer("shutdown = true")),
			Check: b.on(root, "profile tf-test passive", "!profile tf-test interval receive", "peer 192.0.2.250 shutdown",
				"!peer 192.0.2.250 profile", "!peer 192.0.2.250 multihop"),
		},
	)
}

// syncGroup has the steps for the simulated server and for the test router.
func (b bench) syncGroup(iface string) {
	b.t.Helper()
	root := []string{"high-availability"}
	group := func(name string, vrid int) string {
		return block("vrrp_group", name, fmt.Sprintf("name = %q", name), fmt.Sprintf("vrid = %d", vrid), "interface = vyos_interface_dummy."+iface+".name",
			fmt.Sprintf(`addresses = { "192.0.2.%d/24" = {} }`, vrid), "lifecycle { create_before_destroy = true }")
	}
	groups := dummyConfig(iface, `addresses = ["192.0.2.1/24"]`) + group("tf-a", 77) + group("tf-b", 78)
	sync := func(lines ...string) string {
		return block("vrrp_sync_group", "test", append([]string{`name = "tf-test"`}, lines...)...)
	}
	b.testPaths([][]string{root, {"interfaces", "dummy", iface}},
		resource.TestStep{
			Config: b.config(groups, sync("members = [vyos_vrrp_group.tf-a.name, vyos_vrrp_group.tf-b.name]", `health_check_ping = "192.0.2.1"`, "health_check_interval = 30")),
			Check:  b.on(root, "vrrp sync-group tf-test member tf-a", "vrrp sync-group tf-test member tf-b", "vrrp sync-group tf-test health-check ping 192.0.2.1"),
		},
		b.importStep("vyos_vrrp_sync_group.test", "tf-test"),
		resource.TestStep{
			Config: b.config(groups, sync("members = [vyos_vrrp_group.tf-a.name]")),
			Check:  b.on(root, "!vrrp sync-group tf-test member tf-b", "!vrrp sync-group tf-test health-check ping"),
		},
		resource.TestStep{Config: b.config(groups, sync("members = [vyos_vrrp_group.tf-a.name, vyos_vrrp_group.tf-b.name]"))},
		resource.TestStep{ // VyOS rejects the removal of a member. create_before_destroy changes the sync group first.
			Config: b.config(dummyConfig(iface, `addresses = ["192.0.2.1/24"]`), group("tf-a", 77), sync("members = [vyos_vrrp_group.tf-a.name]")),
			Check:  b.on(root, "!vrrp group tf-b", "!vrrp sync-group tf-test member tf-b"),
		},
	)
}

// tuning has the steps for the simulated server and for the test router. The router must have "reboot-on-upgrade-failure 5".
func (b bench) tuning() {
	b.t.Helper()
	root := []string{"system"}
	const sysctl = "parameter net.ipv4.igmp_max_memberships value"
	b.testPaths([][]string{{"system", "sysctl"}, {"system", "conntrack"}, {"system", "option", "performance"}},
		resource.TestStep{Config: b.config(block("system_option", "test", "reboot_on_upgrade_failure = 10")), ExpectError: matches("import it with this ID: system option")},
		b.adopt(b.config(block("system_option", "test", "reboot_on_upgrade_failure = 10")), "vyos_system_option.test", "system option"),
		resource.TestStep{
			Config: b.config(
				block("system_option", "test", "reboot_on_upgrade_failure = 10", `keyboard_layout = "de"`, `performance_profiles = ["virtual-guest", "network-latency"]`,
					`time_format = "24-hour"`, `resource_limits_max_map_count = "auto"`, "reboot_on_panic = true"),
				block("system_sysctl", "test", `parameters = { "net.ipv4.igmp_max_memberships" = { value = "30" }, "net.ipv4.tcp_rmem" = { value = "4096 131072 6291456" } }`),
				block("system_conntrack", "test", "table_size = 300000", "modules_ftp = true", "tcp_half_open_connections = 1024", `log_level = "info"`,
					"log_event_new_tcp = true",
					`ignore_ipv4_rules = { 10 = { protocol = "udp", destination_port = "53", source_address = "192.0.2.0/24" } }`,
					`timeout_ipv4_rules = { 10 = { protocol_tcp_established = 3600, destination_address = "198.51.100.0/24" } }`)),
			Check: b.on(root, "option reboot-on-upgrade-failure 10", "option performance virtual-guest", "option performance network-latency", "option reboot-on-panic", "sysctl "+sysctl+" 30",
				"conntrack table-size 300000", "conntrack modules ftp", "conntrack log event new tcp", "conntrack ignore ipv4 rule 10 destination port 53",
				"conntrack timeout custom ipv4 rule 10 protocol tcp established 3600"),
		},
		b.importBy("vyos_system_sysctl.test", "system sysctl", "parameters.%"), b.importBy("vyos_system_conntrack.test", "system conntrack", "table_size"),
		resource.TestStep{
			Config: b.config(block("system_option", "test", "reboot_on_upgrade_failure = 5"),
				block("system_sysctl", "test", `parameters = { "net.ipv4.igmp_max_memberships" = { value = "20" } }`),
				block("system_conntrack", "test", "modules_sip = true")),
			Check: b.on(root, "option reboot-on-upgrade-failure 5", "!option performance", "!option keyboard-layout", "sysctl "+sysctl+" 20",
				"!sysctl parameter net.ipv4.tcp_rmem", "conntrack modules sip", "!conntrack modules ftp", "!conntrack table-size",
				"!conntrack ignore ipv4 rule 10", "!conntrack timeout custom ipv4 rule 10"),
		},
	)
}

func TestTuning(t *testing.T) {
	s, b := simulated(t)
	s.Set("system", "option", "reboot-on-upgrade-failure", "5")
	b.tuning()
}

func TestSystem(t *testing.T) {
	s, b := simulated(t)
	s.Set("system", "host-name", "vyos")
	s.Set("system", "login", "user", "vyos", "full-name", "x")
	b.system()
}

func TestLogin(t *testing.T) {
	s, b := simulated(t)
	s.Set("system", "login", "user", "vyos", "full-name", "x")
	b.login()
	if !s.Exists("system", "login", "user", "vyos", "full-name", "x") {
		t.Error("the provider removed a different user")
	}
}

func TestSystemServices(t *testing.T) {
	s, b := simulated(t)
	s.Set("service", "ntp", "server", "time1.vyos.net")
	s.Set("system", "syslog", "local", "facility", "all", "level", "info")
	b.systemServices()
}

func TestLists(t *testing.T) {
	_, b := simulated(t)
	b.lists()
}

func TestBFD(t *testing.T) {
	_, b := simulated(t)
	b.bfd()
}

func TestSyncGroup(t *testing.T) {
	_, b := simulated(t)
	b.syncGroup("dum0")
}

func TestPartialWithoutContent(t *testing.T) {
	s, b := simulated(t)
	s.Set("system", "login", "user", "vyos", "full-name", "x")
	b.testPaths(nil,
		resource.TestStep{Config: b.config(block("system_login", "test")), ExpectError: matches("The resource has no content")},
		resource.TestStep{Config: b.config(block("system_login", "test", "timeout = 600")), ResourceName: "vyos_system_login.test",
			ImportState: true, ImportStateId: "system login", ExpectError: matches("Cannot import non-existent remote object")},
	)
	if s.Count("/configure") != 0 {
		t.Error("the provider changed the router")
	}
}

// VyOS keeps an empty plaintext-password for the user of the installation. This must not cause a warning or prevent the destroy operation.
func TestInstallationUser(t *testing.T) {
	s, b := simulated(t)
	s.Set("system", "login", "user", "vyos", "authentication", "encrypted-password", "!")
	s.Set("system", "login", "user", "vyos", "authentication", "plaintext-password", "")
	config := b.config(block("system_login_user", "test", `name = "vyos"`, `encrypted_password = "!"`))
	b.testPaths([][]string{{"system", "login", "user", "vyos"}},
		b.adopt(config, "vyos_system_login_user.test", "vyos"), resource.TestStep{Config: config})
	if s.Count("/configure") != 1 {
		t.Error("only the destroy operation must change the router")
	}
}

func TestIgnoreRuleWithoutCondition(t *testing.T) {
	def := definition(t, "vyos_system_conntrack")
	schema := emptyState(t, def).Schema
	object := schema.Type().TerraformType(ctx).(tftypes.Object)
	mapType := object.AttributeTypes["ignore_ipv6_rules"].(tftypes.Map)
	ruleType := mapType.ElementType.(tftypes.Object)
	for name, want := range map[string]int{"description": 1, "source_address": 0} {
		rule := map[string]tftypes.Value{}
		for attribute, kind := range ruleType.AttributeTypes {
			rule[attribute] = tftypes.NewValue(kind, nil)
		}
		rule[name] = tftypes.NewValue(tftypes.String, "2001:db8::1")
		values := map[string]tftypes.Value{}
		for attribute, kind := range object.AttributeTypes {
			values[attribute] = tftypes.NewValue(kind, nil)
		}
		values["ignore_ipv6_rules"] = tftypes.NewValue(mapType, map[string]tftypes.Value{"10": tftypes.NewValue(ruleType, rule)})
		got := ignoresAll(ctx, tfsdk.Config{Raw: tftypes.NewValue(object, values), Schema: schema})
		if got.WarningsCount() != want || got.HasError() {
			t.Errorf("%s: got %v", name, got)
		}
	}
}

// VyOS sends nothing to a server without a facility, and only errors without a level. It gives no error for this.
func TestSyslogNeedsLevel(t *testing.T) {
	s, b := simulated(t)
	var steps []resource.TestStep
	for _, tt := range []struct{ line, message string }{
		{`remote = { "192.0.2.7" = {} }`, `attribute "facility" is required`},
		{`remote = { "192.0.2.7" = { facility = {} } }`, "at least 1"},
		{`remote = { "192.0.2.7" = { facility = { all = {} } } }`, `attribute "level" is required`},
		{`local_facility = { all = {} }`, `attribute "level" is required`},
	} {
		steps = append(steps, resource.TestStep{Config: b.config("resource \"vyos_system_syslog\" \"test\" {\n  " + tt.line + "\n}"), ExpectError: matches(tt.message)})
	}
	b.testPaths(nil, steps...)
	if n := len(s.Requests()); n != 0 {
		t.Errorf("the provider sent %d requests", n)
	}
}
