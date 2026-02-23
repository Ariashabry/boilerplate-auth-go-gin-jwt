package repository

import (
	"github.com/ariashabry/boilerplate-auth-go-gin-jwt/infras"
)

type AuthRepositoryPostgres interface {
	AuthPostgresRepo
}

type AuthRepositoryPostgresImpl struct {
	DB *infras.PostgresConn
}

func ProvideAuthRepositoryPostgresImpl(db *infras.PostgresConn) *AuthRepositoryPostgresImpl {
	return &AuthRepositoryPostgresImpl{DB: db}
}
