package provider

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/binary"
	"math/big"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// vrf has the steps for the simulated server and for the test router.
func (b bench) vrf(iface string) {
	b.t.Helper()
	root := []string{"vrf", "name", "tf-red"}
	vrf := func(lines ...string) string {
		return block("vrf", "test", append([]string{`name = "tf-red"`, "table = 1900"}, lines...)...)
	}
	dummy := dummyConfig(iface, `addresses = ["192.0.2.1/24"]`, "vrf = vyos_vrf.test.name")
	route := func(lines ...string) string {
		return block("vrf_static_route", "test", append([]string{"vrf = vyos_vrf.test.name", `prefix = "198.51.100.0/24"`}, lines...)...)
	}
	other := block("config", "test", `path = ["vrf", "name", vyos_vrf.test.name, "protocols", "ospf"]`, `config = jsonencode({ area = { "0" = { network = "192.0.2.0/24" } } })`)
	route6 := block("vrf_static_route6", "test", "vrf = vyos_vrf.test.name", `prefix = "2001:db8:100::/48"`, "blackhole = {}")
	b.testPaths([][]string{root, {"interfaces", "dummy", iface}},
		resource.TestStep{
			Config: b.config(vrf(`description = "one two"`, "ip_disable_forwarding = true"), dummy, route("blackhole = { distance = 5 }"), route6),
			Check: b.on(root, "table 1900", "ip disable-forwarding", "protocols static route 198.51.100.0/24 blackhole distance 5",
				"protocols static route6 2001:db8:100::/48 blackhole"),
		},
		b.importStep("vyos_vrf.test", "tf-red"), b.importBy("vyos_vrf_static_route.test", "tf-red 198.51.100.0/24", "prefix"),
		resource.TestStep{
			Config: b.config(vrf(), dummy, route(`next_hop = { "192.0.2.2" = {} }`, "depends_on = ["+dummyType+"."+iface+"]")),
			Check: b.on(root, "!description", "!ip disable-forwarding", "protocols static route 198.51.100.0/24 next-hop 192.0.2.2",
				"!protocols static route 198.51.100.0/24 blackhole", "!protocols static route6 2001:db8:100::/48"),
		},
		resource.TestStep{Config: b.config(vrf(), dummy), Check: b.on(root, "table 1900", "!protocols")}, // the VRF stays
		// The route goes first, then the other protocol. The empty nodes that stay must not prevent the removal of the VRF.
		resource.TestStep{Config: b.config(vrf(), dummy, route("blackhole = {}"), other), Check: b.on(root, "protocols static route 198.51.100.0/24", "protocols ospf area 0")},
		resource.TestStep{Config: b.config(vrf(), dummy, other), Check: b.on(root, "!protocols static route 198.51.100.0/24", "protocols ospf area 0")},
		resource.TestStep{Config: b.config(vrf(), dummy), Check: b.on(root, "table 1900", "!protocols ospf area")},
	)
}

// ospf has the steps for the simulated server and for the test router.
func (b bench) ospf(iface string) {
	b.t.Helper()
	root := []string{"protocols"}
	dummy := dummyConfig(iface, `addresses = ["192.0.2.1/24", "2001:db8::1/64"]`)
	depends := "depends_on = [" + dummyType + "." + iface + "]"
	b.testPaths([][]string{{"protocols", "ospf"}, {"protocols", "ospfv3"}, {"interfaces", "dummy", iface}},
		resource.TestStep{
			Config: b.config(dummy,
				block("ospf", "test", `parameters_router_id = "192.0.2.1"`, "log_adjacency_changes = {}", "default_information_originate = { always = true, metric = 10 }",
					"redistribute_connected = {}", "redistribute_static = { metric = 20, metric_type = 1 }", `areas = {
						"0" = { ranges = { "198.51.100.0/24" = { not_advertise = true } } }
						"1" = { area_type_stub = { no_summary = true } }
					}`, `interfaces = { `+iface+` = { area = "0", cost = 5, passive = {}, authentication_md5_keys = { "1" = { md5_key = "tf-secret" } } } }`, depends),
				block("ospfv3", "test", `parameters_router_id = "192.0.2.1"`, `areas = { "0" = {} }`, "redistribute_connected = {}",
					`interfaces = { `+iface+` = { area = "0", passive = true } }`, depends)),
			Check: b.on(root, "ospf log-adjacency-changes", "ospf default-information originate always", "ospf redistribute connected", "ospf redistribute static metric 20",
				"ospf area 1 area-type stub no-summary", "ospf interface "+iface+" passive", "ospf interface "+iface+" authentication md5 key-id 1 md5-key tf-secret",
				"ospfv3 interface "+iface+" area 0"),
		},
		b.importBy("vyos_ospf.test", "protocols ospf", "parameters_router_id"), b.importBy("vyos_ospfv3.test", "protocols ospfv3", "parameters_router_id"),
		resource.TestStep{
			Config: b.config(dummy, block("ospf", "test", `parameters_router_id = "192.0.2.2"`, `areas = { "0" = {} }`,
				`interfaces = { `+iface+` = { area = "0", bfd = {} } }`, depends)),
			Check: b.on(root, "ospf parameters router-id 192.0.2.2", "ospf interface "+iface+" bfd", "!ospf interface "+iface+" passive", "!ospf interface "+iface+" authentication md5",
				"!ospf area 1", "!ospf redistribute connected", "!ospf default-information", "!ospfv3"),
		},
	)
}

// certificates gives a certificate authority, a certificate and their keys in the format of VyOS.
func certificates(t *testing.T) (ca, caKey, cert, key string) {
	t.Helper()
	encode := base64.StdEncoding.EncodeToString
	var parent *x509.Certificate
	var parentKey *ecdsa.PrivateKey
	make := func(name string, serial int64) (string, string) {
		private, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		template := &x509.Certificate{SerialNumber: big.NewInt(serial), Subject: pkix.Name{CommonName: name}, NotBefore: time.Now().Add(-24 * time.Hour),
			NotAfter: time.Now().Add(24 * time.Hour), IsCA: parent == nil, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign | x509.KeyUsageDigitalSignature}
		if parent == nil {
			parent, parentKey = template, private
		}
		der, err := x509.CreateCertificate(rand.Reader, template, parent, &private.PublicKey, parentKey)
		if err != nil {
			t.Fatal(err)
		}
		pkcs8, err := x509.MarshalPKCS8PrivateKey(private)
		if err != nil {
			t.Fatal(err)
		}
		return encode(der), encode(pkcs8)
	}
	ca, caKey = make("tf-test CA", 1)
	cert, key = make("router.example.com", 2)
	return ca, caKey, cert, key
}

// sshKey gives a public RSA key in the OpenSSH format: each item has its length in front.
func sshKey(t *testing.T) string {
	t.Helper()
	private, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	var out []byte
	// The first byte of a number must not make it negative.
	for _, item := range [][]byte{[]byte("ssh-rsa"), big.NewInt(int64(private.E)).Bytes(), append([]byte{0}, private.N.Bytes()...)} {
		out = append(binary.BigEndian.AppendUint32(out, uint32(len(item))), item...)
	}
	return base64.StdEncoding.EncodeToString(out)
}

const dhParameters = "MIIBDAKCAQEA4QvIC+nOOu3hgBRT/O3xXsvAK2jnxh2luL50OgH1xJW59HXqXW3S9E8PRp688JSoln7hktZ/GSo8vJFtTUvMwrmYMUUe74QumFUg912LIYT6kXOfij0P6rZwBPkPgNStkvnNP694TbQNvILEnRYPc5/NdrLhVf9k1+/J5YptPqW4tuPholp6VWruEf41SHJXZpgheBHg4teoeJNcaPbDB+92JG0/6b30EJkwFNW2qps2ToX4hc5XAkfEaK2usiDyiRp2SBrylQsdk906laHlo6N8zwXWxPbN4fUNlc7/edfVSorBjmMwysUcIM6P/o2iHOL3etIMnbJmf/xe13ONxwIBAgICAOE="

// pki has the steps for the simulated server and for the test router.
func (b bench) pki() {
	b.t.Helper()
	root := []string{"pki"}
	ca, caKey, cert, key := certificates(b.t)
	quote := func(name, value string) string { return name + ` = "` + value + `"` }
	name := `name = "tf-test"`
	publicKey := "MFkwEwYHKoZIzj0CAQYIKoZIzj0DAQcDQgAE"
	private, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err == nil {
		var der []byte
		if der, err = x509.MarshalPKIXPublicKey(&private.PublicKey); err == nil {
			publicKey = base64.StdEncoding.EncodeToString(der)
		}
	}
	if err != nil {
		b.t.Fatal(err)
	}
	ssh := sshKey(b.t)
	var absent [][]string
	for _, kind := range []string{"ca", "certificate", "dh", "key-pair", "openssh"} {
		absent = append(absent, []string{"pki", kind, "tf-test"})
	}
	b.testPaths(absent,
		resource.TestStep{
			Config: b.config(block("pki_ca", "test", name, quote("certificate", ca), quote("private_key", caKey), `description = "one two"`),
				block("pki_certificate", "test", name, quote("certificate", cert), quote("private_key", key)),
				block("pki_dh", "test", name, quote("parameters", dhParameters)),
				block("pki_key_pair", "test", name, quote("public_key", publicKey)),
				block("pki_openssh", "test", name, quote("public_key", ssh), quote("public_type", "ssh-rsa"))),
			Check: b.on(root, "ca tf-test certificate "+ca, "certificate tf-test private key "+key, "dh tf-test parameters", "key-pair tf-test public key", "openssh tf-test public type ssh-rsa"),
		},
		b.importStep("vyos_pki_ca.test", "tf-test"), b.importStep("vyos_pki_certificate.test", "tf-test"),
		b.importStep("vyos_pki_dh.test", "tf-test"), b.importStep("vyos_pki_openssh.test", "tf-test"),
		resource.TestStep{
			Config: b.config(block("pki_ca", "test", name, quote("certificate", ca)), block("pki_certificate", "test", name, quote("certificate", cert), quote("private_key", key), "revoke = true")),
			Check:  b.on(root, "!ca tf-test private key", "!ca tf-test description", "certificate tf-test revoke", "!dh tf-test", "!openssh tf-test"),
		},
	)
}

func TestVRF(t *testing.T) {
	_, b := simulated(t)
	b.vrf("dum0")
	b.testPaths(nil, resource.TestStep{
		Config:       b.config(block("vrf_static_route", "test", `vrf = "tf-red"`, `prefix = "198.51.100.0/24"`, "blackhole = {}")),
		ResourceName: "vyos_vrf_static_route.test", ImportState: true, ImportStateId: "198.51.100.0/24", ExpectError: matches("<vrf> <prefix>"),
	})
}

func TestOSPF(t *testing.T) {
	_, b := simulated(t)
	b.ospf("dum0")
}

func TestPKI(t *testing.T) {
	_, b := simulated(t)
	b.pki()
}
