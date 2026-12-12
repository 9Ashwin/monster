package usercenter

import (
	"context"
	"errors"
	"fmt"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/ashwinyue/monster/pkg/api/usercenter/v1"
	"github.com/ashwinyue/monster/pkg/observability"
)

// Interface is the subset of the usercenter API the sms service depends on.
type Interface interface {
	Auth(ctx context.Context, token string) (userID string, err error)
}

// Client is a thin wrapper around the generated usercenter gRPC client.
//
// Callers create it once at startup and pass it in; there is no package-level
// singleton or flag parsing hidden behind a constructor.
type Client struct {
	conn   *grpc.ClientConn
	client v1.UserCenterClient
}

// New dials the usercenter gRPC endpoint. The connection is lazy, so this does
// not block on the server being ready.
func New(addr string) (*Client, error) {
	if addr == "" {
		return nil, errors.New("usercenter: empty address")
	}
	conn, err := grpc.NewClient(addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithChainUnaryInterceptor(observability.UnaryClientInterceptor()),
	)
	if err != nil {
		return nil, fmt.Errorf("usercenter: dial %s: %w", addr, err)
	}
	return &Client{conn: conn, client: v1.NewUserCenterClient(conn)}, nil
}

// Close releases the underlying connection.
func (c *Client) Close() error {
	return c.conn.Close()
}

// Auth verifies a bearer token and returns the user it belongs to.
func (c *Client) Auth(ctx context.Context, token string) (string, error) {
	resp, err := c.client.Authorize(ctx, &v1.AuthzRequest{Token: token})
	if err != nil {
		return "", err
	}
	if resp.GetUserId() == "" {
		return "", errors.New("usercenter: empty user id")
	}
	return resp.GetUserId(), nil
}
