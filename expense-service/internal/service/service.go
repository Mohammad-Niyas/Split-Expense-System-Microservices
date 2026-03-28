package service

import (
	"errors"
	"time"

	"context"

	"split-expense-system/expense-service/internal/db"
	"split-expense-system/expense-service/internal/model"
	pb "split-expense-system/proto"

	"github.com/google/uuid"
	"google.golang.org/grpc/metadata"
)

type ExpenseService interface {
	AddExpense(ctx context.Context, groupID, paidBy string, amount float64, description, splitType string, splitDetails map[string]float64) error
	GetBalance(groupID string) ([]model.Balance, error)
}

type service struct {
	groupClient pb.GroupServiceClient
}

func NewService(groupClient pb.GroupServiceClient) ExpenseService {
	return &service{
		groupClient: groupClient,
	}
}

func (s *service) AddExpense(ctx context.Context, groupID, paidBy string, amount float64, description, splitType string, splitDetails map[string]float64) error {
	expense := model.Expense{
		ID:          uuid.New().String(),
		GroupID:     groupID,
		PaidBy:      paidBy,
		TotalAmount: amount,
		Description: description,
		CreatedAt:   time.Now(),
	}

	if err := db.DB.Create(&expense).Error; err != nil {
		return err
	}

	if splitType == "" {
		splitType = "EQUAL"
	}

	var splits []model.Split
	if splitType == "EQUAL" {
		if len(splitDetails) == 0 {
			md, ok := metadata.FromIncomingContext(ctx)
			if ok {
				ctx = metadata.NewOutgoingContext(ctx, md)
			}

			resp, err := s.groupClient.ListMembers(ctx, &pb.ListMembersRequest{GroupId: groupID})
			if err != nil {
				return err
			}
			memberList := resp.GetMembers()
			if len(memberList) == 0 {
				return errors.New("no members found in group to split expense")
			}

			shareAmount := amount / float64(len(memberList))
			for _, m := range memberList {
				targetID := m.UserId
				if targetID == "" {
					targetID = m.MemberEmail
				}

				if targetID == "" {
					continue
				}

				splits = append(splits, model.Split{
					ID:          uuid.New().String(),
					ExpenseID:   expense.ID,
					UserID:      targetID,
					ShareAmount: shareAmount,
				})
			}
		} else {
			shareAmount := amount / float64(len(splitDetails))
			for userID := range splitDetails {
				splits = append(splits, model.Split{
					ID:          uuid.New().String(),
					ExpenseID:   expense.ID,
					UserID:      userID,
					ShareAmount: shareAmount,
				})
			}
		}
	} else if splitType == "EXACT" {
		if len(splitDetails) == 0 {
			return errors.New("split_details required for EXACT split")
		}
		var totalSplit float64
		for _, amount := range splitDetails {
			totalSplit += amount
		}
		if totalSplit != amount {
			return errors.New("sum of exact splits does not match total amount")
		}

		for userID, amount := range splitDetails {
			splits = append(splits, model.Split{
				ID:          uuid.New().String(),
				ExpenseID:   expense.ID,
				UserID:      userID,
				ShareAmount: amount,
			})
		}
	} else {
		return errors.New("split_type must be EQUAL or EXACT")
	}

	for _, split := range splits {
		if err := db.DB.Create(&split).Error; err != nil {
			return err
		}
	}

	for _, split := range splits {
		if split.UserID == paidBy {
			continue
		}

		var balance model.Balance
		result := db.DB.Where("group_id = ? AND from_user = ? AND to_user = ?",
			groupID, split.UserID, paidBy).First(&balance)

		if result.Error != nil {
			balance = model.Balance{
				GroupID:  groupID,
				FromUser: split.UserID,
				ToUser:   paidBy,
				Amount:   split.ShareAmount,
			}
			db.DB.Create(&balance)
		} else {
			balance.Amount += split.ShareAmount
			db.DB.Save(&balance)
		}

		var reverseBalance model.Balance
		result = db.DB.Where("group_id = ? AND from_user = ? AND to_user = ?",
			groupID, paidBy, split.UserID).First(&reverseBalance)

		if result.Error == nil {
			if reverseBalance.Amount >= split.ShareAmount {
				reverseBalance.Amount -= split.ShareAmount
				if reverseBalance.Amount == 0 {
					db.DB.Delete(&reverseBalance)
				} else {
					db.DB.Save(&reverseBalance)
				}
			} else {
				db.DB.Delete(&reverseBalance)
				balance = model.Balance{
					GroupID:  groupID,
					FromUser: split.UserID,
					ToUser:   paidBy,
					Amount:   split.ShareAmount - reverseBalance.Amount,
				}
				db.DB.Create(&balance)
			}
		}
	}

	return nil
}

func (s *service) GetBalance(groupID string) ([]model.Balance, error) {
	var balances []model.Balance
	if err := db.DB.Where("group_id = ? AND amount > 0", groupID).Find(&balances).Error; err != nil {
		return nil, err
	}
	return balances, nil
}
