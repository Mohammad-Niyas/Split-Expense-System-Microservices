package grpc

import (
	"context"

	"split-expense-system/auth-service/internal/endpoint"
	pb "split-expense-system/proto"

	"github.com/go-kit/kit/transport/grpc"
)

type grpcServer struct {
	pb.UnimplementedAuthServiceServer
	signup grpc.Handler
	login  grpc.Handler
}

func NewGRPCServer(endpoints endpoint.Endpoints) pb.AuthServiceServer {
	return &grpcServer{
		signup: grpc.NewServer(endpoints.Signup, decodeSignupRequest, encodeSignupResponse),
		login:  grpc.NewServer(endpoints.Login, decodeLoginRequest, encodeLoginResponse),
	}
}

func (s *grpcServer) Signup(ctx context.Context, req *pb.SignupRequest) (*pb.SignupResponse, error) {
	_, resp, err := s.signup.ServeGRPC(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp.(*pb.SignupResponse), nil
}

func (s *grpcServer) Login(ctx context.Context, req *pb.LoginRequest) (*pb.LoginResponse, error) {
	_, resp, err := s.login.ServeGRPC(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp.(*pb.LoginResponse), nil
}

func decodeSignupRequest(_ context.Context, grpcReq interface{}) (interface{}, error) {
	req := grpcReq.(*pb.SignupRequest)
	id := ""
	return endpoint.SignupRequest{Id: id, Email: req.Email, Password: req.Password}, nil
}

func encodeSignupResponse(_ context.Context, resp interface{}) (interface{}, error) {
	r := resp.(endpoint.SignupResponse)
	return &pb.SignupResponse{Status: r.Status}, nil
}

func decodeLoginRequest(_ context.Context, grpcReq interface{}) (interface{}, error) {
	req := grpcReq.(*pb.LoginRequest)
	return endpoint.LoginRequest{Email: req.Email, Password: req.Password}, nil
}

func encodeLoginResponse(_ context.Context, resp interface{}) (interface{}, error) {
	r := resp.(endpoint.LoginResponse)
	return &pb.LoginResponse{Token: r.Token}, nil
}
