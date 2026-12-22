package middleware

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/Subhrakanti2025/golang-olx-api/internal/httpx"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type AuthClaims struct {
	jwt.RegisteredClaims
}

func AuthenticationMiddleware(logger *slog.Logger, secretKey string) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			requestId := GetRequestId(ctx)
			token := r.Header.Get("Authorization")
			if token == "" {
				logger.Error("error", "request id", requestId, "error", "no token found")
				httpx.Error(w, http.StatusUnauthorized, "Unauthorized user", httpx.Unauthorized())
				return
			}

			tokenString := strings.TrimSpace(strings.TrimPrefix(token, "Bearer"))
			if tokenString == "" {
				logger.Error("error", "request id", requestId, "error", "no jwt token found")
				httpx.Error(w, http.StatusBadRequest, "Bad request", httpx.BadRequest())
				return
			}

			// read classic confusion algorithm attack
			var claims AuthClaims
			_, err := jwt.ParseWithClaims(tokenString, &claims, func(t *jwt.Token) (any, error) {
				_, ok := t.Method.(*jwt.SigningMethodHMAC)
				if !ok {
					return nil, errors.New("Unexpected signin method")
				}
				return []byte(secretKey), nil
			}, jwt.WithValidMethods([]string{"HS256"}))
			if err != nil {
				logger.Info("info", "request id", requestId, "info", err)
				httpx.Error(w, http.StatusUnauthorized, "Token is invalid", httpx.Unauthorized())
				return
			}
			parseClaimsSubjectMeansUserId, uuidParseErr := uuid.Parse(claims.Subject)
			if uuidParseErr != nil {
				logger.Info("error", "request id", requestId, "uuid parsing error", err)
				httpx.Error(w, http.StatusInternalServerError, "Something went wrong", httpx.InternalServerError())
				return
			}
			ctxWithUserId := context.WithValue(ctx, userIdKey, parseClaimsSubjectMeansUserId)
			next.ServeHTTP(w, r.WithContext(ctxWithUserId))
		})
	}

}

func GetUserIdFromMiddleWare(ctx context.Context) (uuid.UUID, bool) {
	id, ok := ctx.Value(userIdKey).(uuid.UUID)
	return id, ok
}
