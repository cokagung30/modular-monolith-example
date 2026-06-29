package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/cokagung30/modular-monolith-example/internal/auth/dto"
	"github.com/cokagung30/modular-monolith-example/internal/auth/repository"
	"github.com/cokagung30/modular-monolith-example/internal/shared/utils"
)

var ErrInvalidCredentials = errors.New("username atau password salah")

// AuthService mendefinisikan operasi bisnis untuk module autentikasi.
type AuthService interface {
	Login(ctx context.Context, req dto.LoginRequest) (*dto.LoginResponse, error)
}

type authService struct {
	userRepo     repository.UserRepository
	jwtSecret    string
	jwtExpiresHours int
}

// NewAuthService membuat instance baru AuthService.
func NewAuthService(userRepo repository.UserRepository, jwtSecret string, jwtExpiresHours int) AuthService {
	return &authService{
		userRepo:        userRepo,
		jwtSecret:       jwtSecret,
		jwtExpiresHours: jwtExpiresHours,
	}
}

// Login memvalidasi kredensial user dan mengembalikan JWT token jika berhasil.
func (s *authService) Login(ctx context.Context, req dto.LoginRequest) (*dto.LoginResponse, error) {
	user, err := s.userRepo.FindByUsername(ctx, req.Username)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, fmt.Errorf("auth_service.Login: %w", err)
	}

	if !utils.CheckPassword(req.Password, user.Password) {
		return nil, ErrInvalidCredentials
	}

	token, err := utils.GenerateToken(user.ID, user.Username, user.Role.Slug, s.jwtSecret, s.jwtExpiresHours)
	if err != nil {
		return nil, fmt.Errorf("auth_service.Login: gagal generate token: %w", err)
	}

	return &dto.LoginResponse{
		Token:    token,
		UserID:   user.ID,
		Username: user.Username,
		FullName: user.FullName,
		Role:     user.Role.Slug,
	}, nil
}
