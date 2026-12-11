package grpcapi

import (
	"context"
	"errors"

	"github.com/PapilioVPN/xray-node-bridge/internal/contract"
	"github.com/PapilioVPN/xray-node-bridge/internal/grpcapi/nodev1"
	"google.golang.org/grpc"
)

type logStream struct {
	ctx    context.Context
	cancel context.CancelFunc
	reader grpc.ServerStreamingClient[nodev1.LogRecord]
}

func (c *Client) OpenLogs(ctx context.Context) (contract.LogStream, error) {
	streamCtx, cancel := context.WithCancel(ctx)
	reader, err := c.node.OpenLogs(streamCtx, &nodev1.Empty{})
	if err != nil {
		cancel()
		return nil, decodeError(ctx, err)
	}
	headers, err := reader.Header()
	if err == nil && len(headers.Get("xray-node-logs")) == 0 {
		// Trailers-only failures are observed by Recv rather than Header.
		_, err = reader.Recv()
		if err == nil {
			err = errors.New("missing Xray Node log stream acknowledgement")
		}
	}
	if err != nil {
		cancel()
		return nil, decodeError(ctx, err)
	}
	return &logStream{ctx: streamCtx, cancel: cancel, reader: reader}, nil
}

func (s *logStream) Next() (contract.Record, error) {
	p, err := s.reader.Recv()
	if err != nil {
		return contract.Record{}, decodeError(s.ctx, err)
	}
	if p.GetSequence() == 0 {
		return contract.Record{}, errors.New("invalid Xray Node log record")
	}
	return contract.Record{Sequence: p.GetSequence(), Detail: p.GetDetail()}, nil
}

func (s *logStream) Close() error {
	s.cancel()
	return nil
}
