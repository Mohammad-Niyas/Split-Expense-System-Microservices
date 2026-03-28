package grpc

import (
	"context"

	"split-expense-system/expense-service/internal/auth"
	"split-expense-system/expense-service/internal/endpoint"
	pb "split-expense-system/proto"

	"github.com/go-kit/kit/transport/grpc"
)

type grpcServer struct {
	pb.UnimplementedExpenseServiceServer
	addExpense grpc.Handler
	getBalance grpc.Handler
}

func NewGRPCServer(endpoints endpoint.Endpoints) pb.ExpenseServiceServer {
	return &grpcServer{
		addExpense: grpc.NewServer(endpoints.AddExpense, decodeAddExpenseRequest, encodeAddExpenseResponse),
		getBalance: grpc.NewServer(endpoints.GetBalance, decodeGetBalanceRequest, encodeGetBalanceResponse),
	}
}

func (s *grpcServer) AddExpense(ctx context.Context, req *pb.AddExpenseRequest) (*pb.AddExpenseResponse, error) {
	userID, err := auth.ExtractUserID(ctx)
	if err != nil {
		return nil, err
	}

	req.PaidBy = userID

	_, resp, err := s.addExpense.ServeGRPC(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp.(*pb.AddExpenseResponse), nil
}

func (s *grpcServer) GetBalance(ctx context.Context, req *pb.GetBalanceRequest) (*pb.GetBalanceResponse, error) {
	_, err := auth.ExtractUserID(ctx)
	if err != nil {
		return nil, err
	}

	_, resp, err := s.getBalance.ServeGRPC(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp.(*pb.GetBalanceResponse), nil
}

func decodeAddExpenseRequest(_ context.Context, grpcReq interface{}) (interface{}, error) {
	req := grpcReq.(*pb.AddExpenseRequest)
	return endpoint.AddExpenseRequest{
		GroupID:      req.GroupId,
		PaidBy:       req.PaidBy,
		Amount:       req.Amount,
		Description:  req.Description,
		SplitType:    req.SplitType,
		SplitDetails: req.SplitDetails,
	}, nil
}

func encodeAddExpenseResponse(_ context.Context, resp interface{}) (interface{}, error) {
	r := resp.(endpoint.AddExpenseResponse)
	return &pb.AddExpenseResponse{Success: r.Success}, nil
}

func decodeGetBalanceRequest(_ context.Context, grpcReq interface{}) (interface{}, error) {
	req := grpcReq.(*pb.GetBalanceRequest)
	return endpoint.GetBalanceRequest{
		GroupID: req.GroupId,
	}, nil
}

func encodeGetBalanceResponse(_ context.Context, resp interface{}) (interface{}, error) {
	r := resp.(endpoint.GetBalanceResponse)
	balances := make([]*pb.Balance, len(r.Balances))
	for i, b := range r.Balances {
		balances[i] = &pb.Balance{
			FromUser: b.FromUser,
			ToUser:   b.ToUser,
			Amount:   b.Amount,
		}
	}
	return &pb.GetBalanceResponse{Balances: balances}, nil
}
