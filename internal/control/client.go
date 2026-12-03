// Package control connects the CLI to the local runtime serving the same AToR home.
package control

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"time"
)

type Endpoint struct {
	URL   string `json:"url"`
	Token string `json:"token"`
}
type Client struct {
	Endpoint
	HTTP *http.Client
}

func Publish(home, address, token string) error {
	b, _ := json.Marshal(Endpoint{URL: "http://" + address, Token: token})
	f, err := os.CreateTemp(home, "runtime-*.json")
	if err != nil {
		return err
	}
	name := f.Name()
	defer os.Remove(name)
	if _, err = f.Write(b); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(name, filepath.Join(home, "runtime.json"))
}
func Connect(home string) (*Client, error) {
	b, err := os.ReadFile(filepath.Join(home, "runtime.json"))
	if err != nil {
		return nil, fmt.Errorf("AToR service is not running; start ator serve once")
	}
	var endpoint Endpoint
	if err = json.Unmarshal(b, &endpoint); err != nil {
		return nil, err
	}
	u, err := url.Parse(endpoint.URL)
	if err != nil {
		return nil, err
	}
	ip := net.ParseIP(u.Hostname())
	if u.Scheme != "http" || ip == nil || !ip.IsLoopback() || u.Port() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.Path != "" || endpoint.Token == "" {
		return nil, fmt.Errorf("invalid local runtime endpoint")
	}
	return &Client{Endpoint: endpoint, HTTP: &http.Client{Timeout: 30 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return fmt.Errorf("runtime redirects are disabled") }}}, nil
}
func (c *Client) Do(ctx context.Context, method, path string, in, out any) error {
	var b []byte
	var err error
	if in != nil {
		b, err = json.Marshal(in)
		if err != nil {
			return err
		}
	}
	req, err := http.NewRequestWithContext(ctx, method, c.URL+path, bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-AToR-Session", c.Token)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("cannot reach AToR service; start ator serve once: %w", err)
	}
	defer resp.Body.Close()
	r := io.LimitReader(resp.Body, 8<<20)
	if resp.StatusCode >= 300 {
		var v struct{ Error string }
		_ = json.NewDecoder(r).Decode(&v)
		return fmt.Errorf("runtime: %s (%d)", v.Error, resp.StatusCode)
	}
	if out == nil {
		_, err = io.Copy(io.Discard, r)
		return err
	}
	return json.NewDecoder(r).Decode(out)
}
