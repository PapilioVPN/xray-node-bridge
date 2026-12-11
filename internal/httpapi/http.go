package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

func Request(ctx context.Context, client *http.Client, method, path string, input any, want int) (*http.Response, error) {
	var body io.Reader
	if input != nil {
		data, err := json.Marshal(input)
		if err != nil {
			return nil, fmt.Errorf("encode Xray Node request: %w", err)
		}
		body = bytes.NewReader(data)
	}
	return RequestBody(ctx, client, method, path, body, "application/json", want)
}

func RequestBody(ctx context.Context, client *http.Client, method, path string, body io.Reader, contentType string, want int) (*http.Response, error) {
	if client == nil {
		return nil, errors.New("Node HTTP client is required")
	}
	req, err := http.NewRequestWithContext(ctx, method, "http://node/v1"+path, body)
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
		if err := decodeSmall(r.Body, &result); err != nil || result.Code == "" {
			result.Code = "unexpected_response"
		}
		return nil, &Error{Status: r.StatusCode, Code: result.Code}
	}
	return r, nil
}

func decodeSmall(input io.Reader, dst any) error {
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
const NativeReplyLimit = 512 << 20

func Fetch[T any](ctx context.Context, c *http.Client, method, path string, body any, limit int64) (T, error) {
	var result T
	r, err := Request(ctx, c, method, path, body, http.StatusOK)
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

func NoContent(ctx context.Context, c *http.Client, method, path string, input any) error {
	resp, err := Request(ctx, c, method, path, input, http.StatusNoContent)
	if err != nil {
		return err
	}
	return resp.Body.Close()
}

func RequestInfo(ctx context.Context, c *http.Client, method, path string, input any) (Info, error) {
	resp, err := Request(ctx, c, method, path, input, http.StatusOK)
	if err != nil {
		return Info{}, err
	}
	return ReadInfo(resp)
}

func ReadInfo(r *http.Response) (Info, error) {
	var info Info
	defer r.Body.Close()
	if err := decodeSmall(r.Body, &info); err != nil {
		return Info{}, fmt.Errorf("decode Xray Node state: %w", err)
	}
	if info.NodeVersion == "" || (info.Started && (info.CoreVersion == "" || info.ExecutionID == "")) {
		return Info{}, errors.New("incomplete Xray Node state")
	}
	return info, nil
}
