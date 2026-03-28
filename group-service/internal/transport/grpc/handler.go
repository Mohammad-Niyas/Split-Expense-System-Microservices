package grpc

import (
	"context"

	"split-expense-system/group-service/internal/auth"
	"split-expense-system/group-service/internal/endpoint"
	pb "split-expense-system/proto"

	"github.com/go-kit/kit/transport/grpc"
)

type grpcServer struct {
	pb.UnimplementedGroupServiceServer
	createGroup grpc.Handler
	addMember   grpc.Handler
	listMembers grpc.Handler
	getGroup    grpc.Handler
}

func NewGRPCServer(endpoints endpoint.Endpoints) pb.GroupServiceServer {
	return &grpcServer{
		createGroup: grpc.NewServer(endpoints.CreateGroup, decodeCreateGroupRequest, encodeCreateGroupResponse),
		addMember:   grpc.NewServer(endpoints.AddMember, decodeAddMemberRequest, encodeAddMemberResponse),
		listMembers: grpc.NewServer(endpoints.ListMembers, decodeListMembersRequest, encodeListMembersResponse),
		getGroup:    grpc.NewServer(endpoints.GetGroup, decodeGetGroupRequest, encodeGetGroupResponse),
	}
}

func (s *grpcServer) CreateGroup(ctx context.Context, req *pb.CreateGroupRequest) (*pb.CreateGroupResponse, error) {
	userID, err := auth.ExtractUserID(ctx)
	if err != nil {
		return nil, err
	}

	_, resp, err := s.createGroup.ServeGRPC(ctx, endpoint.CreateGroupRequest{
		Name:      req.Name,
		CreatedBy: userID,
	})
	if err != nil {
		return nil, err
	}
	return resp.(*pb.CreateGroupResponse), nil
}

func (s *grpcServer) AddMember(ctx context.Context, req *pb.AddMemberRequest) (*pb.AddMemberResponse, error) {
	_, err := auth.ExtractUserID(ctx)
	if err != nil {
		return nil, err
	}

	_, resp, err := s.addMember.ServeGRPC(ctx, endpoint.AddMemberRequest{
		GroupID:     req.GroupId,
		UserID:      req.UserId,
		MemberEmail: req.MemberEmail,
	})
	if err != nil {
		return nil, err
	}
	return resp.(*pb.AddMemberResponse), nil
}

func (s *grpcServer) ListMembers(ctx context.Context, req *pb.ListMembersRequest) (*pb.ListMembersResponse, error) {
	_, err := auth.ExtractUserID(ctx)
	if err != nil {
		return nil, err
	}

	_, resp, err := s.listMembers.ServeGRPC(ctx, endpoint.ListMembersRequest{
		GroupID: req.GroupId,
	})
	if err != nil {
		return nil, err
	}
	return resp.(*pb.ListMembersResponse), nil
}

func (s *grpcServer) GetGroup(ctx context.Context, req *pb.GetGroupRequest) (*pb.GetGroupResponse, error) {
	_, err := auth.ExtractUserID(ctx)
	if err != nil {
		return nil, err
	}

	_, resp, err := s.getGroup.ServeGRPC(ctx, endpoint.GetGroupRequest{
		GroupID: req.GroupId,
	})
	if err != nil {
		return nil, err
	}
	return resp.(*pb.GetGroupResponse), nil
}

func decodeCreateGroupRequest(_ context.Context, grpcReq interface{}) (interface{}, error) {
	req := grpcReq.(endpoint.CreateGroupRequest)
	return req, nil
}

func encodeCreateGroupResponse(_ context.Context, resp interface{}) (interface{}, error) {
	r := resp.(endpoint.CreateGroupResponse)
	return &pb.CreateGroupResponse{GroupId: r.GroupID}, nil
}

func decodeAddMemberRequest(_ context.Context, grpcReq interface{}) (interface{}, error) {
	req := grpcReq.(endpoint.AddMemberRequest)
	return req, nil
}

func encodeAddMemberResponse(_ context.Context, resp interface{}) (interface{}, error) {
	r := resp.(endpoint.AddMemberResponse)
	return &pb.AddMemberResponse{Success: r.Success}, nil
}

func decodeListMembersRequest(_ context.Context, grpcReq interface{}) (interface{}, error) {
	req := grpcReq.(endpoint.ListMembersRequest)
	return req, nil
}

func encodeListMembersResponse(_ context.Context, resp interface{}) (interface{}, error) {
	r := resp.(endpoint.ListMembersResponse)
	members := make([]*pb.Member, len(r.Members))
	for i, m := range r.Members {
		members[i] = &pb.Member{
			UserId:      m.UserID,
			MemberEmail: m.MemberEmail,
		}
	}
	return &pb.ListMembersResponse{Members: members}, nil
}

func decodeGetGroupRequest(_ context.Context, grpcReq interface{}) (interface{}, error) {
	req := grpcReq.(endpoint.GetGroupRequest)
	return req, nil
}

func encodeGetGroupResponse(_ context.Context, resp interface{}) (interface{}, error) {
	r := resp.(endpoint.GetGroupResponse)
	return &pb.GetGroupResponse{
		GroupId:   r.GroupID,
		Name:      r.Name,
		CreatedBy: r.CreatedBy,
	}, nil
}
