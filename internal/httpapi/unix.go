package httpapi

import (
	"context"
	"errors"
	"net"
	"net/http"
	"path/filepath"
	"time"
)

func OpenUnix(socket string) (*http.Client, error) {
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
