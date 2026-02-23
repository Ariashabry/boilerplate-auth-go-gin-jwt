package model

import (
	"github.com/ariashabry/boilerplate-auth-go-gin-jwt/internal/domains/auth/model/dto"
	"github.com/ariashabry/boilerplate-auth-go-gin-jwt/internal/migration"
)

// RegisterAuthModels registers auth domain models for migration
func RegisterAuthModels(migrationService *migration.MigrationServiceImpl) {
	migrationService.RegisterModels(&dto.User{})
}
