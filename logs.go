package xraynode

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

type Log struct {
	Sequence uint64 `json:"sequence"`
	Detail   string `json:"detail"`
}

type Logs struct {
	body    io.ReadCloser
	scanner *bufio.Scanner
}

// Logs opens the current managed core's stream. It follows automatic repair.
// The caller closes it when finished.
func (c *Client) Logs(ctx context.Context) (*Logs, error) {
	r, err := c.call(ctx, http.MethodGet, "/logs", nil, http.StatusOK)
	if err != nil {
		return nil, err
	}
	if r.Header.Get("Content-Type") != "application/x-ndjson" {
		r.Body.Close()
		return nil, errors.New("unexpected Xray Node log format")
	}
	scanner := bufio.NewScanner(r.Body)
	scanner.Buffer(nil, 128<<10)
	return &Logs{body: r.Body, scanner: scanner}, nil
}

// Next returns the next record, io.EOF at the end of the stream, or an error
// on a truncated stream. It must not be used by concurrent readers.
func (l *Logs) Next() (Log, error) {
	if !l.scanner.Scan() {
		if err := l.scanner.Err(); err != nil {
			return Log{}, err
		}
		return Log{}, io.ErrUnexpectedEOF
	}
	var frame struct {
		Log
		Code string `json:"code"`
		End  bool   `json:"end"`
	}
	if err := json.Unmarshal(l.scanner.Bytes(), &frame); err != nil {
		return Log{}, err
	}
	if frame.End {
		return Log{}, io.EOF
	}
	if frame.Code != "" {
		return Log{}, &APIError{Status: http.StatusOK, Code: frame.Code}
	}
	if frame.Sequence == 0 {
		return Log{}, errors.New("invalid Xray Node log record")
	}
	return frame.Log, nil
}

func (l *Logs) Close() error { return l.body.Close() }
