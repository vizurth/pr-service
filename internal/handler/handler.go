// Package handler содержит HTTP-обработчики приложения.
package handler

import (
	"errors"
	"net/http"

	"avito-test-quest/internal/apperror"
	"avito-test-quest/internal/logger"
	"avito-test-quest/internal/models"
	"avito-test-quest/internal/service"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Handler реализует все HTTP-обработчики приложения.
type Handler struct {
	service service.Service
	router  *gin.Engine
}

// New создаёт новый экземпляр Handler.
func New(svc service.Service, router *gin.Engine) AllHandlers {
	return &Handler{
		service: svc,
		router:  router,
	}
}

// InitRoutes регистрирует все маршруты приложения.
func (h *Handler) InitRoutes() {
	h.router.GET("/health", h.HealthCheck)

	teamGroup := h.router.Group("/team")
	{
		teamGroup.POST("/add", h.CreateTeam)
		teamGroup.GET("/get", h.GetTeam)
	}

	usersGroup := h.router.Group("/users")
	{
		usersGroup.POST("/setIsActive", h.SetIsActive)
		usersGroup.GET("/getReview", h.GetUserReviews)
	}

	prGroup := h.router.Group("/pullRequest")
	{
		prGroup.POST("/create", h.CreatePullRequest)
		prGroup.POST("/merge", h.MergePullRequest)
		prGroup.POST("/reassign", h.ReassignReviewer)
	}

	h.router.GET("/stats", h.GetStats)
}

// bindJSON десериализует тело запроса в v.
// При ошибке отвечает 400 Bad Request и возвращает false.
func (h *Handler) bindJSON(c *gin.Context, v any) bool {
	if err := c.ShouldBindJSON(v); err != nil {
		ctx := c.Request.Context()
		logger.GetOrCreateLoggerFromCtx(ctx).Warn(ctx, "invalid request body", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return false
	}
	return true
}

// respondError преобразует бизнес-ошибку в соответствующий HTTP-ответ.
func (h *Handler) respondError(c *gin.Context, err error) {
	ctx := c.Request.Context()
	log := logger.GetOrCreateLoggerFromCtx(ctx)

	type errBody struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	}

	switch {
	case errors.Is(err, apperror.ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": errBody{"NOT_FOUND", "resource not found"}})
	case errors.Is(err, apperror.ErrTeamExists):
		c.JSON(http.StatusConflict, gin.H{"error": errBody{"TEAM_EXISTS", "team already exists"}})
	case errors.Is(err, apperror.ErrPRExists):
		c.JSON(http.StatusConflict, gin.H{"error": errBody{"PR_EXISTS", "pull request id already exists"}})
	case errors.Is(err, apperror.ErrPRMerged):
		c.JSON(http.StatusConflict, gin.H{"error": errBody{"PR_MERGED", "cannot modify a merged pull request"}})
	case errors.Is(err, apperror.ErrNotAssigned):
		c.JSON(http.StatusConflict, gin.H{"error": errBody{"NOT_ASSIGNED", "reviewer is not assigned to this pull request"}})
	case errors.Is(err, apperror.ErrNoCandidate):
		c.JSON(http.StatusConflict, gin.H{"error": errBody{"NO_CANDIDATE", "no active replacement candidate in team"}})
	default:
		log.Error(ctx, "internal server error", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}

// ==================== Team ====================

// CreateTeam godoc
// POST /team/add — создаёт команду с участниками.
func (h *Handler) CreateTeam(c *gin.Context) {
	var input models.CreateTeamInput
	if !h.bindJSON(c, &input) {
		return
	}

	ctx := c.Request.Context()
	tm, err := h.service.CreateTeam(ctx, input)
	if err != nil {
		h.respondError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{"team": tm})
}

// GetTeam godoc
// GET /team/get — возвращает команду по team_name.
func (h *Handler) GetTeam(c *gin.Context) {
	ctx := c.Request.Context()

	teamName := c.Query("team_name")
	if teamName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "team_name query param is required"})
		return
	}

	tm, err := h.service.GetTeam(ctx, teamName)
	if err != nil {
		h.respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, tm)
}

// ==================== User ====================

// SetIsActive godoc
// POST /users/setIsActive — изменяет флаг активности пользователя.
func (h *Handler) SetIsActive(c *gin.Context) {
	var input models.SetIsActiveInput
	if !h.bindJSON(c, &input) {
		return
	}

	ctx := c.Request.Context()
	u, err := h.service.SetIsActive(ctx, input)
	if err != nil {
		h.respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"user": u})
}

// GetUserReviews godoc
// GET /users/getReview — возвращает PR, где пользователь является ревьювером.
func (h *Handler) GetUserReviews(c *gin.Context) {
	ctx := c.Request.Context()

	userID := c.Query("user_id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "user_id query param is required"})
		return
	}

	out, err := h.service.GetUserReviews(ctx, userID)
	if err != nil {
		h.respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, out)
}

// ==================== Pull Request ====================

// CreatePullRequest godoc
// POST /pullRequest/create — создаёт PR и назначает до 2 ревьюверов.
func (h *Handler) CreatePullRequest(c *gin.Context) {
	var input models.CreatePullRequestInput
	if !h.bindJSON(c, &input) {
		return
	}

	ctx := c.Request.Context()
	pr, err := h.service.CreatePullRequest(ctx, input)
	if err != nil {
		h.respondError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{"pr": pr})
}

// MergePullRequest godoc
// POST /pullRequest/merge — помечает PR как MERGED (идемпотентно).
func (h *Handler) MergePullRequest(c *gin.Context) {
	var input models.MergePullRequestInput
	if !h.bindJSON(c, &input) {
		return
	}

	ctx := c.Request.Context()
	pr, err := h.service.MergePullRequest(ctx, input)
	if err != nil {
		h.respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"pr": pr})
}

// ReassignReviewer godoc
// POST /pullRequest/reassign — переназначает ревьювера на другого из команды.
func (h *Handler) ReassignReviewer(c *gin.Context) {
	var input models.ReassignReviewerInput
	if !h.bindJSON(c, &input) {
		return
	}

	ctx := c.Request.Context()
	out, err := h.service.ReassignReviewer(ctx, input)
	if err != nil {
		h.respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"pr": out.PR, "replaced_by": out.ReplacedBy})
}

// ==================== Health ====================

// HealthCheck godoc
// GET /health — проверка работоспособности сервиса.
func (h *Handler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// ==================== Stats ====================

// GetStats godoc
// GET /stats — возвращает статистику по ревьюверам и PR.
func (h *Handler) GetStats(c *gin.Context) {
	ctx := c.Request.Context()

	stats, err := h.service.GetStats(ctx)
	if err != nil {
		h.respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, stats)
}

// проверка реализации интерфейса AllHandlers на этапе компиляции.
var _ AllHandlers = (*Handler)(nil)
