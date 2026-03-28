package endpoint

import (
	"context"

	"split-expense-system/group-service/internal/service"

	"github.com/go-kit/kit/endpoint"
)

type CreateGroupRequest struct {
	Name      string
	CreatedBy string
}
type CreateGroupResponse struct {
	GroupID string
}

type AddMemberRequest struct {
	GroupID     string
	UserID      string
	MemberEmail string
}
type AddMemberResponse struct {
	Success bool
}

type ListMembersRequest struct {
	GroupID string
}
type Member struct {
	UserID      string
	MemberEmail string
}

type ListMembersResponse struct {
	Members []Member
}

type GetGroupRequest struct {
	GroupID string
}
type GetGroupResponse struct {
	GroupID   string
	Name      string
	CreatedBy string
}

type Endpoints struct {
	CreateGroup endpoint.Endpoint
	AddMember   endpoint.Endpoint
	ListMembers endpoint.Endpoint
	GetGroup    endpoint.Endpoint
}

func MakeCreateGroupEndpoint(svc service.GroupService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(CreateGroupRequest)
		groupID, err := svc.CreateGroup(req.Name, req.CreatedBy)
		if err != nil {
			return nil, err
		}
		return CreateGroupResponse{GroupID: groupID}, nil
	}
}

func MakeAddMemberEndpoint(svc service.GroupService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(AddMemberRequest)
		err := svc.AddMember(req.GroupID, req.UserID, req.MemberEmail)
		if err != nil {
			return AddMemberResponse{Success: false}, err
		}
		return AddMemberResponse{Success: true}, nil
	}
}

func MakeListMembersEndpoint(svc service.GroupService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(ListMembersRequest)
		svcMembers, err := svc.ListMembers(req.GroupID)
		if err != nil {
			return nil, err
		}
		members := make([]Member, len(svcMembers))
		for i, m := range svcMembers {
			members[i] = Member{
				UserID:      m.UserID,
				MemberEmail: m.MemberEmail,
			}
		}
		return ListMembersResponse{Members: members}, nil
	}
}

func MakeGetGroupEndpoint(svc service.GroupService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(GetGroupRequest)
		group, err := svc.GetGroup(req.GroupID)
		if err != nil {
			return nil, err
		}
		return GetGroupResponse{
			GroupID:   group.ID,
			Name:      group.Name,
			CreatedBy: group.CreatedBy,
		}, nil
	}
}
