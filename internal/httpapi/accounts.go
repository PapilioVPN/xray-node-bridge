package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"iter"
	"net/http"
)

// SyncOne changes a single account without restarting the managed Xray.
// Assignments left out of user.Inbounds are removed. A failed operation may
// already have applied to a subset of the managed inbounds.
func (c *Client) SyncOne(ctx context.Context, user User) (Info, error) {
	return RequestInfo(ctx, c.http, http.MethodPut, "/user", user)
}

// Replace changes the authoritative managed snapshot and waits for the
// replacement execution. Pass a non-nil empty slice to clear the set.
// A lost response after admission does not cancel the operation.
func (c *Client) Replace(ctx context.Context, users []User) (Info, error) {
	return RequestInfo(ctx, c.http, http.MethodPut, "/users", struct {
		Users []User `json:"users"`
	}{Users: users})
}

// UserChunk is part of an indexed, non-authoritative live account update.

// SyncBatch streams indexed chunks through the first Last chunk.
// The server applies nothing until it validates the complete set of chunks.
// Once the live update begins, unrelated users and the execution are kept,
// but changes to individual inbounds can succeed or fail independently.
// An iterator that blocks producing a chunk should observe ctx.
func (c *Client) SyncBatch(ctx context.Context, chunks iter.Seq[UserChunk]) (Info, error) {
	if chunks == nil {
		return Info{}, errors.New("a user chunk iterator is required")
	}
	body, writer := io.Pipe()
	defer body.Close()
	go func() {
		defer writer.Close()
		enc := json.NewEncoder(writer)
		for chunk := range chunks {
			if err := ctx.Err(); err != nil {
				_ = writer.CloseWithError(err)
				return
			}
			if err := enc.Encode(chunk); err != nil {
				_ = writer.CloseWithError(err)
				return
			}
			if chunk.Last {
				return
			}
		}
	}()
	resp, err := RequestBody(ctx, c.http, http.MethodPut, "/users/chunks", body, "application/x-ndjson", http.StatusOK)
	if err != nil {
		return Info{}, err
	}
	return ReadInfo(resp)
}
