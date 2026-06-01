package auth

import (
	"context"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/sudankdk/rider/shared/db"
	"github.com/sudankdk/rider/shared/utils"
)

type AuthService struct {
	db *db.Queries
}

func (s *AuthService) Register(ctx context.Context, dto RegisterUserDTO) error {
	password, err := utils.HashPassword(dto.Password)
	if err != nil {
		return err
	}

	// ensure a default role when none provided
	if dto.Role == "" {
		dto.Role = "rider"
	}

	_, err = s.db.CreateUser(ctx, db.CreateUserParams{
		ID:          pgtype.UUID{Bytes: [16]byte(uuid.New()), Valid: true},
		Email:       dto.Email,
		PhoneNumber: pgtype.Text{String: dto.PhoneNumber, Valid: dto.PhoneNumber != ""},
		Password:    password,
		Role:        dto.Role,
	})
	return err
}

func (s *AuthService) Login(ctx context.Context, dto LoginUserDTO) (string, error) {
	storedUser, err := s.db.GetUserByEmail(ctx, dto.Email)
	if err != nil {
		return "", utils.ErrInvalidCredentials
	}
	if !utils.CheckPasswordHash(dto.Password, storedUser.Password) {
		return "", utils.ErrInvalidCredentials
	}

	token, err := generateJWT(storedUser)
	if err != nil {
		return "", err
	}
	return token, nil
}

func generateJWT(user db.User) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.ID,
		"email":   user.Email,
		"role":    user.Role,
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
	})
	return token.SignedString([]byte(utils.GetEnv("JWT_SECRET", "sudanisasuperman")))
}

func NewAuthService(db *db.Queries) *AuthService {
	return &AuthService{db: db}
}
