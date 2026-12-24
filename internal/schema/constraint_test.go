package schema

import "testing"

func TestCheck(t *testing.T) {
	either := Constraint{Patterns: []string{"^(?:none)$"}, Ranges: [][2]int64{{0, 255}}}
	host := Constraint{Validators: []Validator{{Name: "ip-host"}}}
	eui := Constraint{Validators: []Validator{{Name: "ipv6-eui64-prefix"}}}
	vrf := Constraint{Validators: []Validator{{Name: "vrf-name"}}}
	prefix4 := Constraint{Validators: []Validator{{Name: "ipv4-prefix"}}}
	address := Constraint{Validators: []Validator{{Name: "ip-address"}}}
	prefix := Constraint{Validators: []Validator{{Name: "ip-prefix"}}}
	fqdn := Constraint{Validators: []Validator{{Name: "fqdn"}}}
	ipv6 := Constraint{Validators: []Validator{{Name: "ipv6-address"}}}
	prefix6 := Constraint{Validators: []Validator{{Name: "ipv6-prefix"}}}
	ipv4 := Constraint{Validators: []Validator{{Name: "ipv4-address"}}}
	mac := Constraint{Validators: []Validator{{Name: "mac-address"}}}
	for _, tt := range []struct {
		c     Constraint
		value string
		want  bool
	}{
		{Constraint{}, "all", true},
		{either, "none", true},
		{either, "0", true},
		{either, "255", true},
		{either, "256", false},
		{either, "nonesuch", false},
		{host, "192.0.2.1/24", true},
		{host, "192.0.2.1", true},
		{host, "2001:db8::1/64", true},
		{host, "192.0.2.300/24", false},
		{host, "dhcp", false},
		{host, "192.0.2.0/24", false},
		{host, "192.0.2.255/24", false},
		{host, "192.0.2.255/23", true},
		{host, "192.0.2.0/30", false},
		{host, "192.0.2.0/31", true},
		{host, "192.0.2.0/32", true},
		{host, "0.0.0.0/0", false},
		{host, "2001:db8::/64", true},
		{vrf, "blue", true},
		{vrf, "local-vrf", true},
		{vrf, "Eth0", true},
		{vrf, "vtun1", true},
		{vrf, "lo", false},
		{vrf, "branch", false},
		{vrf, "eth0", false},
		{vrf, "1abc", false},
		{vrf, "sixteen-letters-", false},
		{eui, "2001:db8::/64", true},
		{eui, "2001:db8::/48", false},
		{ipv4, "192.0.2.1", true},
		{ipv4, "192.0.2.1/32", false},
		{ipv4, "2001:db8::1", false},
		{prefix4, "192.0.2.0/24", true},
		{prefix4, "192.0.2.0", false},
		{prefix4, "2001:db8::/32", false},
		{address, "2001:db8::1", true},
		{address, "192.0.2.1", true},
		{address, "192.0.2.1/32", false},
		{prefix, "2001:db8::/32", true},
		{prefix, "192.0.2.0/24", true},
		{prefix, "192.0.2.0", false},
		{fqdn, "r1.example.com", true},
		{fqdn, "-r1", false},
		{fqdn, "my_domain.local", true},
		{ipv6, "2001:db8::1", true},
		{ipv6, "192.0.2.1", false},
		{prefix6, "2001:db8::/32", true},
		{prefix6, "192.0.2.0/24", false},
		{mac, "02:00:00:aa:BB:01", true},
		{mac, "02:00:00:aa:BB", false},
		{mac, "02-00-00-aa-BB-01", false},
	} {
		if got := tt.c.Check(tt.value); got != tt.want {
			t.Errorf("%v accepts %q: %v", tt.c, tt.value, got)
		}
	}
}
