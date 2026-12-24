package schema

import "testing"

func TestCheck(t *testing.T) {
	either := Constraint{Patterns: []string{"^(?:none)$"}, Ranges: [][2]int64{{0, 255}}}
	host := Constraint{Validators: []Validator{{Name: "ip-host"}}}
	eui := Constraint{Validators: []Validator{{Name: "ipv6-eui64-prefix"}}}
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
		{eui, "2001:db8::/64", true},
		{eui, "2001:db8::/48", false},
		{ipv4, "192.0.2.1", true},
		{ipv4, "192.0.2.1/32", false},
		{ipv4, "2001:db8::1", false},
		{mac, "02:00:00:aa:BB:01", true},
		{mac, "02:00:00:aa:BB", false},
		{mac, "02-00-00-aa-BB-01", false},
	} {
		if got := tt.c.Check(tt.value); got != tt.want {
			t.Errorf("%v accepts %q: %v", tt.c, tt.value, got)
		}
	}
}
