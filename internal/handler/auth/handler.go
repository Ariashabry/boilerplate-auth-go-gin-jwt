package auth

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/ariashabry/boilerplate-auth-go-gin-jwt/helpers/log"
	"github.com/ariashabry/boilerplate-auth-go-gin-jwt/internal/domains/auth/model/dto"
	"github.com/ariashabry/boilerplate-auth-go-gin-jwt/internal/domains/auth/service"
	"github.com/ariashabry/boilerplate-auth-go-gin-jwt/shared/failure"
	"github.com/ariashabry/boilerplate-auth-go-gin-jwt/transport/http/response"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthHandler struct {
	svc service.AuthService
	log *log.AppLog
}

func ProvideAuthHandler(svc service.AuthService, log *log.AppLog) AuthHandler {
	return AuthHandler{svc: svc, log: log}
}

func (c *AuthHandler) Router(group *gin.RouterGroup) {
	public := group.Group("/auth")
	{
		public.POST("/login", c.Login)
		public.POST("/register", c.Register)
		public.POST("/refresh", c.Refresh)
		public.POST("/logout", c.Logout)
		public.GET("/user-info", c.UserInfo)
	}

	userGroup := group.Group("/user")
	{
		userGroup.GET("/", c.GetUserList)
		userGroup.GET("/:id", c.GetUserById)
	}
}

// @Summary Get User List
// @Description Get All Data User
// @Tags User
// @Accept  json
// @Produce json
// @Success 200 {object} response.BaseResponse{data=[]dto.User}
// @Failure 500 {object} response.BaseResponseError "Internal server error"
// @Router /v1/user/ [get]
func (h *AuthHandler) GetUserList(ctx *gin.Context) {
	data, err := h.svc.GetUserList(ctx.Request.Context())
	if err != nil {
		h.log.Error(err.Error())
		resp := gin.H{
			"data":    nil,
			"error":   true,
			"message": err.Error(),
		}
		ctx.JSON(http.StatusInternalServerError, resp)
		return
	}

	if len(data) == 0 {
		resp := gin.H{
			"data":    nil,
			"error":   false,
			"message": "No users found",
		}
		ctx.JSON(http.StatusNotFound, resp)
		return
	}

	resp := gin.H{
		"data":    data,
		"error":   false,
		"message": "Success",
	}

	ctx.JSON(http.StatusOK, resp)
}

// @Summary Get User By Id
// @Description Get User By Id
// @Tags User
// @Accept  json
// @Produce json
// @Success 200 {object} response.BaseResponse{data=dto.User}
// @Failure 500 {object} response.BaseResponseError "Internal server error"
// @Router /v1/user/:id [get]
func (h *AuthHandler) GetUserById(ctx *gin.Context) {
	id := ctx.Param("id")
	data, err := h.svc.GetUserById(ctx.Request.Context(), id)
	if err != nil {
		h.log.Error(err.Error())
		resp := gin.H{
			"data":    nil,
			"error":   true,
			"message": err.Error(),
		}
		ctx.JSON(http.StatusInternalServerError, resp)
		return
	}

	if data.Email == "" {
		resp := gin.H{
			"data":    nil,
			"error":   false,
			"message": "No user found",
		}
		ctx.JSON(http.StatusNotFound, resp)
		return
	}

	resp := gin.H{
		"data":    data,
		"error":   false,
		"message": "Success",
	}

	ctx.JSON(http.StatusOK, resp)
}

// @Summary User Login
// @Description Login a new user account
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body dto.LoginRequest true "Login data"
// @Success 200 {object} response.BaseResponse{data=dto.LoginResponse}
// @Failure 400 {object} response.BaseResponseError "Invalid request or user already exists"
// @Failure 500 {object} response.BaseResponseError "Internal server error"
// @Router /auth/login [post]
func (h *AuthHandler) Login(ctx *gin.Context) {
	req := dto.LoginRequest{}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		h.log.Error(err.Error())
		resp := response.BaseResponse{
			Data:    nil,
			Code:    http.StatusBadRequest,
			Success: false,
			Message: "Invalid request payload",
		}
		ctx.JSON(http.StatusBadRequest, resp)
		return
	}

	// Get user by username
	user, err := h.svc.GetUserByUsername(ctx.Request.Context(), req.Username)

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// User not found
			h.log.Info(fmt.Sprintf("user with username: %s, was not found", req.Username))
			resp := response.BaseResponse{
				Data:    nil,
				Code:    http.StatusNotFound,
				Success: false,
				Message: "User not found",
			}
			ctx.JSON(http.StatusNotFound, resp)
			return
		} else {
			h.log.Error(err.Error())
			response.WithError(ctx, err)
			return
		}
	}

	// Validate password
	err = h.svc.ValidatePassword(ctx.Request.Context(), req.Password, user.Password)
	if err != nil && errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
		h.log.Error("Invalid password")
		resp := response.BaseResponse{
			Data:    nil,
			Code:    http.StatusUnauthorized,
			Success: false,
			Message: "Invalid password",
		}
		ctx.JSON(http.StatusUnauthorized, resp)
		return
	}

	// Create access token (short-lived, 15 minutes)
	accessToken, err := h.svc.CreateToken(ctx.Request.Context(), &user)
	if err != nil {
		h.log.Error("Failed to create access token: " + err.Error())
		response.WithError(ctx, err)
		return
	}

	// Create refresh token (long-lived, 7 days)
	refreshToken, err := h.svc.CreateRefreshToken(ctx.Request.Context(), user.ID.String())
	if err != nil {
		h.log.Error("Failed to create refresh token: " + err.Error())
		response.WithError(ctx, err)
		return
	}

	// Parse tokens to get expiration times
	accessClaims := jwt.MapClaims{}
	jwt.ParseWithClaims(accessToken, accessClaims, func(token *jwt.Token) (interface{}, error) {
		return []byte(""), nil // We don't validate here, just parse
	})

	refreshClaims := jwt.MapClaims{}
	jwt.ParseWithClaims(refreshToken, refreshClaims, func(token *jwt.Token) (interface{}, error) {
		return []byte(""), nil
	})

	// Calculate expiration times
	now := time.Now()
	var accessExpiresAt string = ""
	var accessExpiresIn int64 = 0
	var refreshExpiresAt string = ""
	var refreshExpiresIn int64 = 0

	if exp, ok := accessClaims["exp"].(float64); ok {
		expTime := time.Unix(int64(exp), 0)
		accessExpiresAt = expTime.Format(time.RFC3339Nano)
		accessExpiresIn = int64(exp) - now.Unix()
		if accessExpiresIn < 0 {
			accessExpiresIn = 0
		}
	}

	if exp, ok := refreshClaims["exp"].(float64); ok {
		expTime := time.Unix(int64(exp), 0)
		refreshExpiresAt = expTime.Format(time.RFC3339Nano)
		refreshExpiresIn = int64(exp) - now.Unix()
		if refreshExpiresIn < 0 {
			refreshExpiresIn = 0
		}
	}

	// Set refresh token as HttpOnly cookie (optional but recommended)
	ctx.SetCookie("refresh_token", refreshToken, 7*24*3600, "/", "", false, true)

	resp := response.BaseResponse{
		Data: dto.LoginResponse{
			AccessToken:      accessToken,
			AccessExpiresAt:  accessExpiresAt,
			AccessExpiresIn:  accessExpiresIn,
			RefreshToken:     refreshToken,
			RefreshExpiresAt: refreshExpiresAt,
			RefreshExpiresIn: refreshExpiresIn,
			TokenType:        "Bearer",
			UserID:           user.ID.String(),
			RoleName:         user.Role,
		},
		Code:    http.StatusOK,
		Success: true,
		Message: "Login successful",
	}
	ctx.JSON(http.StatusOK, resp)
}

// @Summary User Registration
// @Description Register a new user account
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body dto.RegisterRequest true "Registration data"
// @Success 201 {object} response.BaseResponse{data=dto.RegisterResponse}
// @Failure 400 {object} response.BaseResponseError "Invalid request or user already exists"
// @Failure 500 {object} response.BaseResponseError "Internal server error"
// @Router /v1/auth/register [post]
func (h *AuthHandler) Register(ctx *gin.Context) {
	var req dto.RegisterRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		h.log.Error("Register: Invalid request payload: " + err.Error())
		resp := response.BaseResponse{
			Data:    nil,
			Code:    http.StatusBadRequest,
			Success: false,
			Message: "Invalid request payload",
		}
		ctx.JSON(http.StatusBadRequest, resp)
		return
	}

	// Call service to register user
	accessToken, refreshToken, err := h.svc.Register(ctx.Request.Context(), &req)
	if err != nil {
		h.log.Error("Register failed: " + err.Error())

		// Return different status codes based on error type
		statusCode := http.StatusInternalServerError
		if err.Error() == "username already exists" || err.Error() == "email already registered" {
			statusCode = http.StatusConflict // 409 Conflict
		} else if err.Error() == "username, password, and email are required" {
			statusCode = http.StatusBadRequest // 400 Bad Request
		}

		resp := response.BaseResponse{
			Data:    nil,
			Code:    statusCode,
			Success: false,
			Message: err.Error(),
		}
		ctx.JSON(statusCode, resp)
		return
	}

	// Parse tokens to get expiration times
	accessClaims := jwt.MapClaims{}
	jwt.ParseWithClaims(accessToken, accessClaims, func(token *jwt.Token) (interface{}, error) {
		return []byte(""), nil // We don't validate here, just parse
	})

	refreshClaims := jwt.MapClaims{}
	jwt.ParseWithClaims(refreshToken, refreshClaims, func(token *jwt.Token) (interface{}, error) {
		return []byte(""), nil
	})

	// Calculate expiration times
	now := time.Now()
	var expiresAt string = ""
	var expiresIn int64 = 0
	var refreshExpiresAt string = ""
	var refreshExpiresIn int64 = 0

	if exp, ok := accessClaims["exp"].(float64); ok {
		expTime := time.Unix(int64(exp), 0)
		expiresAt = expTime.Format(time.RFC3339Nano)
		expiresIn = int64(exp) - now.Unix()
		if expiresIn < 0 {
			expiresIn = 0
		}
	}

	if exp, ok := refreshClaims["exp"].(float64); ok {
		expTime := time.Unix(int64(exp), 0)
		refreshExpiresAt = expTime.Format(time.RFC3339Nano)
		refreshExpiresIn = int64(exp) - now.Unix()
		if refreshExpiresIn < 0 {
			refreshExpiresIn = 0
		}
	}

	// Set refresh token as HttpOnly cookie
	ctx.SetCookie("refresh_token", refreshToken, 7*24*3600, "/", "", false, true)

	resp := response.BaseResponse{
		Data: dto.RegisterResponse{
			AccessToken:      accessToken,
			ExpiresIn:        expiresIn,
			ExpiresAt:        expiresAt,
			TokenType:        "Bearer",
			RefreshToken:     refreshToken,
			RefreshExpiresIn: refreshExpiresIn,
			RefreshExpiresAt: refreshExpiresAt,
		},
		Code:    http.StatusCreated,
		Success: true,
		Message: "User registered successfully",
	}
	ctx.JSON(http.StatusCreated, resp)
}

// @Summary Refresh Access Token
// @Description Get a new access token using refresh token
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body dto.RefreshTokenRequest true "Refresh token request"
// @Success 200 {object} response.BaseResponse{data=dto.LoginResponse}
// @Failure 400 {object} response.BaseResponseError "Invalid request"
// @Failure 401 {object} response.BaseResponseError "Invalid refresh token"
// @Router /v1/auth/refresh [post]
func (h *AuthHandler) Refresh(ctx *gin.Context) {
	var req dto.RefreshTokenRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		h.log.Error("Invalid refresh request: " + err.Error())
		resp := response.BaseResponse{
			Data:    nil,
			Code:    http.StatusBadRequest,
			Success: false,
			Message: "Invalid request payload",
		}
		ctx.JSON(http.StatusBadRequest, resp)
		return
	}

	// Validate refresh token and get user ID
	userID, err := h.svc.ValidateRefreshToken(ctx.Request.Context(), req.RefreshToken)
	if err != nil {
		h.log.Warn("Invalid refresh token: " + err.Error())
		resp := response.BaseResponse{
			Data:    nil,
			Code:    http.StatusUnauthorized,
			Success: false,
			Message: "Invalid or expired refresh token",
		}
		ctx.JSON(http.StatusUnauthorized, resp)
		return
	}

	// Get user data
	user, err := h.svc.GetUserById(ctx.Request.Context(), userID)
	if err != nil {
		h.log.Error("Failed to get user: " + err.Error())
		response.WithError(ctx, err)
		return
	}

	// Create new access token
	newAccessToken, err := h.svc.CreateToken(ctx.Request.Context(), &user)
	if err != nil {
		h.log.Error("Failed to create new access token: " + err.Error())
		response.WithError(ctx, err)
		return
	}

	// Parse access token to get expiration time
	accessClaims := jwt.MapClaims{}
	jwt.ParseWithClaims(newAccessToken, accessClaims, func(token *jwt.Token) (interface{}, error) {
		return []byte(""), nil
	})

	// Parse refresh token to get expiration time
	refreshClaims := jwt.MapClaims{}
	jwt.ParseWithClaims(req.RefreshToken, refreshClaims, func(token *jwt.Token) (interface{}, error) {
		return []byte(""), nil
	})

	now := time.Now()
	var accessExpiresAt string = ""
	var accessExpiresIn int64 = 0
	var refreshExpiresAt string = ""
	var refreshExpiresIn int64 = 0

	if exp, ok := accessClaims["exp"].(float64); ok {
		expTime := time.Unix(int64(exp), 0)
		accessExpiresAt = expTime.Format(time.RFC3339Nano)
		accessExpiresIn = int64(exp) - now.Unix()
		if accessExpiresIn < 0 {
			accessExpiresIn = 0
		}
	}

	if exp, ok := refreshClaims["exp"].(float64); ok {
		expTime := time.Unix(int64(exp), 0)
		refreshExpiresAt = expTime.Format(time.RFC3339Nano)
		refreshExpiresIn = int64(exp) - now.Unix()
		if refreshExpiresIn < 0 {
			refreshExpiresIn = 0
		}
	}

	resp := response.BaseResponse{
		Data: dto.LoginResponse{
			AccessToken:      newAccessToken,
			AccessExpiresAt:  accessExpiresAt,
			AccessExpiresIn:  accessExpiresIn,
			RefreshToken:     req.RefreshToken, // Return same refresh token
			RefreshExpiresAt: refreshExpiresAt,
			RefreshExpiresIn: refreshExpiresIn,
			TokenType:        "Bearer",
			UserID:           user.ID.String(),
			RoleName:         user.Role,
		},
		Code:    http.StatusOK,
		Success: true,
		Message: "Token refreshed successfully",
	}
	ctx.JSON(http.StatusOK, resp)
}

// get user info from token from Authorization Header
// @Summary Get user info from token.
// @Description This endpoint gets user info from token.
// @Tags auth/auth
// @Param Authorization header string true "Bearer token"
// @Produce json
// @Router /v1/auth/user-info [post]
func (h *AuthHandler) Logout(ctx *gin.Context) {
	var req dto.RefreshTokenRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		h.log.Error("Invalid logout request: " + err.Error())
		resp := response.BaseResponse{
			Data:    nil,
			Code:    http.StatusBadRequest,
			Success: false,
			Message: "Invalid request payload",
		}
		ctx.JSON(http.StatusBadRequest, resp)
		return
	}

	// Get access token from Authorization header
	authHeader := ctx.GetHeader("Authorization")
	if authHeader == "" {
		resp := response.BaseResponse{
			Data:    nil,
			Code:    http.StatusBadRequest,
			Success: false,
			Message: "Authorization header required",
		}
		ctx.JSON(http.StatusBadRequest, resp)
		return
	}

	// Extract token (remove "Bearer " prefix)
	var accessToken string
	if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
		accessToken = authHeader[7:]
	} else {
		resp := response.BaseResponse{
			Data:    nil,
			Code:    http.StatusBadRequest,
			Success: false,
			Message: "Invalid token format",
		}
		ctx.JSON(http.StatusBadRequest, resp)
		return
	}

	// Parse access token to get JTI
	token, err := jwt.ParseWithClaims(accessToken, jwt.MapClaims{}, func(token *jwt.Token) (interface{}, error) {
		// You need to use the same secret from env
		// For now, return a dummy - you should inject env config
		return []byte(""), nil
	})

	var accessJTI string
	if err == nil {
		if claims, ok := token.Claims.(jwt.MapClaims); ok {
			if jti, exists := claims["jti"]; exists {
				accessJTI = jti.(string)
			}
		}
	}

	// Revoke access token
	if accessJTI != "" {
		if err := h.svc.RevokeToken(ctx.Request.Context(), accessJTI, "access"); err != nil {
			h.log.Warn("Failed to revoke access token: " + err.Error())
		}
	}

	// Revoke refresh token
	if err := h.svc.RevokeToken(ctx.Request.Context(), req.RefreshToken, "refresh"); err != nil {
		h.log.Warn("Failed to revoke refresh token: " + err.Error())
	}

	// Clear refresh token cookie
	ctx.SetCookie("refresh_token", "", -1, "/", "", false, true)

	resp := response.BaseResponse{
		Data:    nil,
		Code:    http.StatusOK,
		Success: true,
		Message: "Logout successful",
	}
	ctx.JSON(http.StatusOK, resp)
}

// get user info from token from Authorization Header
// @Summary Get user info from token.
// @Description This endpoint gets user info from token.
// @Tags auth/auth
// @Param Authorization header string true "Bearer token"
// @Produce json
// @Router /v1/auth/user-info [get]
func (h *AuthHandler) UserInfo(ctx *gin.Context) {
	token := strings.Split(ctx.GetHeader("Authorization"), "Bearer ")[1]
	if token == "" {
		response.WithError(ctx, failure.BadRequestFromString("missing token"))
		return
	}

	userInfo, err := h.svc.GetUserInfo(ctx.Request.Context(), token)
	if err != nil {
		response.WithError(ctx, err)
		return
	}
	res := response.BaseResponse{
		Data:    userInfo,
		Code:    http.StatusOK,
		Success: true,
		Message: "User info retrieved successfully",
	}
	ctx.JSON(http.StatusOK, res)
}
