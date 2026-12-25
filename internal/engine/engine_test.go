package engine

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/freezippo/terraform-provider-vyos/internal/client"
	"github.com/freezippo/terraform-provider-vyos/internal/schema"
	"github.com/freezippo/terraform-provider-vyos/internal/vyostest"
)

var (
	ctx = context.Background()
	dum = []string{"interfaces", "dummy", "dum0"}
)

func path(items ...string) []string { return with(dum, items...) }

func start(t *testing.T) (*vyostest.Server, *Engine, *schema.Definition) {
	t.Helper()
	s := vyostest.New(t)
	c, err := client.New(client.Config{URL: s.URL(), APIKey: s.Key(), Insecure: true, Timeout: 300 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	return s, &Engine{Client: c, Save: true, Settle: 2 * time.Second, Poll: 20 * time.Millisecond}, dummy(t)
}

func noError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func hasError(t *testing.T, err error, text string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), text) {
		t.Fatalf("got error %v, want %q", err, text)
	}
}

func same(t *testing.T, got *Tree, want string) {
	t.Helper()
	if !reflect.DeepEqual(got, tree(t, want)) {
		t.Fatalf("got %+v, want %s", got.Paths(), want)
	}
}

func counts(t *testing.T, s *vyostest.Server, configure, save int) {
	t.Helper()
	if a, b := s.Count("/configure"), s.Count("/config-file"); a != configure || b != save {
		t.Fatalf("%d configure requests and %d save requests, want %d and %d", a, b, configure, save)
	}
}

func TestCreate(t *testing.T) {
	s, e, def := start(t)
	r, err := e.Create(ctx, def, dum, tree(t, `{"mtu": "1400", "address": ["192.0.2.1/32", "192.0.2.2/32"]}`))
	noError(t, err)
	same(t, r.Managed, `{"mtu": "1400", "address": ["192.0.2.1/32", "192.0.2.2/32"]}`)
	counts(t, s, 1, 1)

	_, err = e.Create(ctx, def, dum, &Tree{})
	if !errors.Is(err, ErrExists) {
		t.Fatalf("got %v", err)
	}
	counts(t, s, 1, 1)
}

func TestCreateWithoutAttributes(t *testing.T) {
	s, e, def := start(t)
	r, err := e.Create(ctx, def, dum, &Tree{})
	noError(t, err)
	if !r.Exists || !s.Exists(dum...) {
		t.Fatal("the interface must exist")
	}
}

func TestUpdate(t *testing.T) {
	s, e, def := start(t)
	s.Set(path("mtu", "1400")...)
	s.Set(path("mirror", "ingress", "eth1")...)
	_, err := e.Update(ctx, def, dum, tree(t, `{"mtu": "1400"}`))
	noError(t, err)
	counts(t, s, 0, 0)
	r, err := e.Update(ctx, def, dum, &Tree{})
	noError(t, err)
	counts(t, s, 1, 1)
	same(t, r.Managed, `{}`)
	same(t, r.Unmanaged, `{"mirror": {"ingress": "eth1"}}`)
}

func TestRejectedCommitKeepsAPart(t *testing.T) {
	s, e, def := start(t)
	s.FailNextCommit("VRF does not exist", 1)
	r, err := e.Create(ctx, def, dum, tree(t, `{"mtu": "1400", "vrf": "absent"}`))
	hasError(t, err, "VRF does not exist")
	hasError(t, err, "interfaces dummy dum0")
	if !r.Exists || r.Unknown {
		t.Fatalf("got %+v", r)
	}
	same(t, r.Managed, `{"mtu": "1400"}`)
	counts(t, s, 1, 0)
}

func TestLateCommit(t *testing.T) {
	s, e, def := start(t)
	s.DelayNextCommit(700 * time.Millisecond)
	r, err := e.Create(ctx, def, dum, tree(t, `{"mtu": "1400"}`))
	noError(t, err)
	same(t, r.Managed, `{"mtu": "1400"}`)
	counts(t, s, 1, 1)
}

func TestCommitThatDoesNotComplete(t *testing.T) {
	s, e, def := start(t)
	s.Set(path("mtu", "1300")...)
	e.Settle = 300 * time.Millisecond
	s.DelayNextCommit(1500 * time.Millisecond)
	r, err := e.Update(ctx, def, dum, tree(t, `{"mtu": "1400"}`))
	if !errors.Is(err, client.ErrUncertain) || r.Unknown {
		t.Fatalf("got %+v, %v", r, err)
	}
	same(t, r.Managed, `{"mtu": "1300"}`)
}

func TestReadsFailAfterCommit(t *testing.T) {
	s, e, def := start(t)
	e.Settle = 200 * time.Millisecond
	s.BreakAfterNextCommit(500)
	r, err := e.Create(ctx, def, dum, tree(t, `{"mtu": "1400"}`))
	if !errors.Is(err, client.ErrUncertain) || !r.Unknown {
		t.Fatalf("got %+v, %v", r, err)
	}
	hasError(t, err, "cannot read")
}

func TestStatus500(t *testing.T) {
	t.Run("complete", func(t *testing.T) {
		s, e, def := start(t)
		s.BreakNextCommit(500, 10)
		_, err := e.Create(ctx, def, dum, tree(t, `{"mtu": "1400"}`))
		noError(t, err)
	})
	t.Run("partial", func(t *testing.T) {
		s, e, def := start(t)
		e.Settle = 200 * time.Millisecond
		s.BreakNextCommit(500, 1)
		r, err := e.Create(ctx, def, dum, tree(t, `{"mtu": "1400", "vrf": "x"}`))
		if !errors.Is(err, client.ErrUncertain) {
			t.Fatalf("got %v", err)
		}
		same(t, r.Managed, `{"mtu": "1400"}`)
	})
}

func TestCancelDuringCommit(t *testing.T) {
	s, e, def := start(t)
	s.DelayNextCommit(200 * time.Millisecond)
	ctx, cancel := context.WithCancel(ctx)
	time.AfterFunc(100*time.Millisecond, cancel)
	r, err := e.Create(ctx, def, dum, tree(t, `{"mtu": "1400"}`))
	noError(t, err)
	same(t, r.Managed, `{"mtu": "1400"}`)
	counts(t, s, 1, 1)
}

func TestRouterChangesAValue(t *testing.T) {
	s, e, def := start(t)
	s.RewriteOnCommit(func(p []string) []string {
		if p[len(p)-1] == "1400" {
			p[len(p)-1] = "1399"
		}
		return p
	})
	r, err := e.Create(ctx, def, dum, tree(t, `{"mtu": "1400", "disable": {}}`))
	hasError(t, err, "mtu")
	if strings.Contains(err.Error(), "1399") || strings.Contains(err.Error(), "1400") || strings.Contains(err.Error(), "disable") {
		t.Fatalf("got %v", err)
	}
	same(t, r.Managed, `{"mtu": "1399", "disable": {}}`)
}

func TestDelete(t *testing.T) {
	s, e, def := start(t)
	_, err := e.Delete(ctx, def, dum)
	noError(t, err)
	counts(t, s, 0, 0)

	s.Set(path("mtu", "1400")...)
	s.Set(path("mirror", "ingress", "eth1")...)
	s.FailNextCommit("the interface is in use", 0)
	r, err := e.Delete(ctx, def, dum)
	hasError(t, err, "in use")
	if !r.Exists {
		t.Fatal("the interface must exist")
	}
	same(t, r.Managed, `{"mtu": "1400"}`)

	s.DelayNextCommit(700 * time.Millisecond)
	r, err = e.Delete(ctx, def, dum)
	noError(t, err)
	if r.Exists || s.Exists(dum...) {
		t.Fatal("the interface must not exist")
	}
}

func TestDeleteWithExcludedPath(t *testing.T) {
	s, e, def := start(t)
	def.Exclude = [][]string{{"mirror"}}
	s.Set(path("mirror", "ingress", "eth1")...)
	_, err := e.Delete(ctx, def, dum)
	hasError(t, err, "mirror")
	counts(t, s, 0, 0)

	s.Delete(path("mirror", "ingress")...) // the empty node stays
	if !s.Exists(path("mirror")...) {
		t.Fatal("the empty node must exist")
	}
	_, err = e.Delete(ctx, def, dum)
	noError(t, err)
}

func TestSave(t *testing.T) {
	for _, tt := range []struct {
		failures, requests int
		save, wantError    bool
	}{{2, 3, true, false}, {3, 3, true, true}, {0, 0, false, false}} {
		t.Run(fmt.Sprint(tt), func(t *testing.T) {
			s, e, def := start(t)
			e.Save = tt.save
			s.FailSaves(tt.failures, "disk full")
			r, err := e.Create(ctx, def, dum, tree(t, `{"mtu": "1400"}`))
			noError(t, err)
			same(t, r.Managed, `{"mtu": "1400"}`)
			counts(t, s, 1, tt.requests)
			if (r.SaveError != nil) != tt.wantError {
				t.Fatalf("got %v", r.SaveError)
			}
		})
	}
}

func TestSensitiveValues(t *testing.T) {
	s, e, def := start(t)
	def.Attributes["description"].Sensitive = true
	s.FailNextCommit("the value hunter2 is not correct", 0)
	_, err := e.Create(ctx, def, dum, tree(t, `{"description": "hunter2"}`))
	hasError(t, err, "***")
	if strings.Contains(err.Error(), "hunter2") {
		t.Fatal("the error contains a sensitive value")
	}
}

func TestNoConnection(t *testing.T) {
	_, e, def := start(t)
	c, err := client.New(client.Config{URL: "https://127.0.0.1:1", APIKey: "k", Insecure: true})
	noError(t, err)
	e.Client = c
	_, err = e.Create(ctx, def, dum, &Tree{})
	hasError(t, err, "cannot read interfaces dummy dum0")
}

func TestParallelWrites(t *testing.T) {
	s, e, def := start(t)
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := e.Create(ctx, def, []string{"interfaces", "dummy", fmt.Sprintf("dum%d", i)}, tree(t, `{"disable": {}}`))
			if err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if s.Overlapped() {
		t.Fatal("two write requests operated at the same time")
	}
	counts(t, s, 20, 20)
}
