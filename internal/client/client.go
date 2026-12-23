// Package client sends requests to the VyOS HTTPS API.
package client

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptrace"
	"net/url"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	defaultTimeout = 120 * time.Second
	maxResponse    = 64 << 20
	emptyPath      = "Configuration under specified path is empty"
)

// ErrUncertain tells that a write request was sent, but its result is not known.
var ErrUncertain = errors.New("the result of the request is not known")

// APIError tells that VyOS rejected a request.
type APIError struct {
	Status  int
	Message string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("VyOS rejected the request (HTTP %d): %s", e.Status, e.Message)
}

// Command is one item of a /configure request.
type Command struct {
	Op   string   `json:"op"` // "set" or "delete"
	Path []string `json:"path"`
}

// Config contains the connection data of one router.
type Config struct {
	URL, APIKey, CACertFile, TLSServerName string
	Insecure                               bool
	Timeout                                time.Duration
}

// Client sends requests to one router.
type Client struct {
	url, key string
	timeout  time.Duration
	http     *http.Client
	write    sync.Mutex
}

// New examines the configuration and makes a client. It sends no request.
func New(cfg Config) (*Client, error) {
	u, err := url.Parse(cfg.URL)
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return nil, errors.New("the URL of the router must have the format https://<host>[:<port>]")
	}
	if cfg.APIKey == "" {
		return nil, errors.New("the API key is empty")
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = defaultTimeout
	}
	tlsConfig := &tls.Config{
		MinVersion:         tls.VersionTLS12,
		ServerName:         cfg.TLSServerName,
		InsecureSkipVerify: cfg.Insecure, //nolint:gosec // the user selects this
	}
	if cfg.CACertFile != "" {
		data, err := os.ReadFile(cfg.CACertFile)
		if err != nil {
			return nil, fmt.Errorf("cannot read the CA certificate file: %w", err)
		}
		tlsConfig.RootCAs = x509.NewCertPool()
		if !tlsConfig.RootCAs.AppendCertsFromPEM(data) {
			return nil, fmt.Errorf("the file %s contains no PEM certificate", cfg.CACertFile)
		}
	}
	return &Client{
		url:     strings.TrimRight(cfg.URL, "/"),
		key:     cfg.APIKey,
		timeout: cfg.Timeout,
		http: &http.Client{
			Transport: &http.Transport{Proxy: http.ProxyFromEnvironment, TLSClientConfig: tlsConfig},
			// A redirect could send the API key to a different host.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}, nil
}

// Lock lets only one write sequence operate at a time.
func (c *Client) Lock() (unlock func()) {
	c.write.Lock()
	return c.write.Unlock
}

// Exists tells if the configuration contains the path.
func (c *Client) Exists(ctx context.Context, path []string) (bool, error) {
	var ok bool
	err := c.send(ctx, "/retrieve", Command{Op: "exists", Path: path}, &ok)
	return ok, err
}

// ShowConfig gives the configuration below the path. An empty path gives an empty map.
func (c *Client) ShowConfig(ctx context.Context, path []string) (map[string]any, error) {
	result := map[string]any{}
	err := c.send(ctx, "/retrieve", Command{Op: "showConfig", Path: path}, &result)
	var api *APIError
	if errors.As(err, &api) && strings.Contains(api.Message, emptyPath) {
		return map[string]any{}, nil
	}
	return result, err
}

// Configure sends all commands in one request. VyOS makes one commit.
func (c *Client) Configure(ctx context.Context, cmds []Command) error {
	if len(cmds) == 0 {
		return nil
	}
	return c.sendWrite(ctx, "/configure", cmds)
}

// Save writes the active configuration to the disk of the router.
func (c *Client) Save(ctx context.Context) error {
	return c.sendWrite(ctx, "/config-file", map[string]string{"op": "save"})
}

func (c *Client) sendWrite(ctx context.Context, endpoint string, data any) error {
	var connected atomic.Bool
	ctx = httptrace.WithClientTrace(ctx, &httptrace.ClientTrace{
		GotConn: func(httptrace.GotConnInfo) { connected.Store(true) },
	})
	err := c.send(ctx, endpoint, data, nil)
	var api *APIError
	if err == nil || errors.As(err, &api) || errors.Is(err, errKey) || !connected.Load() {
		return err
	}
	return fmt.Errorf("%w: %w", ErrUncertain, err)
}

var errKey = errors.New("VyOS rejected the API key. Examine the api_key argument or the VYOS_API_KEY variable")

func (c *Client) send(ctx context.Context, endpoint string, data, result any) error {
	body, err := json.Marshal(data)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	form := url.Values{"data": {string(body)}, "key": {c.key}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url+endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	text, err := io.ReadAll(io.LimitReader(resp.Body, maxResponse))
	if err != nil {
		return fmt.Errorf("cannot read the response: %w", err)
	}

	var envelope struct {
		Success bool            `json:"success"`
		Data    json.RawMessage `json:"data"`
		Error   any             `json:"error"`
	}
	parseErr := json.Unmarshal(text, &envelope)
	switch resp.StatusCode {
	case http.StatusOK:
		if parseErr != nil {
			return errors.New("the response is not correct JSON")
		}
		if !envelope.Success {
			return &APIError{Status: resp.StatusCode, Message: c.message(envelope.Error)}
		}
		if result == nil {
			return nil
		}
		if err := json.Unmarshal(envelope.Data, result); err != nil {
			return errors.New("the response contains data of an unknown type")
		}
		return nil
	case http.StatusUnauthorized:
		return errKey
	case http.StatusBadRequest, http.StatusUnprocessableEntity:
		message := envelope.Error
		if parseErr != nil || message == nil {
			message = string(text)
		}
		return &APIError{Status: resp.StatusCode, Message: c.message(message)}
	default:
		return fmt.Errorf("the router returned HTTP %d", resp.StatusCode)
	}
}

// message removes empty lines and the API key from the text of VyOS.
func (c *Client) message(v any) string {
	text, ok := v.(string)
	if !ok {
		data, _ := json.Marshal(v)
		text = string(data)
	}
	var lines []string
	for _, line := range strings.Split(text, "\n") {
		if line = strings.TrimRight(line, " \t\r"); line != "" {
			lines = append(lines, line)
		}
	}
	return strings.ReplaceAll(strings.Join(lines, "\n"), c.key, "***")
}
