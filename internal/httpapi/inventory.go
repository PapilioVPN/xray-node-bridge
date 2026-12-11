package httpapi

import (
	"context"
	"net/http"
	"net/url"

	"github.com/PapilioVPN/xray-node-bridge/internal/contract"
)

func (c *Client) ValidateConfig(ctx context.Context, req contract.StartRequest) error {
	return NoContent(ctx, c.http, http.MethodPost, "/config/validate", req)
}

func (c *Client) ListInbounds(ctx context.Context) (contract.HandlerTags, error) {
	return Fetch[contract.HandlerTags](ctx, c.http, http.MethodGet, "/inbounds", nil, NativeReplyLimit)
}

func (c *Client) ListOutbounds(ctx context.Context) (contract.HandlerTags, error) {
	return Fetch[contract.HandlerTags](ctx, c.http, http.MethodGet, "/outbounds", nil, NativeReplyLimit)
}

func (c *Client) CountInboundUsers(ctx context.Context, tag string) (contract.InboundUserCount, error) {
	path := "/inbounds/users/count?" + url.Values{"tag": {tag}}.Encode()
	return Fetch[contract.InboundUserCount](ctx, c.http, http.MethodGet, path, nil, 16<<10)
}

func (c *Client) HasInboundUser(ctx context.Context, tag, email string) (contract.InboundMembership, error) {
	path := "/inbounds/users/membership?" + url.Values{"tag": {tag}, "email": {email}}.Encode()
	return Fetch[contract.InboundMembership](ctx, c.http, http.MethodGet, path, nil, 16<<10)
}
