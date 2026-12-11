package httpapi

import (
	"context"
	"net/http"
	"net/url"
)

// AddRequest uses one object from the native routing.rules array.
// ShouldReset replaces the current rules and balancers. The default appends.

func (c *Client) ListRules(ctx context.Context) (Rules, error) {
	return Fetch[Rules](ctx, c.http, http.MethodGet, "/routing/rules", nil, NativeReplyLimit)
}

func (c *Client) Balancer(ctx context.Context, tag string) (BalancerInfo, error) {
	path := "/routing/balancer?" + url.Values{"tag": {tag}}.Encode()
	return Fetch[BalancerInfo](ctx, c.http, http.MethodGet, path, nil, NativeReplyLimit)
}

// Test asks Xray to evaluate a context without opening a data connection.
func (c *Client) TestRoute(ctx context.Context, input TestRequest) (RouteResult, error) {
	return Fetch[RouteResult](ctx, c.http, http.MethodPost, "/routing/test", input, NativeReplyLimit)
}

// AddRule modifies only the running execution. Check its rule list
// before repeating an interrupted or unconfirmed write.
func (c *Client) AddRule(ctx context.Context, input AddRequest) error {
	return NoContent(ctx, c.http, http.MethodPost, "/routing/rules", input)
}

func (c *Client) RemoveRule(ctx context.Context, tag string) error {
	return NoContent(ctx, c.http, http.MethodDelete, "/routing/rules?"+url.Values{"tag": {tag}}.Encode(), nil)
}

// OverrideBalancer clears the override if target is empty.
func (c *Client) OverrideBalancer(ctx context.Context, balancer, target string) error {
	return NoContent(ctx, c.http, http.MethodPut, "/routing/balancer", struct {
		BalancerTag string `json:"balancer_tag"`
		Target      string `json:"target"`
	}{BalancerTag: balancer, Target: target})
}
