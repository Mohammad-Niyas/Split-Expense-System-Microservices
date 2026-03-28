package endpoint

import (
	"context"

	"split-expense-system/auth-service/internal/service"

	"github.com/go-kit/kit/endpoint"
)

type SignupRequest struct {
	Id       string
	Email    string
	Password string
}
type SignupResponse struct {
	Status string
}

type LoginRequest struct {
	Email    string
	Password string
}
type LoginResponse struct {
	Token string
}

type Endpoints struct {
	Signup endpoint.Endpoint
	Login  endpoint.Endpoint
}

func MakeSignupEndpoint(svc service.AuthService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(SignupRequest)
		var err error

		if req.Id != "" {
			err = svc.Signup(req.Id, req.Email, req.Password)
		} else {
			_, err = svc.SignupWithEmail(req.Email, req.Password)
		}

		if err != nil {
			return SignupResponse{Status: "FAILED"}, err
		}
		return SignupResponse{Status: "SUCCESS"}, nil
	}
}

func MakeLoginEndpoint(svc service.AuthService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(LoginRequest)
		token, err := svc.Login(req.Email, req.Password)
		if err != nil {
			return nil, err
		}
		return LoginResponse{Token: token}, nil
	}
}
