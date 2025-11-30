package service

import (
	"errors"
	"go-ecom-app/internal/domain"
	"go-ecom-app/internal/dto"
	"go-ecom-app/internal/repository"
)

type UserService struct {
	Repo repository.UserRepository
}

func (s UserService) SignUp(input dto.UserSignUp) (string, error) {
	// Validate input
	if input.Email == "" || input.Password == "" {
		return "", errors.New("email and password are required")
	}

	// Check if user already exists
	existingUser, err := s.Repo.FindUser(input.Email)
	if err != nil {
		return "", err
	}
	if existingUser != domain.User{}{
		return "", errors.New("user already exists")
	}

	// Create new user
	newUser := domain.User{
		Email:    input.Email,
		Password: input.Password, // Ideally, hash the password before saving
	}
	err = s.Repo.CreateUser(&newUser)
	if err != nil {
		return "", err
	}

	// Generate token (mocked for now)
	token := "mocked_token"
	return token, nil
}

func (s UserService) findUserById(email string) (*domain.User, error) {
	return s.Repo.FindByEmail(email)
}

func (s UserService) Login(input dto.UserLogin) (string, error) {
	// Validate input
	if input.Email == "" || input.Password == "" {
		return "", errors.New("email and password are required")
	}

	// Find user
	user, err := s.Repo.FindByEmail(input.Email)
	if err != nil {
		return "", err
	}
	if user == nil {
		return "", errors.New("user not found")
	}

	// Check password (mocked for now)
	if user.Password != input.Password {
		return "", errors.New("invalid credentials")
	}

	// Generate token (mocked for now)
	token := "mocked_token"
	return token, nil
}

func (s UserService) GetVerificationCode(e domain.User) (int, error) {
	// Mocked verification code
	return 123456, nil
}

func (s UserService) VerifyCode(id uint, code int) error {
	// Mocked verification logic
	if code != 123456 {
		return errors.New("invalid verification code")
	}
	return nil
}

func (s UserService) CreateProfile(id uint, input any) error {
	return nil
}

func (s UserService) GetProfile(id uint) (*domain.User, error) {
	return nil, nil
}

func (s UserService) UpdateProfile(id uint, input any) error {
	return nil
}

func (s UserService) BecomeSeller(id uint, input any) (string, error) {
	return "", nil
}

func (s UserService) FindCart(userId uint) ([]interface{}, error) {
	return nil, nil
}

func (s UserService) CreateCart(input any, u domain.User) ([]interface{}, error) {
	return nil, nil
}

func (s UserService) CreateOrder(u domain.User) (int, error) {
	return 0, nil
}

func (s UserService) GetOrders(u domain.User) ([]interface{}, error) {
	return nil, nil
}

func (s UserService) GetOrderById(id uint, uId uint) ([]interface{}, error) {
	return nil, nil
}
