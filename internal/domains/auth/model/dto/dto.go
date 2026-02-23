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
	ExpiresIn        int    `json:"expiresIn"`
	ExpiresAt        int64  `json:"expiresAt"`
	TokenType        string `json:"tokenType"`
	RefreshToken     string `json:"refreshToken"`
	RefreshExpiresIn int    `json:"refreshExpiresIn"`
	RefreshExpiresAt int64  `json:"refreshExpiresAt"`
}

type LoginResponse struct {
	AccessToken      string `json:"accessToken"`
	AccessExpiresIn  int    `json:"accessExpiresIn"`
	AccessExpiresAt  int64  `json:"accessExpiresAt"`
	TokenType        string `json:"tokenType"`
	RefreshToken     string `json:"refreshToken"`
	RefreshExpiresIn int    `json:"refreshExpiresIn"`
	RefreshExpiresAt int64  `json:"refreshExpiresAt"`
	UserID           string `json:"userID"`
	RoleName         string `json:"roleName"`
}

type UserInfoResponse struct {
	Sub                 *string `json:"sub,omitempty"`
	Name                *string `json:"name,omitempty"`
	GivenName           *string `json:"givenName,omitempty"`
	MiddleName          *string `json:"middleName,omitempty"`
	Nickname            *string `json:"nickname,omitempty"`
	Profile             *string `json:"profile,omitempty"`
	Picture             *string `json:"picture,omitempty"`
	Website             *string `json:"website,omitempty"`
	Email               *string `json:"email,omitempty"`
	EmailVerified       *bool   `json:"emailVerified,omitempty"`
	Gender              *string `json:"gender,omitempty"`
	PhoneNumber         *string `json:"phoneNumber,omitempty"`
	PhoneNumberVerified *bool   `json:"phoneNumberVerified,omitempty"`
	Username            *string `json:"username,omitempty"`
	UpdatedAt           *int    `json:"updatedAt,omitempty"`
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
