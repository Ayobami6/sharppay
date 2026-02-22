package service

import (
	"context"
	"errors"

	"sharppay/internal/model"
	"sharppay/internal/repository"
	"sharppay/internal/utils"
)

type AuthService interface {
	Register(ctx context.Context, email, password, tag string) (*model.User, error)
	Login(ctx context.Context, email, password string) (string, string, error)
}

type authService struct {
	userRepo   repository.UserRepository
	walletServ WalletService
}

func NewAuthService(userRepo repository.UserRepository, walletServ WalletService) AuthService {
	return &authService{userRepo: userRepo, walletServ: walletServ}
}

func (s *authService) Register(ctx context.Context, email, password, tag string) (*model.User, error) {
	hashedPassword, err := utils.HashPassword(password)
	if err != nil {
		return nil, err
	}

	user := &model.User{
		Email:    email,
		Password: hashedPassword,
		Tag:      tag,
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	// Create wallet for user
	if _, err := s.walletServ.CreateWallet(ctx, user.ID); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *authService) Login(ctx context.Context, email, password string) (string, string, error) {
	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return "", "", errors.New("invalid credentials")
	}

	if !utils.CheckPasswordHash(password, user.Password) {
		return "", "", errors.New("invalid credentials")
	}

	return utils.GenerateTokens(user.ID)
}
