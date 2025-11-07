package repository

import (
	"backend-api-erp/internal/domain"

	"gorm.io/gorm"
)

type UserRepository interface {
	FindByEmailActive(email string) (*domain.User, error)
	FindByID(id uint64) (*domain.User, error)
}

type userRepo struct{ db *gorm.DB }

func NewUserRepository(db *gorm.DB) UserRepository { return &userRepo{db} }

func (r *userRepo) FindByEmailActive(email string) (*domain.User, error) {
	var u domain.User
	if err := r.db.Where("email = ? AND is_active = 1", email).First(&u).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *userRepo) FindByID(id uint64) (*domain.User, error) {
	var u domain.User
	if err := r.db.First(&u, id).Error; err != nil {
		return nil, err
	}
	return &u, nil
}
