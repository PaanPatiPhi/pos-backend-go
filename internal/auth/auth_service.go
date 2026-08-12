package auth

import (
	"errors"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	repo *AuthRepository
}


func NewAuthService(repo *AuthRepository) *AuthService {
	return &AuthService{
		repo: repo,
	}
}

func (s *AuthService) SignUp(request *SignUpRequest) error {
	checkUser, err := s.repo.GetUserByEmail(request.Email)
	if err != nil {
		return err
	}
	if checkUser != nil {
		return errors.New("user already exists")
	}
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	user := &User{
		Email:        request.Email,
		PasswordHash: string(hashedPassword),
		Name:         request.UserName,
		Role:         string(request.Role),
	}
	return s.repo.SignUp(user)
}

func (s *AuthService) LogIn(request *LogInRequest) (*AuthResponse, error) {
	user, err := s.repo.GetUserByEmail(request.Email)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("user not found")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(request.Password)); err != nil {
		return nil, errors.New("invalid password")
	}
	return s.repo.LogIn(user)
}
