package schema

import (
	"encoding/binary"
	"math"
	"net/netip"
	"regexp"
	"strconv"
	"strings"
	"sync"
)

// Constraint accepts a value if one item accepts it. An empty Constraint accepts all values.
type Constraint struct {
	Patterns   []string    `json:"patterns,omitempty"`
	Ranges     [][2]int64  `json:"ranges,omitempty"`
	Validators []Validator `json:"validators,omitempty"`
	Message    string      `json:"message,omitempty"`
}

// Validator is a VyOS validator program.
type Validator struct {
	Name     string `json:"name"`
	Argument string `json:"argument,omitempty"`
}

// These functions replace the VyOS validator programs. A function must accept each value
// that VyOS accepts. If it accepts too much, VyOS rejects the value during the commit.
var validators = map[string]func(string) bool{
	"ip-host": func(s string) bool {
		if _, err := netip.ParseAddr(s); err == nil {
			return true
		}
		p, err := netip.ParsePrefix(s)
		return err == nil && !isNetworkOrBroadcast(p)
	},
	"ipv6-eui64-prefix": func(s string) bool {
		p, err := netip.ParsePrefix(s)
		return err == nil && p.Addr().Is6() && p.Bits() == 64
	},
	"ipv4-address": func(s string) bool {
		a, err := netip.ParseAddr(s)
		return err == nil && a.Is4()
	},
	"ipv4-prefix": func(s string) bool {
		p, err := netip.ParsePrefix(s)
		return err == nil && p.Addr().Is4()
	},
	"ipv6-address": func(s string) bool {
		a, err := netip.ParseAddr(s)
		return err == nil && a.Is6()
	},
	"ipv6-prefix": func(s string) bool {
		p, err := netip.ParsePrefix(s)
		return err == nil && p.Addr().Is6()
	},
	"ip-address": func(s string) bool {
		_, err := netip.ParseAddr(s)
		return err == nil
	},
	"ip-prefix": func(s string) bool {
		_, err := netip.ParsePrefix(s)
		return err == nil
	},
	// The VyOS messages permit an underscore, but the validator in the public source does not.
	"fqdn":        regexp.MustCompile(`^[A-Za-z0-9_][-.A-Za-z0-9_]*$`).MatchString,
	"mac-address": regexp.MustCompile(`^([0-9A-Fa-f]{2}:){5}[0-9A-Fa-f]{2}$`).MatchString,
	"vrf-name": func(s string) bool {
		return len(s) >= 1 && len(s) <= 15 && s != "lo" && !interfacePrefix.MatchString(s)
	},
}

// VyOS rejects a VRF name that starts with one of these texts, for example "branch".
// The VyOS list also contains vtun, but a mistake in its pattern makes this item ineffective.
var interfacePrefix = regexp.MustCompile(`^(bond|br|dum|eth|lan|eno|ens|enp|enx|gnv|ipoe|l2tp|ppp|peth|tun|vti|vxlan|wg|wlan|wwan|[0-9])`)

// isNetworkOrBroadcast tells if an IPv4 host cannot use the address. VyOS accepts all IPv6 addresses,
// and all IPv4 addresses with the prefix length 31 or 32.
func isNetworkOrBroadcast(p netip.Prefix) bool {
	if !p.Addr().Is4() || p.Bits() >= 31 {
		return false
	}
	b := p.Addr().As4()
	address, host := binary.BigEndian.Uint32(b[:]), uint32(math.MaxUint32)>>p.Bits()
	return address&host == 0 || address&host == host
}

// Supported tells if there is a Go function for the validator.
func Supported(v Validator) bool {
	return validators[v.Name] != nil && v.Argument == ""
}

// Empty tells if the constraint accepts all values.
func (c Constraint) Empty() bool {
	return len(c.Patterns)+len(c.Ranges)+len(c.Validators) == 0
}

// Check tells if the constraint accepts the value.
func (c Constraint) Check(value string) bool {
	if c.Empty() {
		return true
	}
	for _, p := range c.Patterns {
		if compile(p).MatchString(value) {
			return true
		}
	}
	if n, err := strconv.ParseInt(value, 10, 64); err == nil {
		for _, r := range c.Ranges {
			if r[0] <= n && n <= r[1] {
				return true
			}
		}
	}
	for _, v := range c.Validators {
		if f := validators[v.Name]; f == nil || f(value) {
			return true
		}
	}
	return false
}

// Text describes the constraint to the user.
func (c Constraint) Text() string {
	if c.Message != "" {
		return c.Message
	}
	var items []string
	for _, p := range c.Patterns {
		items = append(items, "the pattern "+p)
	}
	for _, r := range c.Ranges {
		items = append(items, "the range "+strconv.FormatInt(r[0], 10)+" to "+strconv.FormatInt(r[1], 10))
	}
	for _, v := range c.Validators {
		items = append(items, "the VyOS format "+v.Name)
	}
	return "The value must agree with " + strings.Join(items, " or ")
}

var compiled sync.Map

// compile keeps the result, because the provider examines the same pattern many times.
// The generator made sure that each pattern compiles.
func compile(pattern string) *regexp.Regexp {
	if re, ok := compiled.Load(pattern); ok {
		return re.(*regexp.Regexp)
	}
	re := regexp.MustCompile(pattern)
	compiled.Store(pattern, re)
	return re
}
