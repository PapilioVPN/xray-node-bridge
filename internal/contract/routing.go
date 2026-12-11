package contract

import "encoding/json"

type Rule struct {
	RuleTag     string `json:"rule_tag"`
	OutboundTag string `json:"outbound_tag"`
}

type Rules struct {
	ExecutionID string `json:"execution_id"`
	Rules       []Rule `json:"rules"`
}

type BalancerInfo struct {
	ExecutionID     string   `json:"execution_id"`
	OverrideTarget  string   `json:"override_target"`
	PrincipleTarget []string `json:"principle_target"`
}

type TestRequest struct {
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
	Network           string   `json:"network,omitempty"`
	TargetDomain      string   `json:"target_domain"`
}

type AddRequest struct {
	Rule        json.RawMessage `json:"rule"`
	ShouldReset bool            `json:"should_reset"`
}
