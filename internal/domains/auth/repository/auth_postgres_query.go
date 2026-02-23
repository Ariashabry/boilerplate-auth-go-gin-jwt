package repository

import (
	"context"

	"github.com/ariashabry/boilerplate-auth-go-gin-jwt/internal/domains/auth/model/dto"
)

type AuthPostgresRepo interface {
	GetAllUsers(ctx context.Context) ([]dto.User, error)
	GetUserByID(ctx context.Context, id string) (dto.User, error)
	GetUserByUsername(ctx context.Context, username string) (dto.User, error)
	CreateUser(ctx context.Context, user *dto.User) (*dto.User, error)
}

func (repo *AuthRepositoryPostgresImpl) GetAllUsers(ctx context.Context) ([]dto.User, error) {
	query := `SELECT id, username, password, email, role, first_name, last_name, created_at, updated_at FROM users`
	var users []dto.User
	// Use Read connection for read operations
	err := repo.DB.Read.Raw(query).Scan(&users).Error
	if err != nil {
		return nil, err
	}
	return users, nil
}

func (repo *AuthRepositoryPostgresImpl) GetUserByID(ctx context.Context, id string) (dto.User, error) {
	var user dto.User
	err := repo.DB.Read.Where("id = ?", id).First(&user).Error
	if err != nil {
		return dto.User{}, err
	}
	return user, nil
}

func (repo *AuthRepositoryPostgresImpl) GetUserByUsername(ctx context.Context, username string) (dto.User, error) {
	var user dto.User
	err := repo.DB.Read.Where("username = ?", username).First(&user).Error
	if err != nil {
		return dto.User{}, err
	}
	return user, nil
}

func (repo *AuthRepositoryPostgresImpl) CreateUser(ctx context.Context, user *dto.User) (*dto.User, error) {
	// Use Write connection for write operations
	err := repo.DB.Write.WithContext(ctx).Create(user).Error
	if err != nil {
		return nil, err
	}
	return user, nil
}
