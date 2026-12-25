package client

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestShow(t *testing.T) {
	s := start(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/show" || r.FormValue("data") != `{"op":"show","path":["ip","route"]}` {
			t.Errorf("got %s %s", r.URL.Path, r.FormValue("data"))
		}
		reply(200, `{"success": true, "data": "text\n", "error": null}`)(w, r)
	})
	got, err := connect(t, s.URL).Show(context.Background(), []string{"ip", "route"})
	if err != nil || got != "text\n" {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestInfo(t *testing.T) {
	s := start(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/info" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		if strings.Contains(r.URL.String(), testKey) || r.Header.Get("Authorization") != "" {
			t.Error("the request contains the API key")
		}
		reply(200, `{"success": true, "data": {"hostname": "r1", "version": "2026.03"}, "error": null}`)(w, r)
	})
	got, err := connect(t, s.URL).Info(context.Background())
	if err != nil || got.Version != "2026.03" {
		t.Fatalf("got %+v, %v", got, err)
	}
}

func TestLargeResponse(t *testing.T) {
	s := start(t, func(w http.ResponseWriter, _ *http.Request) {
		part := make([]byte, 1<<20)
		for range maxResponse>>20 + 1 {
			_, _ = w.Write(part)
		}
	})
	if _, err := connect(t, s.URL).Show(context.Background(), []string{"a"}); err == nil || !strings.Contains(err.Error(), "larger than 64 MiB") {
		t.Fatalf("got %v", err)
	}
}

func TestConfirm(t *testing.T) {
	answer := `"\nReload timer stopped\n"`
	connections := map[string]bool{}
	s := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		connections[r.RemoteAddr] = true
		switch data := r.FormValue("data"); r.URL.Path {
		case "/configure":
			if data != `{"commands":[{"op":"set","path":["a"]}],"confirm_time":3}` {
				t.Errorf("got %s", data)
			}
		case "/config-file":
			if data != `{"op":"confirm"}` {
				t.Errorf("got %s", data)
			}
		}
		reply(200, `{"success": true, "data": `+answer+`, "error": null}`)(w, r)
	}))
	defer s.Close()
	c, ctx := connect(t, s.URL), context.Background()
	if err := c.ConfigureConfirm(ctx, []Command{{Op: "set", Path: []string{"a"}}}, 3); err != nil {
		t.Fatal(err)
	}
	if pending, err := c.Confirm(ctx); err != nil || !pending {
		t.Fatalf("got %v, %v", pending, err)
	}
	answer = `"No confirm pending\n"`
	if pending, err := c.Confirm(ctx); err != nil || pending {
		t.Fatalf("got %v, %v", pending, err)
	}
	if len(connections) != 3 {
		t.Errorf("%d connections, want a new connection for each confirmation", len(connections))
	}
	s.Config.Handler = reply(401, `{"success": false, "error": "Valid API key is required", "data": null}`)
	if _, err := c.Confirm(ctx); !errors.Is(err, ErrKey) {
		t.Errorf("got %v", err)
	}
}
