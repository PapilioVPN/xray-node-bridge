package xraynode

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
)

type RoutingRule struct {
	RuleTag     string `json:"rule_tag"`
	OutboundTag string `json:"outbound_tag"`
}

type RoutingRules struct {
	ExecutionID string        `json:"execution_id"`
	Rules       []RoutingRule `json:"rules"`
}

type BalancerInfo struct {
	ExecutionID     string   `json:"execution_id"`
	OverrideTarget  string   `json:"override_target"`
	PrincipleTarget []string `json:"principle_target"`
}

type TestRouteRequest struct {
	InboundTag     string            `json:"inbound_tag"`
	Network        string            `json:"network"`
	TargetIP       string            `json:"target_ip"`
	TargetDomain   string            `json:"target_domain"`
	TargetPort     uint32            `json:"target_port"`
	Protocol       string            `json:"protocol"`
	User           string            `json:"user"`
	Attributes     map[string]string `json:"attributes"`
	FieldSelectors []string          `json:"field_selectors"`
	PublishResult  bool              `json:"publish_result"`
}

type RouteResult struct {
	ExecutionID       string   `json:"execution_id"`
	OutboundTag       string   `json:"outbound_tag"`
	OutboundGroupTags []string `json:"outbound_group_tags"`
	InboundTag        string   `json:"inbound_tag"`
	Network           string   `json:"network"`
	TargetDomain      string   `json:"target_domain"`
}

// AddRoutingRuleRequest uses one object from the native routing.rules array.
// ShouldReset replaces the current rules and balancers. The default appends.
type AddRoutingRuleRequest struct {
	Rule        json.RawMessage `json:"rule"`
	ShouldReset bool            `json:"should_reset"`
}

func (c *Client) ListRoutingRules(ctx context.Context) (RoutingRules, error) {
	return fetch[RoutingRules](ctx, c, http.MethodGet, "/routing/rules", nil, maxNativeJSONReply)
}

func (c *Client) GetBalancerInfo(ctx context.Context, tag string) (BalancerInfo, error) {
	path := "/routing/balancer?" + url.Values{"tag": {tag}}.Encode()
	return fetch[BalancerInfo](ctx, c, http.MethodGet, path, nil, maxNativeJSONReply)
}

// TestRoute asks Xray to evaluate a context without opening a data connection.
func (c *Client) TestRoute(ctx context.Context, input TestRouteRequest) (RouteResult, error) {
	return fetch[RouteResult](ctx, c, http.MethodPost, "/routing/test", input, maxNativeJSONReply)
}

// AddRoutingRule modifies only the running execution. Check its rule list
// before repeating an interrupted or unconfirmed write.
func (c *Client) AddRoutingRule(ctx context.Context, input AddRoutingRuleRequest) error {
	return c.writeRouting(ctx, http.MethodPost, "/routing/rules", input)
}

func (c *Client) RemoveRoutingRule(ctx context.Context, tag string) error {
	return c.writeRouting(ctx, http.MethodDelete, "/routing/rules?"+url.Values{"tag": {tag}}.Encode(), nil)
}

// OverrideBalancerTarget clears the override if target is empty.
func (c *Client) OverrideBalancerTarget(ctx context.Context, balancer, target string) error {
	return c.writeRouting(ctx, http.MethodPut, "/routing/balancer", struct {
		BalancerTag string `json:"balancer_tag"`
		Target      string `json:"target"`
	}{BalancerTag: balancer, Target: target})
}

func (c *Client) writeRouting(ctx context.Context, method, path string, input any) error {
	r, err := c.call(ctx, method, path, input, http.StatusNoContent)
	if err != nil {
		return err
	}
	return r.Body.Close()
}
