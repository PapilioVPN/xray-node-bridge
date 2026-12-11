package grpcapi

import (
	"context"
	"errors"

	"github.com/PapilioVPN/xray-node-bridge/internal/contract"
	"github.com/PapilioVPN/xray-node-bridge/internal/grpcapi/nodev1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const maxMessageBytes = 64 << 20

type Client struct {
	node nodev1.NodeClient
}

func New(conn grpc.ClientConnInterface) (*Client, error) {
	if conn == nil {
		return nil, errors.New("Node gRPC connection is required")
	}
	return &Client{node: nodev1.NewNodeClient(conn)}, nil
}

func decodeError(ctx context.Context, err error) error {
	if err == nil {
		return nil
	}
	s, ok := status.FromError(err)
	if !ok {
		return err
	}
	for _, d := range s.Details() {
		if f, ok := d.(*nodev1.Failure); ok {
			return contract.RemoteError(int(f.GetHttpStatus()), f.GetReason(), err)
		}
	}
	if ctx.Err() != nil && (s.Code() == codes.Canceled || s.Code() == codes.DeadlineExceeded) {
		return errors.Join(ctx.Err(), err)
	}
	return err
}

func info(ctx context.Context, p *nodev1.Execution, err error) (contract.Info, error) {
	if err != nil {
		return contract.Info{}, decodeError(ctx, err)
	}
	out := contract.Info{Started: p.GetStarted(), NodeVersion: p.GetNodeVersion(), CoreVersion: p.GetCoreVersion(),
		ExecutionID: p.GetExecutionId()}
	if out.NodeVersion == "" || (out.Started && (out.CoreVersion == "" || out.ExecutionID == "")) {
		return contract.Info{}, errors.New("incomplete Xray Node state")
	}
	return out, nil
}

func (c *Client) Info(ctx context.Context) (contract.Info, error) {
	p, err := c.node.Info(ctx, &nodev1.Empty{})
	return info(ctx, p, err)
}

func (c *Client) Stop(ctx context.Context) error {
	_, err := c.node.Stop(ctx, &nodev1.Empty{})
	return decodeError(ctx, err)
}
