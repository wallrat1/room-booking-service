package service

import (
	"context"

	jwtpkg "room-booking-service/pkg/jwt"
)

var dummyUsers = map[string]string{
	"admin": "11111111-1111-1111-1111-111111111111",
	"user":  "22222222-2222-2222-2222-222222222222",
}

type authService struct {
	tokenManager *jwtpkg.Manager
}

func NewAuthService(tokenManager *jwtpkg.Manager) AuthService {
	return &authService{
		tokenManager: tokenManager,
	}
}

func (s *authService) DummyLogin(_ context.Context, role string) (string, error) {
	userID, ok := dummyUsers[role]
	if !ok {
		return "", ErrInvalidRequest
	}

	return s.tokenManager.Sign(userID, role)
}
