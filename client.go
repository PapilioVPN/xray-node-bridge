// Package xraynode provides the local Go client for Xray Node.
package xraynode

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"path/filepath"
	"time"
)

type Client struct {
	http *http.Client
}

// New prepares a client for a Unix management socket. It does not dial.
func New(socket string) (*Client, error) {
	httpClient, err := unixHTTPClient(socket)
	if err != nil {
		return nil, err
	}
	return &Client{http: httpClient}, nil
}

func unixHTTPClient(socket string) (*http.Client, error) {
	if !filepath.IsAbs(socket) {
		return nil, errors.New("node socket path must be absolute")
	}
	dialer := net.Dialer{Timeout: 3 * time.Second}
	transport := &http.Transport{
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return dialer.DialContext(ctx, "unix", socket)
		},
		ResponseHeaderTimeout: 185 * time.Second,
		IdleConnTimeout:       30 * time.Second,
		MaxIdleConnsPerHost:   4,
	}
	return &http.Client{Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}, nil
}

// CloseIdleConnections releases pooled idle sockets without interrupting streams.
func (c *Client) CloseIdleConnections() { c.http.CloseIdleConnections() }

type StartRequest struct {
	Config string `json:"config"`
	// Users selects a managed snapshot. A non-nil empty slice clears it.
	Users           []User                       `json:"users"`
	InitialAccounts map[string][]json.RawMessage `json:"initial_accounts,omitempty"`
	ExcludeInbounds []string                     `json:"exclude_inbounds,omitempty"`
	KeepAlive       uint64                       `json:"keep_alive_seconds"`
}

type Info struct {
	Started     bool   `json:"started"`
	CoreVersion string `json:"core_version"`
	NodeVersion string `json:"node_version"`
	ExecutionID string `json:"execution_id,omitempty"`
}

type APIError struct {
	Status int
	Code   string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("Xray Node returned %s (HTTP %d)", e.Code, e.Status)
}

// Start awaits native readiness. Once a request has been accepted, caller
// cancellation does not stop it. Read BaseInfo after an ambiguous response.
func (c *Client) Start(ctx context.Context, input StartRequest) (Info, error) {
	var result Info
	err := c.info(ctx, http.MethodPost, "/start", &input, &result)
	return result, err
}

func (c *Client) BaseInfo(ctx context.Context) (Info, error) {
	var result Info
	err := c.info(ctx, http.MethodGet, "/info", nil, &result)
	return result, err
}

// Stop waits for the current process to exit before acknowledging.
func (c *Client) Stop(ctx context.Context) error {
	r, err := c.call(ctx, http.MethodPost, "/stop", nil, http.StatusNoContent)
	if err != nil {
		return err
	}
	return r.Body.Close()
}

func (c *Client) info(ctx context.Context, method, path string, body any, info *Info) error {
	r, err := c.call(ctx, method, path, body, http.StatusOK)
	if err != nil {
		return err
	}
	return readInfo(r, info)
}

func readInfo(r *http.Response, info *Info) error {
	defer r.Body.Close()
	if err := decode(r.Body, info); err != nil {
		return fmt.Errorf("decode Xray Node state: %w", err)
	}
	if info.NodeVersion == "" || (info.Started && (info.CoreVersion == "" || info.ExecutionID == "")) {
		return errors.New("incomplete Xray Node state")
	}
	return nil
}

func (c *Client) call(ctx context.Context, method, path string, input any, want int) (*http.Response, error) {
	return request(ctx, c.http, method, "http://xray-node/v1"+path, input, want)
}

func request(ctx context.Context, client *http.Client, method, endpoint string, input any, want int) (*http.Response, error) {
	var body io.Reader
	if input != nil {
		data, err := json.Marshal(input)
		if err != nil {
			return nil, fmt.Errorf("encode Xray Node request: %w", err)
		}
		body = bytes.NewReader(data)
	}
	return requestBody(ctx, client, method, endpoint, body, "application/json", want)
}

func requestBody(ctx context.Context, client *http.Client, method, endpoint string, body io.Reader, contentType string, want int) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, endpoint, body)
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", contentType)
	}
	r, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	if r.StatusCode != want {
		defer r.Body.Close()
		var result struct {
			Code string `json:"code"`
		}
		if err := decode(r.Body, &result); err != nil || result.Code == "" {
			result.Code = "unexpected_response"
		}
		return nil, &APIError{Status: r.StatusCode, Code: result.Code}
	}
	return r, nil
}

func decode(input io.Reader, dst any) error {
	const maxReply = 16 << 10
	data, err := io.ReadAll(io.LimitReader(input, maxReply+1))
	if err != nil {
		return err
	}
	if len(data) > maxReply {
		return errors.New("Xray Node reply exceeds size limit")
	}
	return json.Unmarshal(data, dst)
}

// Native protobuf responses are limited to 64 MiB. JSON may be larger
// after escaping and after expanding records into named fields.
const maxNativeJSONReply = 512 << 20

func fetch[T any](ctx context.Context, c *Client, method, path string, body any, limit int64) (T, error) {
	var result T
	r, err := c.call(ctx, method, path, body, http.StatusOK)
	if err != nil {
		return result, err
	}
	defer r.Body.Close()
	reader := &io.LimitedReader{R: r.Body, N: limit + 1}
	dec := json.NewDecoder(reader)
	if err := dec.Decode(&result); err != nil {
		return result, fmt.Errorf("decode Xray Node response: %w", err)
	}
	if err := dec.Decode(new(json.RawMessage)); err != io.EOF || reader.N == 0 {
		return result, errors.New("invalid or oversized Xray Node response")
	}
	return result, nil
}
