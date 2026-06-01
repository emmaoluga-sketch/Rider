package auth

import (
	"encoding/json"
	"net/http"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/sudankdk/rider/shared/utils"
)

type AuthHandler struct {
	service *AuthService
}

func NewAuthHandler(service *AuthService) *AuthHandler {
	return &AuthHandler{service: service}
}

// RegisterHTTP registers a new user.
// @Summary Register user
// @Tags auth
// @Accept json
// @Produce json
// @Param body body RegisterUserDTO true "Register payload"
// @Success 201 {object} object
// @Failure 400 {object} object
// @Failure 409 {object} object
// @Failure 500 {object} object
// @Router /api/v1/auth/register [post]
func (h *AuthHandler) RegisterHTTP(w http.ResponseWriter, r *http.Request) {
	var dto RegisterUserDTO
	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		utils.RespondError(w, http.StatusBadRequest, "invalid request payload: "+err.Error())
		return
	}
	if err := h.service.Register(r.Context(), dto); err != nil {
		// Handle duplicate email constraint violation
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "23505" {
			utils.RespondError(w, http.StatusConflict, "email already exists")
			return
		}
		utils.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	utils.RespondSuccess(w, http.StatusCreated, map[string]string{"email": dto.Email}, "user registered successfully")
}

// LoginHTTP authenticates a user.
// @Summary Login user
// @Tags auth
// @Accept json
// @Produce json
// @Param body body LoginUserDTO true "Login payload"
// @Success 200 {object} object
// @Failure 400 {object} object
// @Failure 401 {object} object
// @Router /api/v1/auth/login [post]
func (h *AuthHandler) LoginHTTP(w http.ResponseWriter, r *http.Request) {
	var dto LoginUserDTO
	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		utils.RespondError(w, http.StatusBadRequest, "invalid request payload: "+err.Error())
		return
	}
	token, err := h.service.Login(r.Context(), dto)
	if err != nil {
		utils.RespondError(w, http.StatusUnauthorized, err.Error())
		return
	}
	utils.RespondSuccess(w, http.StatusOK, map[string]string{"token": token}, "login successful")
}
