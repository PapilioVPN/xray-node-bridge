package grpcapi

import (
	"context"

	"github.com/PapilioVPN/xray-node-bridge/internal/contract"
	"github.com/PapilioVPN/xray-node-bridge/internal/grpcapi/nodev1"
	"google.golang.org/grpc"
)

func (c *Client) ListInbounds(ctx context.Context) (contract.HandlerTags, error) {
	value, err := c.node.ListInbounds(ctx, &nodev1.Empty{}, grpc.MaxCallRecvMsgSize(maxMessageBytes))
	return tags(ctx, value, err)
}

func (c *Client) ListOutbounds(ctx context.Context) (contract.HandlerTags, error) {
	value, err := c.node.ListOutbounds(ctx, &nodev1.Empty{}, grpc.MaxCallRecvMsgSize(maxMessageBytes))
	return tags(ctx, value, err)
}

func tags(ctx context.Context, value *nodev1.HandlerTags, err error) (contract.HandlerTags, error) {
	if err != nil {
		return contract.HandlerTags{}, decodeError(ctx, err)
	}
	names := value.GetTags()
	if names == nil {
		names = []string{}
	}
	return contract.HandlerTags{ExecutionID: value.GetExecutionId(), Tags: names}, nil
}

func (c *Client) CountInboundUsers(ctx context.Context, tag string) (contract.InboundUserCount, error) {
	value, err := c.node.CountInboundUsers(ctx, &nodev1.Tag{Tag: tag})
	if err != nil {
		return contract.InboundUserCount{}, decodeError(ctx, err)
	}
	return contract.InboundUserCount{ExecutionID: value.GetExecutionId(), InboundTag: value.GetInboundTag(),
		Count: value.GetCount()}, nil
}

func (c *Client) HasInboundUser(ctx context.Context, tag, email string) (contract.InboundMembership, error) {
	value, err := c.node.HasInboundUser(ctx, &nodev1.InboundUser{Tag: tag, Email: email})
	if err != nil {
		return contract.InboundMembership{}, decodeError(ctx, err)
	}
	return contract.InboundMembership{ExecutionID: value.GetExecutionId(), InboundTag: value.GetInboundTag(),
		Email: value.GetEmail(), Present: value.GetPresent()}, nil
}
