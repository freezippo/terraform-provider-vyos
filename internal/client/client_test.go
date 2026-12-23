package client

import (
	"context"
	"encoding/json"
	"encoding/pem"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const testKey = "very-secret-key"

func start(t *testing.T, h http.HandlerFunc) *httptest.Server {
	t.Helper()
	s := httptest.NewTLSServer(h)
	t.Cleanup(s.Close)
	return s
}

func connect(t *testing.T, url string, change ...func(*Config)) *Client {
	t.Helper()
	cfg := Config{URL: url, APIKey: testKey, Insecure: true, Timeout: 5 * time.Second}
	for _, f := range change {
		f(&cfg)
	}
	c, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func reply(status int, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}
}

func noKey(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		t.Fatal("expected an error")
	}
	if strings.Contains(err.Error(), testKey) {
		t.Fatal("the error contains the API key")
	}
}

func TestConfigureSendsOneRequest(t *testing.T) {
	var calls int
	s := start(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.Method != http.MethodPost || r.URL.Path != "/configure" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		if r.FormValue("key") != testKey {
			t.Error("incorrect key")
		}
		var cmds []Command
		if err := json.Unmarshal([]byte(r.FormValue("data")), &cmds); err != nil {
			t.Error(err)
		}
		if len(cmds) != 2 || cmds[0].Op != "delete" || cmds[1].Path[2] != "dum0" {
			t.Errorf("got %v", cmds)
		}
		_, _ = w.Write([]byte(`{"success": true, "data": null, "error": null}`))
	})
	c := connect(t, s.URL+"/")
	if err := c.Configure(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	if calls != 0 {
		t.Fatal("an empty list must not send a request")
	}
	err := c.Configure(context.Background(), []Command{
		{Op: "delete", Path: []string{"interfaces", "dummy", "dum0", "mtu"}},
		{Op: "set", Path: []string{"interfaces", "dummy", "dum0"}},
	})
	if err != nil || calls != 1 {
		t.Fatalf("calls %d, error %v", calls, err)
	}
}

func TestRead(t *testing.T) {
	s := start(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.FormValue("data"), `"exists"`) {
			_, _ = w.Write([]byte(`{"success": true, "data": true, "error": null}`))
			return
		}
		_, _ = w.Write([]byte(`{"success": true, "data": {"mtu": "1400"}, "error": null}`))
	})
	c := connect(t, s.URL)
	ok, err := c.Exists(context.Background(), []string{"a"})
	if err != nil || !ok {
		t.Fatalf("got %v, %v", ok, err)
	}
	m, err := c.ShowConfig(context.Background(), []string{"a"})
	if err != nil || m["mtu"] != "1400" {
		t.Fatalf("got %v, %v", m, err)
	}
}

func TestShowConfigEmptyPath(t *testing.T) {
	s := start(t, reply(400, `{"success": false, "error": "Configuration under specified path is empty\n", "data": null}`))
	m, err := connect(t, s.URL).ShowConfig(context.Background(), []string{"a"})
	if err != nil || m == nil || len(m) != 0 {
		t.Fatalf("got %v, %v", m, err)
	}
}

func TestRejected(t *testing.T) {
	s := start(t, reply(400, `{"success": false, "error": "\n\nInvalid value\n\n  Set failed\n\n", "data": null}`))
	err := connect(t, s.URL).Configure(context.Background(), []Command{{Op: "set", Path: []string{"a"}}})
	noKey(t, err)
	var api *APIError
	if !errors.As(err, &api) || api.Status != 400 || api.Message != "Invalid value\n  Set failed" {
		t.Fatalf("got %#v", err)
	}
	if errors.Is(err, ErrUncertain) {
		t.Fatal("a rejected request is not uncertain")
	}
}

func TestIncorrectKey(t *testing.T) {
	s := start(t, reply(401, `{"success": false, "error": "Valid API key is required", "data": null}`))
	_, err := connect(t, s.URL).Exists(context.Background(), []string{"a"})
	noKey(t, err)
	if !strings.Contains(err.Error(), "api_key") || !strings.Contains(err.Error(), "VYOS_API_KEY") {
		t.Fatalf("got %v", err)
	}
}

func TestUncertainWrites(t *testing.T) {
	block := func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		<-r.Context().Done()
	}
	tests := map[string]http.HandlerFunc{
		"timeout":     block,
		"cancel":      block,
		"lost":        func(http.ResponseWriter, *http.Request) { panic(http.ErrAbortHandler) },
		"status 500":  reply(500, `{"success": false, "error": "An internal error occured", "data": null}`),
		"status 504":  reply(504, `<html>Gateway timeout</html>`),
		"broken body": reply(200, `{"succ`),
	}
	for name, h := range tests {
		for _, op := range []string{"configure", "save"} {
			t.Run(name+" "+op, func(t *testing.T) {
				var calls int
				s := start(t, func(w http.ResponseWriter, r *http.Request) { calls++; h(w, r) })
				c := connect(t, s.URL, func(cfg *Config) {
					if name == "timeout" {
						cfg.Timeout = 100 * time.Millisecond
					}
				})
				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()
				if name == "cancel" {
					time.AfterFunc(100*time.Millisecond, cancel)
				}
				var err error
				if op == "save" {
					err = c.Save(ctx)
				} else {
					err = c.Configure(ctx, []Command{{Op: "set", Path: []string{"a"}}})
				}
				noKey(t, err)
				if !errors.Is(err, ErrUncertain) {
					t.Fatalf("got %v", err)
				}
				s.Close()
				if calls != 1 {
					t.Fatalf("%d requests", calls)
				}
			})
		}
	}
}

// A request that never got a connection did not change the router.
func TestNoConnectionIsCertain(t *testing.T) {
	s := httptest.NewTLSServer(reply(200, ""))
	url := s.URL
	s.Close()
	err := connect(t, url).Configure(context.Background(), []Command{{Op: "set", Path: []string{"a"}}})
	noKey(t, err)
	if errors.Is(err, ErrUncertain) {
		t.Fatalf("got %v", err)
	}
}

func TestCertificates(t *testing.T) {
	s := start(t, reply(200, `{"success": true, "data": true, "error": null}`))
	file := filepath.Join(t.TempDir(), "ca.pem")
	data := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: s.Certificate().Raw})
	if err := os.WriteFile(file, data, 0o600); err != nil {
		t.Fatal(err)
	}
	exists := func(f func(*Config)) error {
		_, err := connect(t, s.URL, f).Exists(context.Background(), []string{"a"})
		return err
	}
	noKey(t, exists(func(c *Config) { c.Insecure = false }))
	if err := exists(func(c *Config) { c.Insecure = false; c.CACertFile = file }); err != nil {
		t.Fatal(err)
	}
	if err := exists(func(c *Config) { c.Insecure = false; c.CACertFile = file; c.TLSServerName = "example.com" }); err != nil {
		t.Fatal(err)
	}
	noKey(t, exists(func(c *Config) { c.Insecure = false; c.CACertFile = file; c.TLSServerName = "wrong.test" }))
}

func TestRedirectDoesNotSendTheKey(t *testing.T) {
	other := start(t, func(http.ResponseWriter, *http.Request) { t.Error("the client followed a redirect") })
	s := start(t, func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, other.URL, http.StatusTemporaryRedirect)
	})
	_, err := connect(t, s.URL).Exists(context.Background(), []string{"a"})
	noKey(t, err)
}

func TestIncorrectConfig(t *testing.T) {
	for name, cfg := range map[string]Config{
		"no url":       {APIKey: testKey},
		"no key":       {URL: "https://192.0.2.1"},
		"no scheme":    {URL: "192.0.2.1", APIKey: testKey},
		"http":         {URL: "http://192.0.2.1", APIKey: testKey},
		"missing file": {URL: "https://192.0.2.1", APIKey: testKey, CACertFile: "/does/not/exist"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := New(cfg)
			noKey(t, err)
		})
	}
}
