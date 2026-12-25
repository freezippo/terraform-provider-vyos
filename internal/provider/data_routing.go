package provider

import (
	"context"
	"net/netip"
	"slices"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	datasourceschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/freezippo/terraform-provider-vyos/internal/engine"
)

const established = "Established"

type bgpNeighborsModel struct {
	VRF                types.String           `tfsdk:"vrf"`
	WaitForEstablished []string               `tfsdk:"wait_for_established"`
	Timeout            types.String           `tfsdk:"timeout"`
	Neighbors          map[string]bgpNeighbor `tfsdk:"neighbors"`
}

type bgpNeighbor struct {
	Description     types.String         `tfsdk:"description"`
	State           string               `tfsdk:"state"`
	Established     bool                 `tfsdk:"established"`
	RemoteAS        int64                `tfsdk:"remote_as"`
	LocalAS         int64                `tfsdk:"local_as"`
	RemoteRouterID  string               `tfsdk:"remote_router_id"`
	AddressFamilies map[string]bgpFamily `tfsdk:"address_families"`
}

type bgpFamily struct {
	Accepted int64 `tfsdk:"accepted_prefixes"`
	Sent     int64 `tfsdk:"sent_prefixes"`
}

func vrfAttribute() datasourceschema.StringAttribute {
	return datasourceschema.StringAttribute{
		Optional: true, Validators: []validator.String{plainText{}},
		Description: "Name of the VRF. Without this attribute, the data source reads the default VRF",
	}
}

func newBGPNeighborsData() datasource.DataSource {
	return &dataSource[bgpNeighborsModel]{
		name:        "vyos_bgp_neighbors",
		description: "Reads the state of the BGP sessions.",
		attributes: map[string]datasourceschema.Attribute{
			"vrf": vrfAttribute(),
			"wait_for_established": datasourceschema.SetAttribute{
				Optional: true, ElementType: types.StringType,
				Description: `Neighbors, for example ["192.0.2.1"]. The data source waits until the session with each of them is established`,
				Validators:  []validator.Set{setvalidator.SizeAtLeast(1), setvalidator.ValueStringsAre(plainText{})},
			},
			"timeout": timeoutAttribute("wait_for_established"),
			"neighbors": computedMap("State of the neighbors. The map key is the address, or the interface of an unnumbered session. The map is empty if BGP is not configured", map[string]datasourceschema.Attribute{
				"description":      computedString("Description from the configuration"),
				"state":            computedString("State of the session: Idle, Connect, Active, OpenSent, OpenConfirm or Established"),
				"established":      computedBool("The state is Established"),
				"remote_as":        computedInt("AS number of the neighbor. The value can be 0 before the first session if the configuration has no number, for example external"),
				"local_as":         computedInt("AS number of this router for the session"),
				"remote_router_id": computedString("Router ID of the neighbor. The value is 0.0.0.0 before the first session"),
				"address_families": computedMap("Prefixes of each address family. The map key is the name from FRR, for example ipv4Unicast or ipv6Unicast", map[string]datasourceschema.Attribute{
					"accepted_prefixes": computedInt("Number of the prefixes that the router accepted from the neighbor"),
					"sent_prefixes":     computedInt("Number of the prefixes that the router sent to the neighbor"),
				}),
			}),
		},
		read: func(ctx context.Context, e *engine.Engine, m *bgpNeighborsModel) error {
			path := []string{"bgp"}
			if name := m.VRF.ValueString(); name != "" {
				path = append(path, "vrf", name)
			}
			path = append(path, "neighbors", "json")
			return waitFor(ctx, e, len(m.WaitForEstablished) > 0, m.Timeout, func(ctx context.Context) (string, error) {
				text, err := e.Client.Show(ctx, path)
				if err != nil {
					return "", err
				}
				if m.Neighbors, err = parseBGP(text); err != nil {
					return "", err
				}
				var missing []string
				for _, name := range m.WaitForEstablished {
					if n, ok := m.Neighbors[name]; !ok {
						missing = append(missing, name+" does not exist")
					} else if !n.Established {
						missing = append(missing, name+" is "+n.State)
					}
				}
				slices.Sort(missing)
				if len(missing) > 0 {
					return "BGP neighbors: " + strings.Join(missing, ", "), nil
				}
				return "", nil
			})
		},
	}
}

func parseBGP(text string) (map[string]bgpNeighbor, error) {
	var data map[string]struct {
		Description    string `json:"nbrDesc"`
		State          string `json:"bgpState"`
		RemoteAS       int64  `json:"remoteAs"`
		LocalAS        int64  `json:"localAs"`
		RemoteRouterID string `json:"remoteRouterId"`
		Families       map[string]struct {
			Accepted int64 `json:"acceptedPrefixCounter"`
			Sent     int64 `json:"sentPrefixCounter"`
		} `json:"addressFamilyInfo"`
	}
	if err := parseJSON(text, &data); err != nil {
		return nil, err
	}
	result := map[string]bgpNeighbor{}
	for name, n := range data {
		if n.State == "" {
			return nil, errFormat
		}
		out := bgpNeighbor{
			Description: optional(n.Description), State: n.State, Established: n.State == established,
			RemoteAS: n.RemoteAS, LocalAS: n.LocalAS, RemoteRouterID: n.RemoteRouterID, AddressFamilies: map[string]bgpFamily{},
		}
		for family, f := range n.Families {
			out.AddressFamilies[family] = bgpFamily{Accepted: f.Accepted, Sent: f.Sent}
		}
		result[name] = out
	}
	return result, nil
}

type routesModel struct {
	VRF    types.String `tfsdk:"vrf"`
	Family types.String `tfsdk:"family"`
	Prefix types.String `tfsdk:"prefix"`
	Routes []route      `tfsdk:"routes"`
}

type route struct {
	Prefix    string    `tfsdk:"prefix"`
	Protocol  string    `tfsdk:"protocol"`
	Selected  bool      `tfsdk:"selected"`
	Installed bool      `tfsdk:"installed"`
	Distance  int64     `tfsdk:"distance"`
	Metric    int64     `tfsdk:"metric"`
	NextHops  []nextHop `tfsdk:"next_hops"`
}

type nextHop struct {
	Address   types.String `tfsdk:"address"`
	Interface types.String `tfsdk:"interface"`
	Active    bool         `tfsdk:"active"`
	Blackhole bool         `tfsdk:"blackhole"`
}

func newRoutesData() datasource.DataSource {
	return &dataSource[routesModel]{
		name:        "vyos_routes",
		description: "Reads the routing table.",
		attributes: map[string]datasourceschema.Attribute{
			"vrf": vrfAttribute(),
			"family": datasourceschema.StringAttribute{
				Optional: true, Validators: []validator.String{stringvalidator.OneOf("ipv4", "ipv6")},
				Description: "Address family: ipv4 or ipv6. Default: the family of prefix, or ipv4",
			},
			"prefix": datasourceschema.StringAttribute{
				Optional: true, Validators: []validator.String{network{}},
				Description: "Give only the routes to exactly this network, for example 10.0.0.0/16",
			},
			"routes": datasourceschema.ListNestedAttribute{
				Computed:    true,
				Description: "Routes in the sequence of the prefixes. One prefix can have many routes, for example from BGP and a static route. The router uses the route with selected = true",
				NestedObject: datasourceschema.NestedAttributeObject{Attributes: map[string]datasourceschema.Attribute{
					"prefix":    computedString("Network"),
					"protocol":  computedString("Source of the route, for example connected, static, bgp or ospf"),
					"selected":  computedBool("The route is the best route to the network"),
					"installed": computedBool("The kernel uses the route"),
					"distance":  computedInt("Administrative distance"),
					"metric":    computedInt("Metric"),
					"next_hops": datasourceschema.ListNestedAttribute{
						Computed:    true,
						Description: "Next hops. A route with ECMP has more than one",
						NestedObject: datasourceschema.NestedAttributeObject{Attributes: map[string]datasourceschema.Attribute{
							"address":   computedString("Address of the next hop. Null for a route through an interface"),
							"interface": computedString("Interface of the next hop"),
							"active":    computedBool("The next hop is available"),
							"blackhole": computedBool("The router drops the traffic"),
						}},
					},
				}},
			},
		},
		read: func(ctx context.Context, e *engine.Engine, m *routesModel) error {
			command := "ip"
			if m.Family.ValueString() == "ipv6" || m.Family.ValueString() == "" && strings.Contains(m.Prefix.ValueString(), ":") {
				command = "ipv6"
			}
			path := []string{command, "route"}
			if name := m.VRF.ValueString(); name != "" {
				path = append(path, "vrf", name)
			}
			text, err := e.Client.Show(ctx, append(path, "json"))
			if err != nil {
				return err
			}
			m.Routes, err = parseRoutes(text, m.Prefix.ValueString())
			return err
		},
	}
}

// parseRoutes gives the routes to one network, or all routes if only is empty.
func parseRoutes(text, only string) ([]route, error) {
	var data map[string][]struct {
		Protocol  string `json:"protocol"`
		Selected  bool   `json:"selected"`
		Installed bool   `json:"installed"`
		Distance  int64  `json:"distance"`
		Metric    int64  `json:"metric"`
		NextHops  []struct {
			Address   string `json:"ip"`
			Interface string `json:"interfaceName"`
			Active    bool   `json:"active"`
			Blackhole bool   `json:"blackhole"`
		} `json:"nexthops"`
	}
	if err := parseJSON(text, &data); err != nil {
		return nil, err
	}
	var prefixes []netip.Prefix
	for name := range data {
		p, err := netip.ParsePrefix(name)
		if err != nil {
			return nil, errFormat
		}
		if only == "" || netip.MustParsePrefix(only) == p {
			prefixes = append(prefixes, p)
		}
	}
	slices.SortFunc(prefixes, func(a, b netip.Prefix) int {
		if c := a.Addr().Compare(b.Addr()); c != 0 {
			return c
		}
		return a.Bits() - b.Bits()
	})
	result := []route{}
	for _, p := range prefixes {
		for _, r := range data[p.String()] {
			out := route{
				Prefix: p.String(), Protocol: r.Protocol, Selected: r.Selected, Installed: r.Installed,
				Distance: r.Distance, Metric: r.Metric, NextHops: []nextHop{},
			}
			for _, n := range r.NextHops {
				out.NextHops = append(out.NextHops, nextHop{
					Address: optional(n.Address), Interface: optional(n.Interface), Active: n.Active, Blackhole: n.Blackhole,
				})
			}
			result = append(result, out)
		}
	}
	return result, nil
}

type network struct{}

const networkRule = "The value must be a network without host bits, for example 10.0.0.0/16"

func (network) Description(context.Context) string         { return networkRule }
func (network) MarkdownDescription(context.Context) string { return networkRule }

func (network) ValidateString(_ context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if p, err := netip.ParsePrefix(req.ConfigValue.ValueString()); err != nil || p.Masked() != p {
		resp.Diagnostics.AddAttributeError(req.Path, "Incorrect value", networkRule+".")
	}
}
