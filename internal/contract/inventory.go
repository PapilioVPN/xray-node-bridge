package contract

type HandlerTags struct {
	ExecutionID string   `json:"execution_id"`
	Tags        []string `json:"tags"`
}

type InboundUserCount struct {
	ExecutionID string `json:"execution_id"`
	InboundTag  string `json:"inbound_tag"`
	Count       int64  `json:"count,string"`
}

type InboundMembership struct {
	ExecutionID string `json:"execution_id"`
	InboundTag  string `json:"inbound_tag"`
	Email       string `json:"email"`
	Present     bool   `json:"present"`
}
