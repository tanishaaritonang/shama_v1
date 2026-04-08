package service

import (
	"context"
	"errors"

	"github.com/JordanMarcelino/go-gin-starter/internal/dto"
	"github.com/JordanMarcelino/go-gin-starter/internal/entity"
	"github.com/JordanMarcelino/go-gin-starter/internal/pkg/httperror"
	"github.com/JordanMarcelino/go-gin-starter/internal/pkg/utils/encryptutils"
	"github.com/JordanMarcelino/go-gin-starter/internal/pkg/utils/jwtutils"
	"github.com/JordanMarcelino/go-gin-starter/internal/auth/repository"
)

type AuthService interface {
	Register(ctx context.Context, req dto.RegisterRequest) (*dto.AuthResponse, error)
	Login(ctx context.Context, req dto.LoginRequest) (*dto.AuthResponse, error)
}

type authService struct {
	authRepo      repository.AuthRepository
	bcrypt        encryptutils.BcryptEncryptor
	jwtUtil       jwtutils.JwtUtil
}

func NewAuthService(authRepo repository.AuthRepository, bcrypt encryptutils.BcryptEncryptor, jwtUtil jwtutils.JwtUtil) AuthService {
	return &authService{
		authRepo: authRepo,
		bcrypt:   bcrypt,
		jwtUtil:  jwtUtil,
	}
}

func (s *authService) Register(ctx context.Context, req dto.RegisterRequest) (*dto.AuthResponse, error) {
	// Check if user already exists
	existingUser, err := s.authRepo.GetUserByEmail(ctx, req.Email)
	if err == nil && existingUser != nil {
		return nil, httperror.NewResponseError(errors.New("email already exists"), 400, "email already exists")
	}

	// Hash password
	hashedPassword, err := s.bcrypt.Hash(req.Password)
	if err != nil {
		return nil, httperror.NewServerError()
	}

	// Create user
	user, err := s.authRepo.CreateUser(ctx, req.Name, req.Email, hashedPassword)
	if err != nil {
		return nil, httperror.NewServerError()
	}

	// Generate JWT token
	token, err := s.jwtUtil.Sign(user.ID)
	if err != nil {
		return nil, httperror.NewServerError()
	}

	return &dto.AuthResponse{
		User: dto.UserResponse{
			ID:    user.ID,
			Name:  user.Name,
			Email: user.Email,
		},
		Token: token,
	}, nil
}

func (s *authService) Login(ctx context.Context, req dto.LoginRequest) (*dto.AuthResponse, error) {
	// Get user by email
	user, err := s.authRepo.GetUserByEmail(ctx, req.Email)
	if err != nil {
		return nil, httperror.NewUnauthorizedError()
	}

	// Check password
	if !s.bcrypt.Check(req.Password, user.Password) {
		return nil, httperror.NewUnauthorizedError()
	}

	// Generate JWT token
	token, err := s.jwtUtil.Sign(user.ID)
	if err != nil {
		return nil, httperror.NewServerError()
	}

	return &dto.AuthResponse{
		User: dto.UserResponse{
			ID:    user.ID,
			Name:  user.Name,
			Email: user.Email,
		},
		Token: token,
	}, nil
}

func (s *authService) GetUserByID(ctx context.Context, userID int64) (*entity.User, error) {
	user, err := s.authRepo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, httperror.NewUnauthorizedError()
	}
	return user, nil
}
