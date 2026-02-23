//go:build wireinject
// +build wireinject

package main

import (
	"github.com/ariashabry/boilerplate-auth-go-gin-jwt/helpers/env"
	"github.com/ariashabry/boilerplate-auth-go-gin-jwt/helpers/log"
	"github.com/ariashabry/boilerplate-auth-go-gin-jwt/infras"
	"github.com/ariashabry/boilerplate-auth-go-gin-jwt/internal/domains/auth/repository"
	"github.com/ariashabry/boilerplate-auth-go-gin-jwt/internal/domains/auth/service"
	"github.com/ariashabry/boilerplate-auth-go-gin-jwt/internal/handler/auth"
	"github.com/ariashabry/boilerplate-auth-go-gin-jwt/internal/migration"
	transport "github.com/ariashabry/boilerplate-auth-go-gin-jwt/transport/http"
	"github.com/gin-gonic/gin"
	"github.com/google/wire"
)

// Wiring for configurations
var configurations = wire.NewSet(
	env.Get,
)

// Wiring for persistences (infrastructure)
var persistences = wire.NewSet(
	infras.ProvideRedis,
	infras.ProvidePostgresConn,
)

// Wiring for auth domain
var authDomain = wire.NewSet(
	service.ProvideAuthServiceImpl,
	wire.Bind(new(service.AuthService), new(*service.AuthServiceImpl)),
	repository.ProvideAuthRepositoryPostgresImpl,
	wire.Bind(new(repository.AuthRepositoryPostgres), new(*repository.AuthRepositoryPostgresImpl)),
)

// Wiring for all domains
var domains = wire.NewSet(
	authDomain,
)

// Wiring for HTTP routing
var routing = wire.NewSet(
	wire.Struct(new(transport.DomainHandlers), "*"),
	auth.ProvideAuthHandler,
	provideGinEngine,
	transport.ProvideRouter,
)

// Wiring for migrations
var migrations = wire.NewSet(
	migration.ProvideMigrationService,
)

// provideGinEngine creates a new Gin engine
func provideGinEngine() *gin.Engine {
	return gin.New()
}

// Wiring for everything
func InitializeService(l *log.AppLog) *transport.HTTP {
	wire.Build(
		// configurations
		configurations,
		// persistences
		persistences,
		// domains
		domains,
		// routing
		routing,
		// HTTP transport
		transport.ProvideHTTP,
	)
	return &transport.HTTP{}
}

// InitializeMigrations wires up the migration service
func InitializeMigrations(l *log.AppLog) *migration.MigrationServiceImpl {
	wire.Build(
		// configurations
		configurations,
		// persistences
		persistences,
		// migrations
		migrations,
	)
	return nil
}
