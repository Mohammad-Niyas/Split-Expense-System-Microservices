package group

import (
	"context"
	"log"

	pb "split-expense-system/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Client struct {
	conn   *grpc.ClientConn
	client pb.GroupServiceClient
}

func NewClient(addr string) (*Client, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}

	return &Client{
		conn:   conn,
		client: pb.NewGroupServiceClient(conn),
	}, nil
}

func (c *Client) Close() error {
	return c.conn.Close()
}

func (c *Client) ListMembers(ctx context.Context, groupID string) ([]string, error) {
	req := &pb.ListMembersRequest{GroupId: groupID}
	resp, err := c.client.ListMembers(ctx, req)
	if err != nil {
		log.Printf("Error calling ListMembers: %v", err)
		return nil, err
	}

	members := make([]string, len(resp.Members))
	for i, m := range resp.Members {
		members[i] = m.UserId
	}

	return members, nil
}

func (c *Client) GetGroup(ctx context.Context, groupID string) (*pb.GetGroupResponse, error) {
	req := &pb.GetGroupRequest{GroupId: groupID}
	return c.client.GetGroup(ctx, req)
}
