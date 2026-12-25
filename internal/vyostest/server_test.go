package vyostest

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/freezippo/terraform-provider-vyos/internal/client"
)

var dum = []string{"interfaces", "dummy", "dum7"}

func connect(t *testing.T, s *Server, key string) *client.Client {
	t.Helper()
	c, err := client.New(client.Config{URL: s.URL(), APIKey: key, Insecure: true, Timeout: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func op(name string, path ...string) client.Command {
	return client.Command{Op: name, Path: append(append([]string{}, dum...), path...)}
}

// This test agrees with the table in section 10 of the design.
func TestSameBehaviorAsTheRouter(t *testing.T) {
	ctx := context.Background()
	s := New(t)
	c := connect(t, s, s.Key())
	configure := func(cmds ...client.Command) {
		t.Helper()
		if err := c.Configure(ctx, cmds); err != nil {
			t.Fatal(err)
		}
	}
	show := func(want string, path ...string) {
		t.Helper()
		got, err := c.ShowConfig(ctx, path)
		if err != nil {
			t.Fatal(err)
		}
		data, _ := json.Marshal(got)
		if string(data) != want {
			t.Fatalf("got  %s\nwant %s", data, want)
		}
	}
	if ok, err := c.Exists(ctx, dum); err != nil || ok {
		t.Fatalf("got %v, %v", ok, err)
	}
	show(`{}`, dum...)
	configure(op("set", "address", "192.0.2.1/32"), op("set", "disable"))
	show(`{"address":"192.0.2.1/32","disable":{}}`, dum...)
	configure(op("set", "address", "192.0.2.2/32"))
	show(`{"address":["192.0.2.1/32","192.0.2.2/32"],"disable":{}}`, dum...)
	show(`{"dummy":{"dum7":{"address":["192.0.2.1/32","192.0.2.2/32"],"disable":{}}}}`, "interfaces", "dummy")
	configure(op("set", "address", "192.0.2.2/32"))
	configure(op("set", "description", "one two"), op("set", "mtu", "1400"))
	show(`{"mtu":"1400"}`, "interfaces", "dummy", "dum7", "mtu")
	for _, tt := range []struct {
		name, value string
		want        bool
	}{{"mtu", "1400", true}, {"mtu", "1401", false}, {"description", "one two", false}} {
		if ok, err := c.Exists(ctx, op("", tt.name, tt.value).Path); err != nil || ok != tt.want {
			t.Errorf("%s %s: got %v, %v", tt.name, tt.value, ok, err)
		}
	}
	configure(op("delete", "description"), op("delete", "mtu"))
	configure(op("delete", "mtu"))
	configure(op("delete", "disable"), op("delete", "address", "192.0.2.2/32"), op("set", "ip", "disable-forwarding"))
	show(`{"address":"192.0.2.1/32","ip":{"disable-forwarding":{}}}`, dum...)
	configure(op("delete", "ip", "disable-forwarding"), op("delete", "address"))
	show(`{"ip":{}}`, dum...)
	configure(op("delete", "ip"))
	show(`{}`, dum...)
	if ok, _ := c.Exists(ctx, dum); !ok {
		t.Fatal("the tag entry must stay")
	}

	for name, cmd := range map[string]client.Command{
		"unknown node": op("set", "absent", "x"), "no value": op("set", "mtu"),
		"value of a flag": op("set", "disable", "x"), "double quote": op("set", "description", `a "b"`),
	} {
		var api *client.APIError
		if err := c.Configure(ctx, []client.Command{op("set", "mtu", "1400"), cmd}); !errors.As(err, &api) || api.Status != 400 {
			t.Errorf("%s: got %v", name, err)
		}
	}
	show(`{}`, dum...) // an incorrect command stops the request before the commit

	s.FailNextCommit("commit failed", 1)
	if err := c.Configure(ctx, []client.Command{op("set", "mtu", "1400"), op("set", "disable")}); err == nil || !strings.Contains(err.Error(), "commit failed") {
		t.Fatalf("got %v", err)
	}
	show(`{"mtu":"1400"}`, dum...)
	configure(op("delete"))
	if s.Exists(dum...) {
		t.Fatal("the interface must not stay")
	}
	if _, err := connect(t, s, "wrong").Exists(ctx, dum); err == nil {
		t.Fatal("expected an error for the wrong key")
	}
}

func TestDelayedCommit(t *testing.T) {
	s := New(t)
	c, err := client.New(client.Config{URL: s.URL(), APIKey: s.Key(), Insecure: true, Timeout: 100 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	s.DelayNextCommit(400 * time.Millisecond)
	if err := c.Configure(context.Background(), []client.Command{op("set")}); !errors.Is(err, client.ErrUncertain) {
		t.Fatalf("got %v", err)
	}
	if ok, err := c.Exists(context.Background(), dum); err != nil || ok {
		t.Fatalf("a read must not wait for the commit: %v, %v", ok, err)
	}
	time.Sleep(600 * time.Millisecond)
	if !s.Exists(dum...) {
		t.Fatal("the commit must complete")
	}
}
