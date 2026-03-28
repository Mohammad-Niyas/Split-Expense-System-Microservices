package service

import (
	"errors"

	"split-expense-system/group-service/internal/db"
	"split-expense-system/group-service/internal/model"

	"github.com/google/uuid"
)

type GroupService interface {
	CreateGroup(name, createdBy string) (string, error)
	AddMember(groupID, userID, email string) error
	ListMembers(groupID string) ([]model.GroupMember, error)
	GetGroup(groupID string) (*model.Group, error)
}

type service struct{}

func NewService() GroupService {
	return &service{}
}

func (s *service) CreateGroup(name, createdBy string) (string, error) {
	group := model.Group{
		ID:        uuid.New().String(),
		Name:      name,
		CreatedBy: createdBy,
	}

	if err := db.DB.Create(&group).Error; err != nil {
		return "", err
	}

	member := model.GroupMember{
		ID:          uuid.New().String(),
		GroupID:     group.ID,
		UserID:      createdBy,
		MemberEmail: "",
	}
	db.DB.Create(&member)

	return group.ID, nil
}

func (s *service) AddMember(groupID, userID, email string) error {
	var group model.Group
	if err := db.DB.First(&group, "id = ?", groupID).Error; err != nil {
		return errors.New("group not found")
	}

	var member model.GroupMember
	query := db.DB.Where("group_id = ?", groupID)
	if email != "" && userID != "" {
		query = query.Where("member_email = ? OR user_id = ?", email, userID)
	} else if email != "" {
		query = query.Where("member_email = ?", email)
	} else {
		query = query.Where("user_id = ?", userID)
	}
	if query.First(&member).Error == nil {
		return nil
	}

	newMember := model.GroupMember{
		ID:          uuid.New().String(),
		GroupID:     groupID,
		UserID:      userID,
		MemberEmail: email,
	}
	if newMember.MemberEmail == "" {
		newMember.MemberEmail = userID
	}
	return db.DB.Create(&newMember).Error
}

func (s *service) ListMembers(groupID string) ([]model.GroupMember, error) {
	var members []model.GroupMember
	if err := db.DB.Where("group_id = ?", groupID).Find(&members).Error; err != nil {
		return nil, err
	}
	return members, nil
}

func (s *service) GetGroup(groupID string) (*model.Group, error) {
	var group model.Group
	if err := db.DB.First(&group, "id = ?", groupID).Error; err != nil {
		return nil, errors.New("group not found")
	}
	return &group, nil
}
