package grpcapi

import (
	"context"

	"github.com/PapilioVPN/xray-node-bridge/internal/contract"
	"github.com/PapilioVPN/xray-node-bridge/internal/grpcapi/nodev1"
	"google.golang.org/grpc"
)

func (c *Client) ListRules(ctx context.Context) (contract.Rules, error) {
	out, err := c.node.ListRules(ctx, &nodev1.Empty{}, grpc.MaxCallRecvMsgSize(maxMessageBytes))
	if err != nil {
		return contract.Rules{}, decodeError(ctx, err)
	}
	rules := make([]contract.Rule, len(out.GetRules()))
	for i, r := range out.GetRules() {
		rules[i] = contract.Rule{OutboundTag: r.GetOutboundTag(), RuleTag: r.GetRuleTag()}
	}
	return contract.Rules{ExecutionID: out.GetExecutionId(), Rules: rules}, nil
}

func (c *Client) Balancer(ctx context.Context, tag string) (contract.BalancerInfo, error) {
	out, err := c.node.Balancer(ctx, &nodev1.Tag{Tag: tag}, grpc.MaxCallRecvMsgSize(maxMessageBytes))
	if err != nil {
		return contract.BalancerInfo{}, decodeError(ctx, err)
	}
	return contract.BalancerInfo{ExecutionID: out.GetExecutionId(), OverrideTarget: out.GetOverrideTarget(),
		PrincipleTarget: out.GetPrincipleTarget()}, nil
}

func (c *Client) TestRoute(ctx context.Context, req contract.TestRequest) (contract.RouteResult, error) {
	p := &nodev1.TestRequest{InboundTag: req.InboundTag, Network: req.Network, TargetIp: req.TargetIP,
		TargetDomain: req.TargetDomain, TargetPort: req.TargetPort, Protocol: req.Protocol, User: req.User,
		Attributes: req.Attributes, FieldSelectors: req.FieldSelectors, PublishResult: req.PublishResult}
	out, err := c.node.TestRoute(ctx, p, grpc.MaxCallSendMsgSize(maxMessageBytes), grpc.MaxCallRecvMsgSize(maxMessageBytes))
	if err != nil {
		return contract.RouteResult{}, decodeError(ctx, err)
	}
	return contract.RouteResult{ExecutionID: out.GetExecutionId(), OutboundTag: out.GetOutboundTag(),
		OutboundGroupTags: out.GetOutboundGroupTags(), InboundTag: out.GetInboundTag(), Network: out.GetNetwork(),
		TargetDomain: out.GetTargetDomain()}, nil
}

func (c *Client) AddRule(ctx context.Context, req contract.AddRequest) error {
	_, err := c.node.AddRule(ctx, &nodev1.AddRequest{Rule: req.Rule, ShouldReset: req.ShouldReset},
		grpc.MaxCallSendMsgSize(maxMessageBytes))
	return decodeError(ctx, err)
}

func (c *Client) RemoveRule(ctx context.Context, tag string) error {
	_, err := c.node.RemoveRule(ctx, &nodev1.Tag{Tag: tag})
	return decodeError(ctx, err)
}

func (c *Client) OverrideBalancer(ctx context.Context, balancer, target string) error {
	_, err := c.node.OverrideBalancer(ctx, &nodev1.OverrideRequest{BalancerTag: balancer, Target: target})
	return decodeError(ctx, err)
}
