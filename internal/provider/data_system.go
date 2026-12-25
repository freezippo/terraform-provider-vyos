package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/netip"
	"slices"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	datasourceschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/freezippo/terraform-provider-vyos/internal/engine"
)

type systemInfoModel struct {
	Timeout        types.String `tfsdk:"timeout"`
	HostName       types.String `tfsdk:"host_name"`
	Version        types.String `tfsdk:"version"`
	ReleaseTrain   types.String `tfsdk:"release_train"`
	Architecture   types.String `tfsdk:"architecture"`
	SystemType     types.String `tfsdk:"system_type"`
	HardwareVendor types.String `tfsdk:"hardware_vendor"`
	HardwareModel  types.String `tfsdk:"hardware_model"`
	SerialNumber   types.String `tfsdk:"serial_number"`
	HardwareUUID   types.String `tfsdk:"hardware_uuid"`
}

func newSystemInfoData() datasource.DataSource {
	return &dataSource[systemInfoModel]{
		name:        "vyos_system_info",
		description: "Reads the version, the host name and the hardware of the router.",
		attributes: map[string]datasourceschema.Attribute{
			"timeout": datasourceschema.StringAttribute{
				Optional: true, Validators: []validator.String{duration{}},
				Description: "Wait until the router answers, with this time limit, for example 5m. Without this attribute, the data source does not wait",
			},
			"host_name":       computedString("Host name"),
			"version":         computedString("VyOS version, for example 2026.03"),
			"release_train":   computedString("Name of the VyOS branch. The name of VyOS 1.5 is circinus"),
			"architecture":    computedString("Architecture, for example x86_64"),
			"system_type":     computedString("Physical or virtual system, for example KVM guest"),
			"hardware_vendor": computedString("Manufacturer of the hardware"),
			"hardware_model":  computedString("Model of the hardware"),
			"serial_number":   computedString("Serial number of the hardware. Many virtual machines have none, and the value is then null"),
			"hardware_uuid":   computedString("UUID of the hardware"),
		},
		read: func(ctx context.Context, e *engine.Engine, m *systemInfoModel) error {
			return waitFor(ctx, e, m.Timeout.ValueString() != "", m.Timeout, func(ctx context.Context) (string, error) {
				info, err := e.Client.Info(ctx)
				if err != nil {
					return "", err
				}
				text, err := e.Client.Show(ctx, []string{"version"})
				if err != nil {
					return "", err
				}
				m.HostName, m.Version = types.StringValue(info.HostName), types.StringValue(info.Version)
				lines := map[string]string{}
				for _, line := range strings.Split(text, "\n") {
					if name, value, ok := strings.Cut(line, ":"); ok {
						lines[name] = strings.TrimSpace(value)
					}
				}
				for name, field := range map[string]*types.String{
					"Release train": &m.ReleaseTrain, "Architecture": &m.Architecture, "System type": &m.SystemType,
					"Hardware vendor": &m.HardwareVendor, "Hardware model": &m.HardwareModel, "Hardware S/N": &m.SerialNumber, "Hardware UUID": &m.HardwareUUID,
				} {
					*field = optional(lines[name])
				}
				return "", nil
			})
		},
	}
}

// optional gives null for an empty text.
func optional(text string) types.String {
	if text == "" {
		return types.StringNull()
	}
	return types.StringValue(text)
}

type interfacesModel struct {
	WaitForAddress []string                  `tfsdk:"wait_for_address"`
	Timeout        types.String              `tfsdk:"timeout"`
	Interfaces     map[string]interfaceModel `tfsdk:"interfaces"`
}

type interfaceModel struct {
	Description        types.String `tfsdk:"description"`
	Enabled            bool         `tfsdk:"enabled"`
	LinkUp             bool         `tfsdk:"link_up"`
	MAC                types.String `tfsdk:"mac"`
	MTU                int64        `tfsdk:"mtu"`
	Master             types.String `tfsdk:"master"`
	Addresses          []string     `tfsdk:"addresses"`
	LinkLocalAddresses []string     `tfsdk:"link_local_addresses"`
}

func newInterfacesData() datasource.DataSource {
	return &dataSource[interfacesModel]{
		name:        "vyos_interfaces",
		description: "Reads the current state of all interfaces, also the addresses from DHCP and PPPoE.",
		attributes: map[string]datasourceschema.Attribute{
			"wait_for_address": datasourceschema.SetAttribute{
				Optional: true, ElementType: types.StringType,
				Description: `Names of interfaces, for example ["eth0"]. The data source waits until each of them has an address that is not link-local`,
				Validators:  []validator.Set{setvalidator.SizeAtLeast(1), setvalidator.ValueStringsAre(plainText{})},
			},
			"timeout": timeoutAttribute("wait_for_address"),
			"interfaces": computedMap("State of the interfaces. The map key is the name, for example eth0. A VLAN has the name eth0.10", map[string]datasourceschema.Attribute{
				"description":          computedString("Description from the configuration"),
				"enabled":              computedBool("The configuration does not disable the interface"),
				"link_up":              computedBool("The interface is enabled and has a connection"),
				"mac":                  computedString("MAC address. Null for an interface without one, for example a tunnel"),
				"mtu":                  computedInt("MTU"),
				"master":               computedString("Name of the bridge, the bond or the VRF that contains the interface"),
				"addresses":            computedStrings("Addresses with the prefix length, for example 192.0.2.1/24. The IPv4 addresses are first"),
				"link_local_addresses": computedStrings("IPv6 link-local addresses with the prefix length"),
			}),
		},
		read: func(ctx context.Context, e *engine.Engine, m *interfacesModel) error {
			return waitFor(ctx, e, len(m.WaitForAddress) > 0, m.Timeout, func(ctx context.Context) (string, error) {
				text, err := e.Client.Show(ctx, []string{"interfaces", "kernel", "json"})
				if err != nil {
					return "", err
				}
				if m.Interfaces, err = parseInterfaces(text); err != nil {
					return "", err
				}
				var missing []string
				for _, name := range m.WaitForAddress {
					if len(m.Interfaces[name].Addresses) == 0 {
						missing = append(missing, name)
					}
				}
				if len(missing) > 0 {
					slices.Sort(missing)
					return "no address on " + strings.Join(missing, ", "), nil
				}
				return "", nil
			})
		},
	}
}

func parseInterfaces(text string) (map[string]interfaceModel, error) {
	var data []struct {
		Name      string   `json:"ifname"`
		Alias     string   `json:"ifalias"`
		Flags     []string `json:"flags"`
		LinkType  string   `json:"link_type"`
		Address   string   `json:"address"`
		MTU       int64    `json:"mtu"`
		Master    string   `json:"master"`
		Addresses []struct {
			Family string `json:"family"`
			Local  string `json:"local"`
			Length int    `json:"prefixlen"`
			Scope  string `json:"scope"`
		} `json:"addr_info"`
	}
	if err := parseJSON(text, &data); err != nil {
		return nil, err
	}
	result := map[string]interfaceModel{}
	for _, i := range data {
		enabled := slices.Contains(i.Flags, "UP")
		out := interfaceModel{
			Description: optional(i.Alias), Enabled: enabled, LinkUp: enabled && slices.Contains(i.Flags, "LOWER_UP"),
			MTU: i.MTU, Master: optional(i.Master), Addresses: []string{}, LinkLocalAddresses: []string{},
		}
		if i.LinkType == "ether" {
			out.MAC = optional(i.Address)
		}
		for _, a := range i.Addresses {
			ip, err := netip.ParseAddr(a.Local)
			if err != nil {
				return nil, fmt.Errorf("%w: the address %q", errFormat, a.Local)
			}
			address := fmt.Sprintf("%s/%d", a.Local, a.Length)
			if ip.Is6() && ip.IsLinkLocalUnicast() {
				out.LinkLocalAddresses = append(out.LinkLocalAddresses, address)
			} else {
				out.Addresses = append(out.Addresses, address)
			}
		}
		result[i.Name] = out
	}
	return result, nil
}

// parseJSON ignores the fields that the provider does not know, because new VyOS versions add fields.
func parseJSON(text string, to any) error {
	if err := json.Unmarshal([]byte(text), to); err != nil {
		return fmt.Errorf("%w: %w", errFormat, err)
	}
	return nil
}
