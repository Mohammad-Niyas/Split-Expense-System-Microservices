package endpoint

import (
	"context"

	"split-expense-system/expense-service/internal/service"

	"github.com/go-kit/kit/endpoint"
)

type AddExpenseRequest struct {
	GroupID      string
	PaidBy       string
	Amount       float64
	Description  string
	SplitType    string
	SplitDetails map[string]float64
}
type AddExpenseResponse struct {
	Success bool
}

type GetBalanceRequest struct {
	GroupID string
}
type GetBalanceResponse struct {
	Balances []BalanceItem
}

type BalanceItem struct {
	FromUser string
	ToUser   string
	Amount   float64
}

type Endpoints struct {
	AddExpense endpoint.Endpoint
	GetBalance endpoint.Endpoint
}

func MakeAddExpenseEndpoint(svc service.ExpenseService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(AddExpenseRequest)
		err := svc.AddExpense(ctx, req.GroupID, req.PaidBy, req.Amount, req.Description, req.SplitType, req.SplitDetails)
		if err != nil {
			return AddExpenseResponse{Success: false}, err
		}
		return AddExpenseResponse{Success: true}, nil
	}
}

func MakeGetBalanceEndpoint(svc service.ExpenseService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(GetBalanceRequest)
		balances, err := svc.GetBalance(req.GroupID)
		if err != nil {
			return nil, err
		}

		items := make([]BalanceItem, len(balances))
		for i, b := range balances {
			items[i] = BalanceItem{
				FromUser: b.FromUser,
				ToUser:   b.ToUser,
				Amount:   b.Amount,
			}
		}

		return GetBalanceResponse{Balances: items}, nil
	}
}
