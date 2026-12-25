package provider

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	datasourceschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/freezippo/terraform-provider-vyos/internal/engine"
)

type ipsecStatusModel struct {
	WaitForUp []string             `tfsdk:"wait_for_up"`
	Timeout   types.String         `tfsdk:"timeout"`
	Peers     map[string]ipsecPeer `tfsdk:"peers"`
}

type ipsecPeer struct {
	Up              bool                   `tfsdk:"up"`
	IKEState        string                 `tfsdk:"ike_state"`
	IKEVersion      string                 `tfsdk:"ike_version"`
	IKEProposal     types.String           `tfsdk:"ike_proposal"`
	RemoteAddresses []string               `tfsdk:"remote_addresses"`
	LocalID         types.String           `tfsdk:"local_id"`
	RemoteID        types.String           `tfsdk:"remote_id"`
	Tunnels         map[string]ipsecTunnel `tfsdk:"tunnels"`
}

type ipsecTunnel struct {
	State          string       `tfsdk:"state"`
	Proposal       types.String `tfsdk:"proposal"`
	LocalPrefixes  []string     `tfsdk:"local_prefixes"`
	RemotePrefixes []string     `tfsdk:"remote_prefixes"`
}

func newIPsecStatusData() datasource.DataSource {
	return &dataSource[ipsecStatusModel]{
		name:        "vyos_ipsec_status",
		description: "Reads the state of the IPsec connections.",
		attributes: map[string]datasourceschema.Attribute{
			"wait_for_up": datasourceschema.SetAttribute{
				Optional: true, ElementType: types.StringType,
				Description: `Names of peers, for example ["site-b"]. The data source waits until IKE and all tunnels of each peer are up`,
				Validators:  []validator.Set{setvalidator.SizeAtLeast(1), setvalidator.ValueStringsAre(plainText{})},
			},
			"timeout": timeoutAttribute("wait_for_up"),
			"peers": computedMap("State of all configured peers, also of the peers that are down. The map key is the name of the peer", map[string]datasourceschema.Attribute{
				"up":               computedBool("IKE and all tunnels of the peer are up"),
				"ike_state":        computedString("State of the IKE connection: up or down"),
				"ike_version":      computedString("Version of IKE, for example IKEv2"),
				"ike_proposal":     computedString("Encryption, key size, hash and DH group of the IKE connection, for example AES_GCM/256/None/ECP_256. Null if IKE is down"),
				"remote_addresses": computedStrings("Addresses of the peer"),
				"local_id":         computedString("ID of this router"),
				"remote_id":        computedString("ID of the peer"),
				"tunnels": computedMap("State of the tunnels. The map key is vti for a route-based VPN, or tunnel- and the number, for example tunnel-0", map[string]datasourceschema.Attribute{
					"state":           computedString("State of the IPsec connection: up or down"),
					"proposal":        computedString("Encryption, key size, hash and DH group of the tunnel. Null if the tunnel is down"),
					"local_prefixes":  computedStrings("Networks on this side. A route-based VPN has 0.0.0.0/0 and ::/0"),
					"remote_prefixes": computedStrings("Networks on the side of the peer"),
				}),
			}),
		},
		read: func(ctx context.Context, e *engine.Engine, m *ipsecStatusModel) error {
			return waitFor(ctx, e, len(m.WaitForUp) > 0, m.Timeout, func(ctx context.Context) (string, error) {
				text, err := e.Client.Show(ctx, []string{"vpn", "ipsec", "connections"})
				if err != nil {
					return "", err
				}
				if m.Peers, err = parseIPsec(text); err != nil {
					return "", err
				}
				var missing []string
				for _, name := range m.WaitForUp {
					peer, ok := m.Peers[name]
					switch {
					case !ok:
						missing = append(missing, name+" does not exist")
					case peer.IKEState != "up":
						missing = append(missing, name+" has no IKE connection")
					case !peer.Up:
						missing = append(missing, name+" has a tunnel that is down")
					}
				}
				slices.Sort(missing)
				if len(missing) > 0 {
					return "IPsec peers: " + strings.Join(missing, ", "), nil
				}
				return "", nil
			})
		},
	}
}

// parseIPsec reads the table of "show vpn ipsec connections". A line of a peer comes before the lines of its tunnels.
// A tunnel with many prefixes uses more lines, and only the columns of the prefixes contain a text.
func parseIPsec(text string) (map[string]ipsecPeer, error) {
	rows, err := parseTable(text, "Connection", "State", "Type", "Remote address", "Local TS", "Remote TS", "Local id", "Remote id", "Proposal")
	if err != nil {
		return nil, err
	}
	result := map[string]ipsecPeer{}
	var peerName, tunnelName string
	for _, row := range rows {
		name, state := row["Connection"], row["State"]
		if name != "" && state == "" {
			state = "down" // VyOS 1.5 writes no state for a tunnel without a security association
		}
		if name != "" && state != "up" && state != "down" {
			return nil, fmt.Errorf("%w: the state %q", errFormat, state)
		}
		proposal := optional(strings.TrimPrefix(row["Proposal"], "-"))
		switch {
		case name != "" && strings.HasPrefix(row["Type"], "IKE"):
			peerName, tunnelName = name, ""
			result[name] = ipsecPeer{
				Up: state == "up", IKEState: state, IKEVersion: row["Type"], IKEProposal: proposal,
				RemoteAddresses: strings.Split(row["Remote address"], ","),
				LocalID:         optional(row["Local id"]), RemoteID: optional(row["Remote id"]), Tunnels: map[string]ipsecTunnel{},
			}
		case name != "" && row["Type"] == "IPsec" && strings.HasPrefix(name, peerName+"-") && peerName != "":
			tunnelName = strings.TrimPrefix(name, peerName+"-")
			peer := result[peerName]
			peer.Up = peer.Up && state == "up"
			peer.Tunnels[tunnelName] = ipsecTunnel{State: state, Proposal: proposal, LocalPrefixes: []string{}, RemotePrefixes: []string{}}
			result[peerName] = peer
		case name != "" || tunnelName == "":
			return nil, fmt.Errorf("%w: the line of %q", errFormat, name)
		}
		if tunnelName != "" {
			tunnel := result[peerName].Tunnels[tunnelName]
			if s := row["Local TS"]; s != "" {
				tunnel.LocalPrefixes = append(tunnel.LocalPrefixes, s)
			}
			if s := row["Remote TS"]; s != "" {
				tunnel.RemotePrefixes = append(tunnel.RemotePrefixes, s)
			}
			result[peerName].Tunnels[tunnelName] = tunnel
		}
	}
	return result, nil
}

// parseTable reads a table of VyOS. The line below the titles has a group of "-" for each column, and gives its width.
func parseTable(text string, columns ...string) ([]map[string]string, error) {
	lines := strings.Split(text, "\n")
	border := slices.IndexFunc(lines, func(l string) bool {
		return strings.HasPrefix(l, "--") && strings.Trim(l, "- ") == ""
	})
	if border < 1 {
		return nil, errFormat
	}
	cells := func(line string) []string {
		var result []string
		characters, start := []rune(line), 0
		for _, group := range strings.Fields(lines[border]) {
			from, to := min(start, len(characters)), min(start+len(group), len(characters))
			result = append(result, strings.TrimSpace(string(characters[from:to])))
			start += len(group) + 2
		}
		return result
	}
	titles := cells(lines[border-1])
	for _, name := range columns {
		if !slices.Contains(titles, name) {
			return nil, fmt.Errorf("%w: there is no column %q", errFormat, name)
		}
	}
	var rows []map[string]string
	for _, line := range lines[border+1:] {
		if strings.TrimSpace(line) == "" {
			continue
		}
		row := map[string]string{}
		for i, value := range cells(line) {
			row[titles[i]] = value
		}
		rows = append(rows, row)
	}
	return rows, nil
}
