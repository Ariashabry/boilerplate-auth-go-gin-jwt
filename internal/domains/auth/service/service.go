package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/ariashabry/boilerplate-auth-go-gin-jwt/helpers/env"
	"github.com/ariashabry/boilerplate-auth-go-gin-jwt/helpers/log"
	"github.com/ariashabry/boilerplate-auth-go-gin-jwt/infras"
	"github.com/ariashabry/boilerplate-auth-go-gin-jwt/internal/domains/auth/model/dto"
	"github.com/ariashabry/boilerplate-auth-go-gin-jwt/internal/domains/auth/repository"
	"github.com/gofrs/uuid"
	"github.com/golang-jwt/jwt/v5"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
)

type AuthService interface {
	GetAuth(ctx context.Context) (res []dto.User, err error)
	GetUserList(ctx context.Context) (res []dto.User, err error)
	GetUserById(ctx context.Context, id string) (res dto.User, err error)
	GetUserByUsername(ctx context.Context, username string) (res dto.User, err error)
	ValidatePassword(ctx context.Context, password, hashedPassword string) error
	CreateToken(ctx context.Context, dataAuth *dto.User) (token string, err error)
	CreateRefreshToken(ctx context.Context, userID string) (token string, err error)
	ValidateRefreshToken(ctx context.Context, token string) (userID string, err error)
	RevokeToken(ctx context.Context, jti string, tokenType string) error
	Register(ctx context.Context, req *dto.RegisterRequest) (token string, refreshToken string, err error)
	GetUserInfo(ctx context.Context, token string) (res dto.UserInfoResponse, err error)
}

// info: Dependency Injection Container
type AuthServiceImpl struct {
	Repo        repository.AuthRepositoryPostgres
	Log         *log.AppLog
	RedisClient *infras.Redis
	Env         *env.Config
}

// info: provider func / constructor
// wire akan membaca func ini untuk melakukan dependency injection

func ProvideAuthServiceImpl(repo repository.AuthRepositoryPostgres, l *log.AppLog, redis *infras.Redis, env *env.Config) *AuthServiceImpl {
	return &AuthServiceImpl{Repo: repo, Log: l, RedisClient: redis, Env: env}
}

func (s *AuthServiceImpl) GetAuth(ctx context.Context) (res []dto.User, err error) {
	// do something
	// _ = s.Repo.GetFoo(ctx)
	s.Log.Info("[GetAuth] Success")
	return s.Repo.GetAllUsers(ctx)
}

func (s *AuthServiceImpl) GetUserList(ctx context.Context) (res []dto.User, err error) {

	// info: get data from database
	s.Log.Info("Get from database")
	userData, err := s.Repo.GetAllUsers(ctx)
	if err != nil {
		s.Log.Error("Failed to get data from database")
		return nil, err
	}
	s.Log.Info("[GetUserList] Success")
	return userData, nil

}

func (s *AuthServiceImpl) GetUserById(ctx context.Context, id string) (res dto.User, err error) {
	// info: get data from redis
	redisClient := s.RedisClient.Client
	cacheKey := fmt.Sprintf("user_%s", id)
	val, err := redisClient.Get(ctx, cacheKey).Result()

	// if data not found
	if err == redis.Nil {
		// get data from database
		s.Log.Info("Get from database")
		userData, err := s.Repo.GetUserByID(ctx, id)
		if err != nil {
			s.Log.Error("Failed to get data from database")
			return res, err
		}

		// set userData to cache
		cacheData, err := json.Marshal(userData)
		if err != nil {
			s.Log.Error("Failed to marshal user data")
			return res, err
		}
		if redisClient != nil {
			err = redisClient.Set(ctx, cacheKey, cacheData, 20*time.Minute).Err()
			if err != nil {
				s.Log.Error("Failed to set user cache")
			}
		} else {
			s.Log.Warn("Redis client is nil, skipping cache set")
		}

		return userData, nil
	} else if err != nil {
		s.Log.Error("Failed to get data from cache")
		return res, err
	} else {
		// Jika data ditemukan di Redis, unmarshall data
		s.Log.Info("Cache hit, using cached data")
		err = json.Unmarshal([]byte(val), &res)
		if err != nil {
			s.Log.Error("Failed to unmarshal cached data")
			return res, err
		}
		s.Log.Info("[GetUserByID] Success")
		return res, nil
	}
}

func (s *AuthServiceImpl) GetUserByUsername(ctx context.Context, username string) (res dto.User, err error) {
	// info: get data from redis
	redisClient := s.RedisClient.Client
	cacheKey := fmt.Sprintf("user_%s", username)
	val, err := redisClient.Get(ctx, cacheKey).Result()

	// if data not found
	if err == redis.Nil {
		// get data from database
		s.Log.Info("Get from database")
		userData, err := s.Repo.GetUserByUsername(ctx, username)
		if err != nil {
			s.Log.Error("Failed to get data from database")
			return res, err
		}

		// set userData to cache
		cacheData, err := json.Marshal(userData)
		if err != nil {
			s.Log.Error("Failed to marshal user data")
			return res, err
		}
		if redisClient != nil {
			err = redisClient.Set(ctx, cacheKey, cacheData, 20*time.Minute).Err()
			if err != nil {
				s.Log.Error("Failed to set user cache")
			}
		} else {
			s.Log.Warn("Redis client is nil, skipping cache set")
		}

		return userData, nil
	} else if err != nil {
		s.Log.Error("Failed to get data from cache")
		return res, err
	} else {
		// Jika data ditemukan di Redis, unmarshall data
		s.Log.Info("Cache hit, using cached data")
		err = json.Unmarshal([]byte(val), &res)
		if err != nil {
			s.Log.Error("Failed to unmarshal cached data")
			return res, err
		}
		s.Log.Info("[GetUserByID] Success")
		return res, nil
	}
}

func (s *AuthServiceImpl) ValidatePassword(ctx context.Context, password, hashedPassword string) error {
	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
}

func (s *AuthServiceImpl) CreateToken(ctx context.Context, dataAuth *dto.User) (token string, err error) {
	// info: create token
	secret := s.Env.JWTSecretKey
	expirationTime := time.Now().Add(time.Hour * time.Duration(s.Env.JWTExpiresIn)) // Use configured expiration time
	jti, err := uuid.NewV4()
	if err != nil {
		s.Log.Error("Failed to generate UUID for jti: " + err.Error())
		return "", err
	}
	claims := jwt.MapClaims{
		"id":        dataAuth.ID.String(),
		"username":  dataAuth.Username,
		"email":     dataAuth.Email,
		"firstName": dataAuth.FirstName,
		"lastName":  dataAuth.LastName,
		"role":      dataAuth.Role,
		"sub":       dataAuth.ID.String(),            // Subject (user identifier)
		"iss":       s.Env.AppName,                   // Issuer
		"aud":       jwt.ClaimStrings{s.Env.AppName}, // Audience
		"typ":       "JWT",                           // Type
		"exp":       expirationTime.Unix(),
		"iat":       time.Now().Unix(),
		"jti":       jti, // Unique token ID
	}

	jwtToken := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := jwtToken.SignedString([]byte(secret))
	if err != nil {
		s.Log.Error("Failed to create token: " + err.Error())
		return "", err
	}

	s.RedisClient.Client.Set(ctx, fmt.Sprintf("token_jti_%s", jti),
		dataAuth.ID.String(), time.Until(expirationTime)).Err()

	return tokenString, nil
}

// CreateRefreshToken creates a long-lived refresh token (7 days)
func (s *AuthServiceImpl) CreateRefreshToken(ctx context.Context, userID string) (token string, err error) {
	secret := s.Env.JWTSecretKey                         // Can use different secret for extra security
	expirationTime := time.Now().Add(24 * time.Hour * 7) // 7 days
	refreshJTI, err := uuid.NewV4()
	if err != nil {
		s.Log.Error("Failed to generate UUID for jti: " + err.Error())
		return "", err
	}

	claims := jwt.MapClaims{
		"sub": userID,
		"iss": s.Env.AppName,
		"aud": jwt.ClaimStrings{s.Env.AppName},
		"typ": "refresh", // Mark as refresh token
		"exp": expirationTime.Unix(),
		"iat": time.Now().Unix(),
		"jti": refreshJTI,
	}

	jwtToken := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := jwtToken.SignedString([]byte(secret))
	if err != nil {
		s.Log.Error("Failed to create refresh token: " + err.Error())
		return "", err
	}

	// Store refresh token in Redis for validation
	s.RedisClient.Client.Set(ctx, fmt.Sprintf("refresh_jti_%s", refreshJTI),
		userID, time.Until(expirationTime)).Err()

	s.Log.Info(fmt.Sprintf("Refresh token created for user: %s", userID))
	return tokenString, nil
}

// ValidateRefreshToken validates the refresh token and returns the user ID
func (s *AuthServiceImpl) ValidateRefreshToken(ctx context.Context, tokenString string) (userID string, err error) {
	// Parse refresh token
	token, err := jwt.ParseWithClaims(tokenString, jwt.MapClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(s.Env.JWTSecretKey), nil
	})

	if err != nil {
		s.Log.Error("Failed to parse refresh token: " + err.Error())
		return "", err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return "", errors.New("invalid refresh token claims")
	}

	// Check token type
	tokenType, ok := claims["typ"].(string)
	if !ok || tokenType != "refresh" {
		return "", errors.New("token is not a refresh token")
	}

	jti, ok := claims["jti"].(string)
	if !ok {
		return "", errors.New("jti not found in token")
	}

	// Check if refresh token is revoked in Redis
	_, err = s.RedisClient.Client.Get(ctx, fmt.Sprintf("refresh_jti_%s", jti)).Result()
	if err == redis.Nil {
		s.Log.Warn(fmt.Sprintf("Refresh token revoked or expired: %s", jti))
		return "", errors.New("refresh token has been revoked or expired")
	}
	if err != nil {
		s.Log.Error("Redis error while validating refresh token: " + err.Error())
		return "", err
	}

	userID, ok = claims["sub"].(string)
	if !ok {
		return "", errors.New("user id not found in token")
	}

	s.Log.Info(fmt.Sprintf("Refresh token validated for user: %s", userID))
	return userID, nil
}

// RevokeToken revokes a token (adds it to blacklist)
func (s *AuthServiceImpl) RevokeToken(ctx context.Context, jti string, tokenType string) error {
	var prefix string
	var ttl time.Duration

	if tokenType == "access" {
		prefix = "token_jti_"
		ttl = 15 * time.Minute
	} else if tokenType == "refresh" {
		prefix = "refresh_jti_"
		ttl = 24 * time.Hour * 7
	} else {
		return errors.New("invalid token type")
	}

	// Add to blacklist in Redis (key exists = revoked)
	err := s.RedisClient.Client.Set(ctx, fmt.Sprintf("%s_revoked_%s", prefix, jti),
		true, ttl).Err()

	if err != nil {
		s.Log.Error(fmt.Sprintf("Failed to revoke %s token: %s", tokenType, err.Error()))
		return err
	}

	s.Log.Info(fmt.Sprintf("%s token revoked: %s", tokenType, jti))
	return nil
}

// Register creates a new user account and returns access and refresh tokens
func (s *AuthServiceImpl) Register(ctx context.Context, req *dto.RegisterRequest) (token string, refreshToken string, err error) {
	// Validate input
	if req.Username == "" || req.Password == "" || req.Email == "" {
		s.Log.Error("Register: Missing required fields")
		return "", "", errors.New("username, password, and email are required")
	}

	// Check if username already exists
	existingUser, err := s.Repo.GetUserByUsername(ctx, req.Username)
	if err == nil && existingUser.ID.String() != "" {
		s.Log.Warn(fmt.Sprintf("Register: Username already exists: %s", req.Username))
		return "", "", errors.New("username already exists")
	}

	// Check if email already exists
	existingUserEmail, err := s.Repo.GetUserByID(ctx, req.Email)
	if err == nil && existingUserEmail.Email == req.Email {
		s.Log.Warn(fmt.Sprintf("Register: Email already exists: %s", req.Email))
		return "", "", errors.New("email already registered")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		s.Log.Error("Register: Failed to hash password: " + err.Error())
		return "", "", err
	}

	id, err := uuid.NewV4()
	if err != nil {
		s.Log.Error("Register: Failed to generate UUID: " + err.Error())
		return "", "", err
	}

	// Create new user
	newUser := &dto.User{
		ID:        id,
		Username:  req.Username,
		Password:  string(hashedPassword),
		Email:     req.Email,
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Role:      "user", // Default role
	}

	// Save user to database
	createdUser, err := s.Repo.CreateUser(ctx, newUser)
	if err != nil {
		s.Log.Error("Register: Failed to create user: " + err.Error())
		return "", "", err
	}

	// Create access token
	token, err = s.CreateToken(ctx, createdUser)
	if err != nil {
		s.Log.Error("Register: Failed to create access token: " + err.Error())
		return "", "", err
	}

	// Create refresh token
	refreshToken, err = s.CreateRefreshToken(ctx, createdUser.ID.String())
	if err != nil {
		s.Log.Error("Register: Failed to create refresh token: " + err.Error())
		return "", "", err
	}

	s.Log.Info(fmt.Sprintf("User registered successfully: %s", createdUser.ID.String()))
	return token, refreshToken, nil
}

// get user info from token
func (s *AuthServiceImpl) GetUserInfo(ctx context.Context, token string) (res dto.UserInfoResponse, err error) {
	//decode token
	claims := jwt.MapClaims{}
	_, err = jwt.ParseWithClaims(token, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(s.Env.JWTSecretKey), nil
	})
	if err != nil {
		s.Log.Error("Failed to parse token: " + err.Error())
		return res, err
	}

	// Extract claims safely, handling nil values and type conversions
	if sub, ok := claims["sub"].(string); ok {
		res.Sub = sub
	}
	if firstName, ok := claims["firstName"].(string); ok {
		res.FirstName = firstName
	}
	if lastName, ok := claims["lastName"].(string); ok {
		res.LastName = lastName
	}
	if email, ok := claims["email"].(string); ok {
		res.Email = email
	}
	if role, ok := claims["role"].(string); ok {
		res.Role = role
	}
	if username, ok := claims["username"].(string); ok {
		res.Username = username
	}

	if res.Sub != "" {
		s.Log.Info(fmt.Sprintf("User info retrieved successfully for sub: %s", res.Sub))
	}
	return res, nil
}
