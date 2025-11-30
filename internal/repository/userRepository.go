package repository

import (
	"go-ecom-app/internal/domain"
	"log"

	"gorm.io/gorm"
)


type UserRepository interface {
	CreateUser(usr domain.User) (domain.User, error)
	FindUser(email string) (domain.User, error)
	FindUserById(id uint) (domain.User, error)
	UpdateUser(usr domain.User) (domain.User, error)
}

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) CreateUser(usr domain.User) (domain.User, error) {
	if err := r.db.Create(&usr).Error; err != nil {
		log.Printf("Error creating user: %v", err)
		return domain.User{}, err
	}
	return usr, nil
}

func (r *userRepository) FindUser(email string) (domain.User, error) {
	var usr domain.User
	if err := r.db.Where("email = ?", email).First(&usr).Error; err != nil {
		return domain.User{}, err
	}
	return usr, nil
}

func (r *userRepository) FindUserById(id uint) (domain.User, error) {
	var usr domain.User
	if err := r.db.First(&usr, id).Error; err != nil {
		return domain.User{}, err
	}
	return usr, nil
}

func (r *userRepository) UpdateUser(usr domain.User) (domain.User, error) {
	if err := r.db.Save(&usr).Error; err != nil {
		return domain.User{}, err
	}
	return usr, nil
}
