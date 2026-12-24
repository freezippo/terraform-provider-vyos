package provider

import (
	"fmt"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// staticRoute has the steps for the simulated server and for the test router. The family is "" or "6".
func (b bench) staticRoute(family, prefix, first, second, source string) {
	b.t.Helper()
	base := []string{"protocols", "static", "route" + family, prefix}
	address := "vyos_static_route" + family + ".test"
	config := func(lines ...string) string {
		return b.config(fmt.Sprintf("resource \"vyos_static_route%s\" \"test\" {\n  prefix = %q\n  %s\n}\n", family, prefix, strings.Join(lines, "\n  ")))
	}
	step := func(config string, paths ...string) resource.TestStep {
		return resource.TestStep{Config: config, Check: b.on(base, paths...)}
	}
	importStep := b.importStep(address, prefix)
	importStep.ImportStateVerifyIdentifierAttribute = "prefix"
	last := config("blackhole = {}", `description = "test route"`)
	b.testPaths([][]string{base},
		step(config(fmt.Sprintf(`next_hop = { %q = { distance = 10 }, %q = { disable = true, bfd = {} } }`, first, second)),
			"next-hop "+first+" distance 10", "next-hop "+second+" disable", "next-hop "+second+" bfd"),
		importStep,
		step(config(fmt.Sprintf(`next_hop = { %q = { distance = 20, bfd = { multi_hop_source_address = %q } } }`, first, source)),
			"next-hop "+first+" distance 20", "next-hop "+first+" bfd multi-hop source-address "+source, "!next-hop "+second),
		step(config("blackhole = { distance = 200 }"), "blackhole distance 200", "!next-hop"),
		step(last, "blackhole", "!blackhole distance", "description"),
		importStep,
		resource.TestStep{
			PreConfig: func() { b.router.Set(append(base, "blackhole", "distance", "7")...) },
			Config:    last, PlanOnly: true, ExpectNonEmptyPlan: true,
		},
		step(last, "blackhole", "!blackhole distance"),
		step(config("reject = {}"), "reject", "!blackhole"),
	)
}

func TestStaticRoute(t *testing.T) {
	_, b := simulated(t)
	b.staticRoute("", "198.51.100.0/24", "192.0.2.1", "192.0.2.2", "192.0.2.3")
}

func TestStaticRoute6(t *testing.T) {
	_, b := simulated(t)
	b.staticRoute("6", "2001:db8:100::/48", "2001:db8::1", "2001:db8::2", "2001:db8::3")
}

func TestStaticRouteErrors(t *testing.T) {
	s, b := simulated(t)
	config := func(prefix, line string) string {
		return b.config(fmt.Sprintf("resource \"vyos_static_route\" \"test\" {\n  prefix = %q\n  %s\n}\n", prefix, line))
	}
	b.testPaths(nil,
		resource.TestStep{Config: config("198.51.100.1", "blackhole = {}"), ExpectError: matches("the VyOS format ipv4-prefix")},
		resource.TestStep{Config: config("198.51.100.0/24", `next_hop = { "2001:db8::1" = {} }`), ExpectError: matches("the VyOS format ipv4-address")},
		resource.TestStep{Config: config("198.51.100.0/24", `blackhole = { distance = 256 }`), ExpectError: matches("255")},
	)
	if s.Count("/configure") != 0 {
		t.Error("the provider changed the router")
	}
}
