package bridge

import "context"

// ValidateConfig checks a prepared configuration without starting or replacing
// an execution. A successful result does not guarantee that listener ports are free.
func (c *Client) ValidateConfig(ctx context.Context, req StartRequest) error {
	return c.api.ValidateConfig(ctx, req)
}

// ListInbounds returns the active native inbound tags in unspecified order.
func (c *Client) ListInbounds(ctx context.Context) (HandlerTags, error) {
	return c.api.ListInbounds(ctx)
}

// ListOutbounds returns the active native outbound tags in unspecified order.
func (c *Client) ListOutbounds(ctx context.Context) (HandlerTags, error) {
	return c.api.ListOutbounds(ctx)
}

// CountInboundUsers counts native accounts registered on the inbound.
func (c *Client) CountInboundUsers(ctx context.Context, tag string) (InboundUserCount, error) {
	return c.api.CountInboundUsers(ctx, tag)
}

// HasInboundUser checks exact native membership without returning credentials.
func (c *Client) HasInboundUser(ctx context.Context, tag, email string) (InboundMembership, error) {
	return c.api.HasInboundUser(ctx, tag, email)
}
