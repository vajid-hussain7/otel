package dao

import (
	"context"
	"prometheus/types"

	"gorm.io/gorm"
)

var DB *gorm.DB

func CreateUser(ctx context.Context, user types.User) error {
	err := DB.WithContext(ctx).Table("users").Create(&user).Error
	return err
}

func GetUsers(ctx context.Context, ) ([]types.User, error) {
	var users []types.User

	err := DB.WithContext(ctx).Table("users").Find(&users).Error

	return users, err
}
