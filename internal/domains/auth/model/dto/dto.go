package dto

import (
	"time"

	"github.com/gofrs/uuid"
)

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refreshToken" binding:"required"`
}

type RegisterRequest struct {
	Username  string `json:"username"`
	Password  string `json:"password"`
	Email     string `json:"email"`
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
}

type RegisterResponse struct {
	AccessToken      string `json:"accessToken"`
	ExpiresIn        int64  `json:"expiresIn"`
	ExpiresAt        string `json:"expiresAt"`
	TokenType        string `json:"tokenType"`
	RefreshToken     string `json:"refreshToken"`
	RefreshExpiresIn int64  `json:"refreshExpiresIn"`
	RefreshExpiresAt string `json:"refreshExpiresAt"`
}

type LoginResponse struct {
	AccessToken      string `json:"accessToken"`
	AccessExpiresIn  int64  `json:"accessExpiresIn"`
	AccessExpiresAt  string `json:"accessExpiresAt"`
	TokenType        string `json:"tokenType"`
	RefreshToken     string `json:"refreshToken"`
	RefreshExpiresIn int64  `json:"refreshExpiresIn"`
	RefreshExpiresAt string `json:"refreshExpiresAt"`
	UserID           string `json:"userID"`
	RoleName         string `json:"roleName"`
}

type UserInfoResponse struct {
	Sub       string `json:"sub,omitempty"`
	FirstName string `json:"firstName,omitempty"`
	LastName  string `json:"lastName,omitempty"`
	Email     string `json:"email,omitempty"`
	Role      string `json:"role,omitempty"`
	Username  string `json:"username,omitempty"`
}

type User struct {
	ID        uuid.UUID `json:"id" gorm:"column:id;primaryKey;type:uuid;default:gen_random_uuid();not null"`
	Username  string    `json:"username" gorm:"column:username;unique;not null"`
	Password  string    `json:"password" gorm:"column:password;not null"`
	Email     string    `json:"email" gorm:"column:email;unique;not null"`
	Role      string    `json:"role" gorm:"column:role;not null"`
	FirstName string    `json:"firstName" gorm:"column:first_name"`
	LastName  string    `json:"lastName" gorm:"column:last_name"`
	CreatedAt time.Time `json:"createdAt" gorm:"column:created_at;autoCreateTime:milli"`
	UpdatedAt time.Time `json:"updatedAt" gorm:"column:updated_at;autoUpdateTime:milli"`
	DeletedAt time.Time `json:"deletedAt" gorm:"column:deleted_at"`
	DeletedBy string    `json:"deletedBy" gorm:"column:deleted_by"`
}

func (User) TableName() string {
	return "user"
}

type Users []User
