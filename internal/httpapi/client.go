// Package httpapi implements the private HTTP management protocol.
package httpapi

import "net/http"

// Client owns one Unix HTTP connection pool.
type Client struct{ http *http.Client }

// New prepares a client without dialing.
func New(socket string) (*Client, error) {
	http, err := OpenUnix(socket)
	if err != nil {
		return nil, err
	}
	return &Client{http: http}, nil
}

func (c *Client) CloseIdleConnections() { c.http.CloseIdleConnections() }
