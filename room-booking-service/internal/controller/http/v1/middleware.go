package v1

import (
	"context"
	"net/http"
	"strings"

	"room-booking-service/internal/service"
	jwtpkg "room-booking-service/pkg/jwt"
)

type contextKey string

const authClaimsKey contextKey = "auth_claims"

type AuthMiddleware struct {
	tokenManager *jwtpkg.Manager
}

func NewAuthMiddleware(tokenManager *jwtpkg.Manager) *AuthMiddleware {
	return &AuthMiddleware{
		tokenManager: tokenManager,
	}
}

func (m *AuthMiddleware) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			writeServiceError(w, service.ErrUnauthorized)
			return
		}

		const prefix = "Bearer "
		if !strings.HasPrefix(authHeader, prefix) {
			writeServiceError(w, service.ErrUnauthorized)
			return
		}

		tokenString := strings.TrimSpace(strings.TrimPrefix(authHeader, prefix))
		if tokenString == "" {
			writeServiceError(w, service.ErrUnauthorized)
			return
		}

		claims, err := m.tokenManager.Parse(tokenString)
		if err != nil {
			writeServiceError(w, service.ErrUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), authClaimsKey, claims)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func getAuthClaims(ctx context.Context) (*jwtpkg.Claims, bool) {
	claims, ok := ctx.Value(authClaimsKey).(*jwtpkg.Claims)
	return claims, ok
}
