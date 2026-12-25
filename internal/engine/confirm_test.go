package engine

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/freezippo/terraform-provider-vyos/internal/schema"
	"github.com/freezippo/terraform-provider-vyos/internal/vyostest"
)

const minute = 300 * time.Millisecond

func startConfirm(t *testing.T) (*vyostest.Server, *Engine, *schema.Definition) {
	t.Helper()
	s, e, def := start(t)
	s.UseMinute(minute)
	e.Confirm, e.Minute = 1, minute
	return s, e, def
}

func TestConfirm(t *testing.T) {
	s, e, def := startConfirm(t)
	r, err := e.Create(ctx, def, dum, tree(t, `{"mtu": "1400"}`))
	noError(t, err)
	if r.NoTimer || s.Pending() {
		t.Fatal("the commit is not confirmed")
	}
	counts(t, s, 1, 2) // confirm and save
	text := requestText(s)
	if a, b := strings.Index(text, `"confirm"`), strings.Index(text, `"save"`); a < 0 || a > b {
		t.Fatal("the provider did not confirm the commit before it saved the configuration:", text)
	}
	time.Sleep(2 * minute)
	if !s.Exists(path("mtu", "1400")...) {
		t.Fatal("the router restored the old configuration")
	}
	r, err = e.Update(ctx, def, dum, tree(t, `{"mtu": "1300"}`))
	noError(t, err)
	same(t, r.Managed, `{"mtu": "1300"}`)
	_, err = e.Delete(ctx, def, dum)
	noError(t, err)
}

// The change stops the access. The router restores the old configuration, and the result agrees with it.
func TestLostAccess(t *testing.T) {
	s, e, def := startConfirm(t)
	s.Set(path("mtu", "1400")...)
	s.LoseAccessAfterNextCommit()
	r, err := e.Update(ctx, def, dum, tree(t, `{"mtu": "1300"}`))
	if !errors.Is(err, ErrReverted) {
		t.Fatalf("got %v", err)
	}
	same(t, r.Managed, `{"mtu": "1400"}`)
	if n := strings.Count(requestText(s), `"save"`); n != 0 {
		t.Fatalf("the provider saved the configuration %d times", n)
	}

	s.LoseAccessAfterNextCommit()
	r, err = e.Create(ctx, def, []string{"interfaces", "dummy", "dum1"}, tree(t, `{"mtu": "1300"}`))
	if !errors.Is(err, ErrReverted) || r.Exists {
		t.Fatalf("got %v, %+v", err, r)
	}
}

func requestText(s *vyostest.Server) string {
	var b strings.Builder
	for _, r := range s.Requests() {
		b.WriteString(r.Data + "\n")
	}
	return b.String()
}

func TestRouterStaysLost(t *testing.T) {
	s, e, def := startConfirm(t)
	s.UseMinute(time.Hour)
	e.Settle = 200 * time.Millisecond
	s.LoseAccessAfterNextCommit()
	r, err := e.Create(ctx, def, dum, tree(t, `{"mtu": "1300"}`))
	if !errors.Is(err, ErrUnconfirmed) || !r.Unknown {
		t.Fatalf("got %v, %+v", err, r)
	}
}

// The user stops the operation while the provider waits.
func TestCancelDuringConfirm(t *testing.T) {
	s, e, def := startConfirm(t)
	s.UseMinute(time.Hour)
	e.Minute, e.Settle = time.Hour, 200*time.Millisecond
	s.LoseAccessAfterNextCommit()
	short, cancel := context.WithTimeout(ctx, 200*time.Millisecond)
	defer cancel()
	begin := time.Now()
	if _, err := e.Create(short, def, dum, tree(t, `{"mtu": "1300"}`)); !errors.Is(err, ErrUnconfirmed) {
		t.Fatalf("got %v", err)
	}
	if time.Since(begin) > 5*time.Second {
		t.Fatal("the operation did not stop")
	}
}

// The response does not come in time, but the commit is correct.
func TestConfirmLateCommit(t *testing.T) {
	s, e, def := startConfirm(t)
	s.UseMinute(time.Hour)
	e.Minute = 2 * time.Second
	s.DelayNextCommit(500 * time.Millisecond) // the client waits 300 ms
	_, err := e.Create(ctx, def, dum, tree(t, `{"mtu": "1400"}`))
	noError(t, err)
	if s.Pending() || !s.Exists(path("mtu", "1400")...) {
		t.Fatal("the commit is not confirmed")
	}
}

func TestConfirmRejectedCommit(t *testing.T) {
	s, e, def := startConfirm(t)
	s.FailNextCommit("commit failed", 0)
	_, err := e.Create(ctx, def, dum, tree(t, `{"mtu": "1400"}`))
	hasError(t, err, "commit failed")
	if s.Pending() {
		t.Fatal("the timer operates after a rejected commit")
	}
}

// The timer of a different person must continue.
func TestConfirmOfOtherPerson(t *testing.T) {
	s, e, def := startConfirm(t)
	s.UseMinute(time.Hour)
	noError(t, e.Client.ConfigureConfirm(ctx, Diff(def, dum, &Tree{}, tree(t, `{"mtu": "1400"}`)), 5))
	_, err := e.Update(ctx, def, dum, tree(t, `{"mtu": "1300"}`))
	hasError(t, err, "Another confirm is pending")
	if !s.Pending() {
		t.Fatal("the provider confirmed the commit of a different person")
	}
}

func TestNoTimer(t *testing.T) {
	s, e, def := startConfirm(t)
	s.NoTimer()
	r, err := e.Create(ctx, def, dum, tree(t, `{"mtu": "1400"}`))
	noError(t, err)
	if !r.NoTimer {
		t.Fatal("no warning")
	}
}
