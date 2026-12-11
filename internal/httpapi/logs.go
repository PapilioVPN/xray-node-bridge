package httpapi

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

type Stream struct {
	body    io.ReadCloser
	scanner *bufio.Scanner
}

// Open opens the current managed core's stream. It follows automatic repair.
// The caller closes it when finished.
func (c *Client) OpenLogs(ctx context.Context) (LogStream, error) {
	r, err := Request(ctx, c.http, http.MethodGet, "/logs", nil, http.StatusOK)
	if err != nil {
		return nil, err
	}
	if r.Header.Get("Content-Type") != "application/x-ndjson" {
		r.Body.Close()
		return nil, errors.New("unexpected Xray Node log format")
	}
	scanner := bufio.NewScanner(r.Body)
	scanner.Buffer(nil, 128<<10)
	return &Stream{body: r.Body, scanner: scanner}, nil
}

// Next returns the next record, io.EOF at the end of the stream, or an error
// on a truncated stream. It must not be used by concurrent readers.
func (l *Stream) Next() (Record, error) {
	if !l.scanner.Scan() {
		if err := l.scanner.Err(); err != nil {
			return Record{}, err
		}
		return Record{}, io.ErrUnexpectedEOF
	}
	var frame struct {
		Record
		Code string `json:"code"`
		End  bool   `json:"end"`
	}
	if err := json.Unmarshal(l.scanner.Bytes(), &frame); err != nil {
		return Record{}, err
	}
	if frame.End {
		return Record{}, io.EOF
	}
	if frame.Code != "" {
		return Record{}, &Error{Status: http.StatusOK, Code: frame.Code}
	}
	if frame.Sequence == 0 {
		return Record{}, errors.New("invalid Xray Node log record")
	}
	return frame.Record, nil
}

func (l *Stream) Close() error { return l.body.Close() }
