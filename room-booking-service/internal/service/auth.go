package service

import (
	"context"
	"errors"

	"room-booking-service/internal/entity"
	"room-booking-service/internal/repo"
	"room-booking-service/pkg/hasher"
	jwtpkg "room-booking-service/pkg/jwt"

	"github.com/google/uuid"
)

var dummyUsers = map[string]string{
	"admin": "11111111-1111-1111-1111-111111111111",
	"user":  "22222222-2222-2222-2222-222222222222",
}

type authService struct {
	tokenManager *jwtpkg.Manager
	userRepo     repo.UserRepo
	hasher       hasher.PasswordHasher
}

func NewAuthService(tokenManager *jwtpkg.Manager, repo repo.UserRepo, hasher hasher.PasswordHasher) AuthService {
	return &authService{
		tokenManager: tokenManager,
		userRepo:     repo,
		hasher:       hasher,
	}
}

func (s *authService) DummyLogin(_ context.Context, role string) (string, error) {
	userID, ok := dummyUsers[role]
	if !ok {
		return "", ErrInvalidRequest
	}

	return s.tokenManager.Sign(userID, role)
}

func (s *authService) Login(ctx context.Context, input LoginInput) (string, error) {
	usr, err := s.userRepo.GetByEmail(ctx, input.Email)
	if err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			return "", ErrInvalidCredentials
		}
		return "", err
	}
	if usr.Hpassword != s.hasher.Hash(input.Passwod) {
		return "", ErrInvalidCredentials
	}
	return s.tokenManager.Sign(usr.ID, string(usr.Role))
}

func (s *authService) Register(ctx context.Context, input RegisterInput) (entity.User, error) {
	_, err := s.userRepo.GetByEmail(ctx, input.Email)
	if err == nil {
		return entity.User{}, ErrEmailExists
	}
	if !errors.Is(err, repo.ErrNotFound) {
		return entity.User{}, err
	}
	_, ok := dummyUsers[input.Role]

	if !ok {
		return entity.User{}, ErrInvalidRequest
	}
	newUser := entity.User{
		ID:        uuid.NewString(),
		Email:     input.Email,
		Hpassword: s.hasher.Hash(input.Passwod),
		Role:      entity.UserRole(input.Role),
	}
	createdUser, err := s.userRepo.Create(ctx, newUser)
	if err != nil {
		return entity.User{}, err
	}
	return createdUser, nil
}
