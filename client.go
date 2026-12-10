// Package xraynode controls one instance through the Xray Node v1 Unix API.
package xraynode

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"path/filepath"
	"regexp"
	"time"
)

type State string

const (
	Stopped  State = "stopped"
	Running  State = "running"
	Stopping State = "stopping"
	Exited   State = "exited"
)

type Status struct {
	InstanceID    string    `json:"instance_id"`
	EngineVersion string    `json:"engine_version"`
	State         State     `json:"state"`
	ExecutionID   string    `json:"execution_id,omitempty"`
	PID           int       `json:"pid,omitempty"`
	StartedAt     time.Time `json:"started_at"`
	FinishedAt    time.Time `json:"finished_at"`
	ExitCode      *int      `json:"exit_code,omitempty"`
	ExitSignal    string    `json:"exit_signal,omitempty"`
}

// APIError is an error response received from Xray Node.
type APIError struct {
	StatusCode int
	Code       string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("xray-node HTTP %d: %s", e.StatusCode, e.Code)
}

var (
	instancePattern  = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)
	executionPattern = regexp.MustCompile(`^[A-Z2-7]{26,128}$`)
)

// Client is safe for concurrent use. Create and reuse one per instance.
type Client struct {
	http     *http.Client
	baseURL  string
	instance string
}

// New builds a client for an absolute Unix socket path. It does not dial.
func New(socket, instanceID string) (*Client, error) {
	if !filepath.IsAbs(socket) || !instancePattern.MatchString(instanceID) {
		return nil, errors.New("invalid socket path or instance ID")
	}
	dialer := net.Dialer{Timeout: 2 * time.Second}
	transport := &http.Transport{
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return dialer.DialContext(ctx, "unix", socket)
		},
		MaxConnsPerHost: 8, MaxIdleConnsPerHost: 2, IdleConnTimeout: 15 * time.Second,
		ResponseHeaderTimeout: 6 * time.Second,
	}
	return &Client{
		http: &http.Client{Transport: transport, Timeout: 8 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
		baseURL:  "http://xray-node/v1/instances/" + instanceID,
		instance: instanceID,
	}, nil
}

// CloseIdleConnections releases idle sockets without interrupting active calls.
func (c *Client) CloseIdleConnections() { c.http.CloseIdleConnections() }

// Start acknowledges process creation, not readiness. On transport failure,
// read Status before deciding whether another start is appropriate.
func (c *Client) Start(ctx context.Context) (Status, error) {
	return c.requestStatus(ctx, http.MethodPost, c.baseURL+"/executions")
}

func (c *Client) Status(ctx context.Context) (Status, error) {
	return c.requestStatus(ctx, http.MethodGet, c.baseURL)
}

// Stop targets the execution returned by Start or Status. Expiry of ctx does
// not imply that the execution was not stopped.
func (c *Client) Stop(ctx context.Context, executionID string) (Status, error) {
	if !executionPattern.MatchString(executionID) {
		return Status{}, errors.New("invalid execution ID")
	}
	return c.requestStatus(ctx, http.MethodDelete, c.baseURL+"/executions/"+executionID)
}

func (c *Client) request(ctx context.Context, method, url string) ([]byte, error) {
	const maxReply = 16 << 10
	return c.requestBounded(ctx, method, url, maxReply)
}

func (c *Client) requestBounded(ctx context.Context, method, url string, maxReply int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, method, url, nil)
	if err != nil {
		return nil, err
	}
	reply, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer reply.Body.Close()
	data, err := io.ReadAll(io.LimitReader(reply.Body, maxReply+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > maxReply {
		return nil, errors.New("Xray Node reply exceeds size limit")
	}
	if reply.StatusCode != http.StatusOK {
		var body struct {
			Code string `json:"code"`
		}
		if json.Unmarshal(data, &body) != nil || body.Code == "" {
			body.Code = "unexpected_response"
		}
		return nil, &APIError{StatusCode: reply.StatusCode, Code: body.Code}
	}
	return data, nil
}

func (c *Client) requestStatus(ctx context.Context, method, url string) (Status, error) {
	data, err := c.request(ctx, method, url)
	if err != nil {
		return Status{}, err
	}
	var status Status
	if err := json.Unmarshal(data, &status); err != nil {
		return Status{}, fmt.Errorf("decode Xray Node status: %w", err)
	}
	switch status.State {
	case Stopped, Running, Stopping, Exited:
	default:
		return Status{}, errors.New("invalid Xray Node state")
	}
	if status.InstanceID != c.instance || status.EngineVersion == "" {
		return Status{}, errors.New("response does not identify the expected Xray instance")
	}
	return status, nil
}
