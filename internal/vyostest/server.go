// Package vyostest contains a simulated VyOS API server for tests.
// It knows the structure of the configuration, but it does not do the commit validation of VyOS.
package vyostest

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/freezippo/terraform-provider-vyos/internal/catalog"
)

const apiKey = "simulated-key"

// Request is one request that the server received.
type Request struct {
	Endpoint string
	Data     string
}

type command struct {
	Op   string   `json:"op"`
	Path []string `json:"path"`
}

// node is one configuration node. The type comes from the catalog.
type node struct {
	schema   *catalog.Node
	entry    bool // the value of a tag node
	values   []string
	children map[string]*node
}

type commit struct {
	delay   time.Duration
	status  int
	message string
	keep    int
	reads   int // the status of all reads after the commit
}

// Server is a simulated router.
type Server struct {
	http   *httptest.Server
	commit sync.Mutex // /configure requests wait for each other

	mu         sync.Mutex
	root       *node
	requests   []Request
	next       *commit
	readStatus int
	saveErrors int
	saveText   string
	rewrite    func([]string) []string
	writes     int
	overlap    bool
	shows      map[string][]string

	minute  time.Duration // the length of a minute of commit-confirm
	old     *node         // the configuration that the timer restores. Nil: no timer.
	timer   *time.Timer
	lose    bool // the next commit stops the access
	lost    bool
	noTimer bool
}

// New starts a TLS server. It stops at the end of the test.
func New(t testing.TB) *Server {
	t.Helper()
	tree, err := catalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	s := &Server{root: &node{schema: tree}, minute: time.Minute}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /retrieve", s.handle(s.retrieve))
	mux.HandleFunc("POST /show", s.handle(s.show))
	mux.HandleFunc("GET /info", func(w http.ResponseWriter, _ *http.Request) {
		s.abortIfLost()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success": true, "data": {"banner": "Welcome to VyOS", "hostname": "vyos", "version": "2026.03"}, "error": null}`))
	})
	mux.HandleFunc("POST /configure", s.handle(s.write(s.configure)))
	mux.HandleFunc("POST /config-file", s.handle(s.write(s.save)))
	s.http = httptest.NewTLSServer(mux)
	t.Cleanup(s.http.Close)
	return s
}

// URL gives the address of the server.
func (s *Server) URL() string { return s.http.URL }

// Key gives the correct API key.
func (s *Server) Key() string { return apiKey }

// Set changes the configuration directly, as a person on the router does.
func (s *Server) Set(path ...string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.root.set(path); err != nil {
		panic(err)
	}
}

// Delete removes a node directly.
func (s *Server) Delete(path ...string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.root.delete(path)
}

// Exists tells if the configuration contains the path. The last item can be a value.
func (s *Server) Exists(path ...string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.root.exists(path)
}

// FailNextCommit rejects the next commit with HTTP 400, but keeps the first commands.
func (s *Server) FailNextCommit(message string, keep int) {
	s.plan(commit{status: 400, message: message, keep: keep})
}

// BreakNextCommit gives a different status for the next commit, and keeps the first commands.
func (s *Server) BreakNextCommit(status, keep int) { s.plan(commit{status: status, keep: keep}) }

// DelayNextCommit completes the next commit after this time, also if the client does not wait.
func (s *Server) DelayNextCommit(d time.Duration) { s.plan(commit{delay: d}) }

// BreakAfterNextCommit accepts the next commit, but the response and all subsequent reads fail.
func (s *Server) BreakAfterNextCommit(status int) {
	s.plan(commit{status: status, keep: 1 << 30, reads: status})
}

func (s *Server) plan(c commit) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.next = &c
}

// FailSaves rejects the next save requests.
func (s *Server) FailSaves(count int, message string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.saveErrors, s.saveText = count, message
}

// RewriteOnCommit changes the path of each set command. Nil stops the function.
func (s *Server) RewriteOnCommit(f func(path []string) []string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rewrite = f
}

// Show sets the outputs of one show command. Each request takes the next output, and the last output stays.
// The server rejects a command without an output.
func (s *Server) Show(command string, outputs ...string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.shows == nil {
		s.shows = map[string][]string{}
	}
	s.shows[command] = outputs
}

// UseMinute changes the length of a minute of commit-confirm.
func (s *Server) UseMinute(d time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.minute = d
}

// NoTimer makes a router that does not start the timer of commit-confirm.
func (s *Server) NoTimer() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.noTimer = true
}

// LoseAccessAfterNextCommit closes all new requests after the next commit, until the timer restores the configuration.
func (s *Server) LoseAccessAfterNextCommit() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lose = true
}

// Pending tells if the timer of commit-confirm operates.
func (s *Server) Pending() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.old != nil
}

func (s *Server) startTimer(minutes int, old *node) {
	if s.noTimer {
		return
	}
	s.old = old
	s.timer = time.AfterFunc(time.Duration(minutes)*s.minute, func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.old != nil {
			s.root, s.old, s.lost = s.old, nil, false
		}
	})
}

func (s *Server) show(data []byte) (int, any, string) {
	var c command
	if err := json.Unmarshal(data, &c); err != nil || c.Op != "show" {
		return 400, nil, "not a valid operation"
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	name := strings.Join(c.Path, " ")
	outputs := s.shows[name]
	if len(outputs) == 0 {
		return 400, nil, fmt.Sprintf("\n  Invalid command: show [%s]\n\n", name)
	}
	if len(outputs) > 1 {
		s.shows[name] = outputs[1:]
	}
	return 200, outputs[0], ""
}

// Requests gives all requests.
func (s *Server) Requests() []Request {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.requests)
}

// Count gives the number of requests to one endpoint.
func (s *Server) Count(endpoint string) int {
	n := 0
	for _, r := range s.Requests() {
		if r.Endpoint == endpoint {
			n++
		}
	}
	return n
}

// Overlapped tells if two write requests operated at the same time.
func (s *Server) Overlapped() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.overlap
}

func (s *Server) abortIfLost() {
	s.mu.Lock()
	lost := s.lost
	s.mu.Unlock()
	if lost {
		panic(http.ErrAbortHandler)
	}
}

type handler func(data []byte) (status int, result any, message string)

func (s *Server) handle(h handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.abortIfLost()
		data := r.FormValue("data")
		var status int
		var result any
		var message string
		if r.FormValue("key") != apiKey {
			status, message = 401, "Valid API key is required"
		} else {
			s.mu.Lock()
			s.requests = append(s.requests, Request{Endpoint: r.URL.Path, Data: data})
			s.mu.Unlock()
			status, result, message = h([]byte(data))
		}
		body := map[string]any{"success": status == 200, "data": result, "error": nil}
		if status != 200 {
			body["error"] = message
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(body)
	}
}

func (s *Server) write(h handler) handler {
	return func(data []byte) (int, any, string) {
		s.mu.Lock()
		s.writes++
		s.overlap = s.overlap || s.writes > 1
		s.mu.Unlock()
		defer func() {
			s.mu.Lock()
			s.writes--
			s.mu.Unlock()
		}()
		return h(data)
	}
}

func (s *Server) retrieve(data []byte) (int, any, string) {
	var c command
	if err := json.Unmarshal(data, &c); err != nil {
		return 400, nil, err.Error()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.readStatus != 0 {
		return s.readStatus, nil, "An internal error occured. Check the logs for details."
	}
	switch c.Op {
	case "exists":
		// The router does not find a value that contains a space.
		if n := len(c.Path); n > 0 && strings.Contains(c.Path[n-1], " ") {
			return 200, s.root.find(c.Path) != nil, ""
		}
		return 200, s.root.exists(c.Path), ""
	case "showConfig":
		n := s.root.find(c.Path)
		if n == nil || len(n.children)+len(n.values) == 0 {
			return 400, nil, "Configuration under specified path is empty\n"
		}
		result := n.json()
		if n.schema.Type == catalog.Leaf || n.schema.Type == catalog.Tag && !n.entry {
			result = map[string]any{c.Path[len(c.Path)-1]: result}
		}
		return 200, result, ""
	}
	return 400, nil, fmt.Sprintf("'%s' is not a valid operation", c.Op)
}

func (s *Server) configure(data []byte) (int, any, string) {
	var cmds []command
	var list struct {
		Commands []command `json:"commands"`
		Minutes  int       `json:"confirm_time"`
	}
	if err := json.Unmarshal(data, &cmds); err != nil {
		if err := json.Unmarshal(data, &list); err != nil {
			return 400, nil, err.Error()
		}
		cmds = list.Commands
	}
	s.commit.Lock()
	defer s.commit.Unlock()
	s.mu.Lock()
	next := commit{status: 200, keep: len(cmds)}
	if s.next != nil {
		next = *s.next
		if next.status == 0 {
			next.status, next.keep = 200, len(cmds)
		}
		s.next = nil
	}
	s.mu.Unlock()
	time.Sleep(next.delay)

	s.mu.Lock()
	defer s.mu.Unlock()
	draft := s.root.clone()
	for i, c := range cmds {
		if i >= next.keep {
			break
		}
		switch c.Op {
		case "set":
			if s.rewrite != nil {
				c.Path = s.rewrite(slices.Clone(c.Path))
			}
			if err := draft.set(c.Path); err != nil {
				return 400, nil, err.Error() + "\n\nSet failed\n"
			}
		case "delete":
			draft.delete(c.Path)
		default:
			return 400, nil, fmt.Sprintf("'%s' is not a valid operation", c.Op)
		}
	}
	if list.Minutes > 0 {
		if s.old != nil {
			return 400, nil, "Another confirm is pending\n"
		}
		s.startTimer(list.Minutes, s.root)
	}
	s.root = draft
	s.readStatus = next.reads
	s.lost, s.lose = s.lose, false
	return next.status, "", next.message
}

func (s *Server) save(data []byte) (int, any, string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if strings.Contains(string(data), `"confirm"`) {
		if s.old == nil {
			return 200, "No confirm pending\n", ""
		}
		s.timer.Stop()
		s.old = nil
		return 200, "Reload timer stopped\n", ""
	}
	if !strings.Contains(string(data), `"save"`) {
		return 400, nil, "not a valid operation"
	}
	if s.saveErrors > 0 {
		s.saveErrors--
		return 400, nil, s.saveText
	}
	return 200, "", ""
}

func (n *node) clone() *node {
	result := &node{schema: n.schema, entry: n.entry, values: slices.Clone(n.values)}
	for name, child := range n.children {
		result.add(name, child.clone())
	}
	return result
}

func (n *node) add(name string, child *node) *node {
	if n.children == nil {
		n.children = map[string]*node{}
	}
	n.children[name] = child
	return child
}

func (n *node) find(path []string) *node {
	for _, name := range path {
		if n = n.children[name]; n == nil {
			return nil
		}
	}
	return n
}

func (n *node) exists(path []string) bool {
	if n.find(path) != nil {
		return true
	}
	if len(path) == 0 {
		return false
	}
	leaf := n.find(path[:len(path)-1])
	return leaf != nil && slices.Contains(leaf.values, path[len(path)-1])
}

func (n *node) set(path []string) error {
	invalid := func(reason string) error {
		return fmt.Errorf("Configuration path: [%s] is not valid%s", strings.Join(path, " "), reason) //nolint:staticcheck // text of VyOS
	}
	for i, name := range path {
		rest := len(path) - i - 1
		if n.schema.Type == catalog.Tag && !n.entry {
			if n.children[name] == nil {
				n.add(name, &node{schema: n.schema, entry: true})
			}
			n = n.children[name]
			continue
		}
		s := n.schema.Children[name]
		if s == nil {
			return invalid("")
		}
		if n.children[name] == nil {
			n.add(name, &node{schema: s})
		}
		n = n.children[name]
		if s.Type != catalog.Leaf {
			continue
		}
		switch {
		case s.Valueless && rest == 0:
			return nil
		case s.Valueless || rest != 1:
			return invalid(": incorrect number of values")
		}
		value := path[i+1]
		if strings.Contains(value, `"`) {
			return fmt.Errorf("Cannot use the double quote (\") character in a value string\nValue validation failed") //nolint:staticcheck // text of VyOS
		}
		switch {
		case !s.Multi:
			n.values = []string{value}
		case !slices.Contains(n.values, value):
			n.values = append(n.values, value)
		}
		return nil
	}
	if n.schema.Type == catalog.Tag && !n.entry {
		return invalid(": a tag node must have a value")
	}
	return nil
}

// delete removes a node or a value. As on the router, the empty parent node stays.
func (n *node) delete(path []string) {
	if len(path) == 0 {
		return
	}
	last := path[len(path)-1]
	parent := n.find(path[:len(path)-1])
	if parent == nil {
		return
	}
	if parent.schema.Type == catalog.Leaf {
		parent.values = slices.DeleteFunc(parent.values, func(v string) bool { return v == last })
		if len(parent.values) == 0 {
			n.delete(path[:len(path)-1])
		}
		return
	}
	delete(parent.children, last)
	if parent.schema.Type == catalog.Tag && !parent.entry && len(parent.children) == 0 {
		n.delete(path[:len(path)-1])
	}
}

func (n *node) json() any {
	switch {
	case len(n.values) == 1:
		return n.values[0]
	case len(n.values) > 1:
		return n.values
	}
	result := map[string]any{}
	for name, child := range n.children {
		result[name] = child.json()
	}
	return result
}
