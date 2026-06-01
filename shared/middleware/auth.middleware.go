package middleware

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/sudankdk/rider/shared/utils"
)

const UserIDContextKey = "user_id"

// AuthMiddleware validates bearer token and sets user_id in context
func AuthMiddleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				utils.RespondError(w, http.StatusUnauthorized, "missing authorization header")
				return
			}

			// Extract bearer token
			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[0] != "Bearer" {
				utils.RespondError(w, http.StatusUnauthorized, "invalid authorization header format")
				return
			}

			tokenString := parts[1]

			// Parse and validate JWT
			token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
				// Validate signing method
				if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, jwt.ErrSignatureInvalid
				}
				return []byte(utils.GetEnv("JWT_SECRET", "sudanisasuperman")), nil
			})

			if err != nil || !token.Valid {
				utils.RespondError(w, http.StatusUnauthorized, "invalid or expired token")
				return
			}

			// Extract claims
			claims, ok := token.Claims.(jwt.MapClaims)
			if !ok {
				utils.RespondError(w, http.StatusUnauthorized, "invalid token claims")
				return
			}

			// Get user_id from claims
			userID, exists := claims["user_id"]
			if !exists {
				utils.RespondError(w, http.StatusUnauthorized, "user_id not found in token")
				return
			}

			userIDString, ok := userID.(string)
			if !ok || userIDString == "" {
				userIDString = fmt.Sprint(userID)
				if userIDString == "" {
					utils.RespondError(w, http.StatusUnauthorized, "invalid user_id in token")
					return
				}
			}

			// Set user_id in context
			ctx := context.WithValue(r.Context(), UserIDContextKey, userIDString)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func UserIDFromContext(ctx context.Context) (pgtype.UUID, error) {
	rawUserID, ok := ctx.Value(UserIDContextKey).(string)
	if !ok || rawUserID == "" {
		return pgtype.UUID{}, fmt.Errorf("missing user id in context")
	}

	parsedUserID, err := uuid.Parse(rawUserID)
	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("invalid user id in context: %w", err)
	}

	return pgtype.UUID{Bytes: parsedUserID, Valid: true}, nil
}
