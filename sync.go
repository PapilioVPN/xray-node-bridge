package xraynode

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"iter"
	"net/http"
)

// SyncUser changes a single account without restarting the managed Xray.
// Assignments left out of user.Inbounds are removed. A failed operation may
// already have applied to a subset of the managed inbounds.
func (c *Client) SyncUser(ctx context.Context, user User) (Info, error) {
	var result Info
	err := c.info(ctx, http.MethodPut, "/user", user, &result)
	return result, err
}

// SyncUsers replaces all managed accounts and waits for the replacement Xray
// process. Pass an explicit empty slice to clear the managed set. A lost
// response after admission does not cancel the operation.
func (c *Client) SyncUsers(ctx context.Context, users []User) (Info, error) {
	var result Info
	err := c.info(ctx, http.MethodPut, "/users", struct {
		Users []User `json:"users"`
	}{Users: users}, &result)
	return result, err
}

// UserChunk is part of an indexed, non-authoritative live account update.
type UserChunk struct {
	Index uint64 `json:"index"`
	Last  bool   `json:"last"`
	Users []User `json:"users"`
}

// SyncUsersChunked streams indexed chunks through the first Last chunk.
// The server applies nothing until it validates the complete set of chunks.
// Once the live update begins, unrelated users and the execution are kept,
// but changes to individual inbounds can succeed or fail independently.
// An iterator that blocks producing a chunk should observe ctx.
func (c *Client) SyncUsersChunked(ctx context.Context, chunks iter.Seq[UserChunk]) (Info, error) {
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
	resp, err := requestBody(ctx, c.http, http.MethodPut, "http://xray-node/v1/users/chunks", body, "application/x-ndjson", http.StatusOK)
	if err != nil {
		return Info{}, err
	}
	var info Info
	err = readInfo(resp, &info)
	return info, err
}
