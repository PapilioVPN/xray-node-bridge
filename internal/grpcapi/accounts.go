package grpcapi

import (
	"context"
	"errors"
	"io"
	"iter"

	"github.com/PapilioVPN/xray-node-bridge/internal/contract"
	"github.com/PapilioVPN/xray-node-bridge/internal/grpcapi/nodev1"
	"google.golang.org/grpc"
)

func (c *Client) Start(ctx context.Context, req contract.StartRequest) (contract.Info, error) {
	out, err := c.node.Start(ctx, encodeStart(req), grpc.MaxCallSendMsgSize(maxMessageBytes))
	return info(ctx, out, err)
}

func (c *Client) ValidateConfig(ctx context.Context, req contract.StartRequest) error {
	_, err := c.node.ValidateConfig(ctx, encodeStart(req), grpc.MaxCallSendMsgSize(maxMessageBytes))
	return decodeError(ctx, err)
}

func encodeStart(req contract.StartRequest) *nodev1.StartRequest {
	p := &nodev1.StartRequest{Config: req.Config, KeepAliveSeconds: req.KeepAlive,
		ExcludeInbounds: req.ExcludeInbounds}
	if req.Users != nil {
		p.Users = &nodev1.Users{Users: encodeUsers(req.Users)}
	}
	if req.InitialAccounts != nil {
		p.InitialAccounts = make(map[string]*nodev1.NativeAccounts, len(req.InitialAccounts))
		for tag, entries := range req.InitialAccounts {
			items := make([][]byte, len(entries))
			for i, entry := range entries {
				items[i] = entry
			}
			p.InitialAccounts[tag] = &nodev1.NativeAccounts{Json: items}
		}
	}
	return p
}

func (c *Client) SyncOne(ctx context.Context, user contract.User) (contract.Info, error) {
	out, err := c.node.SyncOne(ctx, encodeUser(user), grpc.MaxCallSendMsgSize(maxMessageBytes))
	return info(ctx, out, err)
}

func (c *Client) Replace(ctx context.Context, users []contract.User) (contract.Info, error) {
	p := &nodev1.Snapshot{}
	if users != nil {
		p.Users = &nodev1.Users{Users: encodeUsers(users)}
	}
	out, err := c.node.Replace(ctx, p, grpc.MaxCallSendMsgSize(maxMessageBytes))
	return info(ctx, out, err)
}

func (c *Client) SyncBatch(ctx context.Context, chunks iter.Seq[contract.UserChunk]) (contract.Info, error) {
	if chunks == nil {
		return contract.Info{}, errors.New("a user chunk iterator is required")
	}
	callCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	stream, err := c.node.SyncBatch(callCtx, grpc.MaxCallSendMsgSize(maxMessageBytes))
	if err != nil {
		return contract.Info{}, decodeError(ctx, err)
	}
	for chunk := range chunks {
		if err := stream.Send(&nodev1.UserChunk{Index: chunk.Index, Last: chunk.Last, Users: encodeUsers(chunk.Users)}); err != nil {
			if !errors.Is(err, io.EOF) {
				return contract.Info{}, decodeError(ctx, err)
			}
			break // Recv returns the actual gRPC status after Send returns EOF.
		}
		if chunk.Last {
			break
		}
	}
	out, err := stream.CloseAndRecv()
	return info(ctx, out, err)
}

func encodeUsers(in []contract.User) []*nodev1.User {
	out := make([]*nodev1.User, len(in))
	for i, user := range in {
		out[i] = encodeUser(user)
	}
	return out
}

func encodeUser(in contract.User) *nodev1.User {
	p := &nodev1.Proxies{}
	if x := in.Proxies.VMess; x != nil {
		p.Vmess = &nodev1.VMess{Id: x.ID}
	}
	if x := in.Proxies.VLESS; x != nil {
		p.Vless = &nodev1.VLESS{Id: x.ID, Flow: x.Flow}
	}
	if x := in.Proxies.Trojan; x != nil {
		p.Trojan = &nodev1.Trojan{Password: x.Password}
	}
	if x := in.Proxies.Shadowsocks; x != nil {
		p.Shadowsocks = &nodev1.Shadowsocks{Password: x.Password, Method: x.Method}
	}
	if x := in.Proxies.WireGuard; x != nil {
		p.Wireguard = &nodev1.WireGuard{PublicKey: x.PublicKey, PeerIps: x.PeerIPs, PreSharedKey: x.PreSharedKey}
	}
	if x := in.Proxies.Hysteria; x != nil {
		p.Hysteria = &nodev1.Hysteria{Auth: x.Auth}
	}
	if x := in.Proxies.MASQUE; x != nil {
		p.Masque = &nodev1.MASQUE{Pass: x.Pass}
	}
	return &nodev1.User{Email: in.Email, Inbounds: in.Inbounds, Proxies: p}
}
