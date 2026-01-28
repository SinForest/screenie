package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"time"

	"example.com/todo/screenie/internal/api"
	"example.com/todo/screenie/internal/helpers"
)

type Client struct {
	http *http.Client
	base string
}

func New(sockPath string) *Client {
	transport := &http.Transport{
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, "unix", sockPath)
		},
	}

	return &Client{
		http: &http.Client{
			Transport: transport,
			Timeout:   5 * time.Second,
		},
		base: "http://unix",
	}
}

func (c *Client) doJSON(ctx context.Context, method, path string, req any, out any) error {
	var body *bytes.Reader
	if req != nil {
		b, err := json.Marshal(req)
		if err != nil {
			return err
		}
		body = bytes.NewReader(b)
	} else {
		body = bytes.NewReader(nil)
	}

	r, err := http.NewRequestWithContext(ctx, method, c.base+path, body)
	if err != nil {
		return err
	}
	if req != nil {
		r.Header.Set("Content-Type", "application/json")
	}

	res, err := c.http.Do(r)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.StatusCode < 200 || res.StatusCode >= 300 {
		var e api.Error
		_ = json.NewDecoder(res.Body).Decode(&e)
		if e.Code == "" {
			return fmt.Errorf("request failed: HTTP %d", res.StatusCode)
		}
		return fmt.Errorf("%s: %s", e.Code, e.Message)
	}

	return json.NewDecoder(res.Body).Decode(out)
}

func (c *Client) Health(ctx context.Context) (api.HealthResponse, error) {
	var resp api.HealthResponse
	if err := c.doJSON(ctx, http.MethodGet, "/health", nil, &resp); err != nil {
		return api.HealthResponse{}, err
	}
	return resp, nil
}

func main() {
	c := New(helpers.SocketPath("screenie"))
	res, err := c.Health(context.TODO())
	if err != nil {
		log.Fatalf("health check failed: %+v", err)
	}
	log.Printf("health check: %+v", res)
}
