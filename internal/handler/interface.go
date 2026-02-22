// Package handler содержит HTTP-обработчики и интерфейсы приложения.
package handler

import "github.com/gin-gonic/gin"

// Router регистрирует маршруты приложения.
type Router interface {
	InitRoutes()
}

// TeamHandler интерфейс для работы с командами.
type TeamHandler interface {
	// CreateTeam POST /team/add — создаёт команду с участниками.
	CreateTeam(c *gin.Context)
	// GetTeam GET /team/get — возвращает команду по team_name.
	GetTeam(c *gin.Context)
}

// UserHandler интерфейс для работы с пользователями.
type UserHandler interface {
	// SetIsActive POST /users/setIsActive — изменяет флаг активности пользователя.
	SetIsActive(c *gin.Context)
	// GetUserReviews GET /users/getReview — возвращает PR, где пользователь является ревьювером.
	GetUserReviews(c *gin.Context)
}

// PullRequestHandler интерфейс для работы с Pull Request.
type PullRequestHandler interface {
	// CreatePullRequest POST /pullRequest/create — создаёт PR и назначает до 2 ревьюверов.
	CreatePullRequest(c *gin.Context)
	// MergePullRequest POST /pullRequest/merge — помечает PR как MERGED (идемпотентно).
	MergePullRequest(c *gin.Context)
	// ReassignReviewer POST /pullRequest/reassign — переназначает ревьювера.
	ReassignReviewer(c *gin.Context)
}

// HealthHandler интерфейс для проверки работоспособности.
type HealthHandler interface {
	// HealthCheck GET /health — проверка работоспособности сервиса.
	HealthCheck(c *gin.Context)
}

// StatsHandler интерфейс для получения статистики.
type StatsHandler interface {
	// GetStats GET /stats — возвращает статистику по ревьюверам и PR.
	GetStats(c *gin.Context)
}

// AllHandlers объединяет все интерфейсы обработчиков.
type AllHandlers interface {
	Router
	TeamHandler
	UserHandler
	PullRequestHandler
	HealthHandler
	StatsHandler
}
