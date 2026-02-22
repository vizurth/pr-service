// Package service содержит бизнес-логику приложения.
package service

import (
	"avito-test-quest/internal/apperror"
	"avito-test-quest/internal/logger"
	"avito-test-quest/internal/models"
	"avito-test-quest/internal/repository"
	"context"
	"time"

	"go.uber.org/zap"
)

// service реализует интерфейс Service.
type service struct {
	repo repository.Repository
}

// New создаёт новый экземпляр сервиса.
func New(repo repository.Repository) Service {
	return &service{repo: repo}
}

// timePtr форматирует ненулевое время в указатель на строку RFC3339.
// Возвращает nil, если время нулевое или указатель nil.
func timePtr(t *time.Time) *string {
	if t == nil || t.IsZero() {
		return nil
	}
	s := t.UTC().Format(time.RFC3339)
	return &s
}

// timePtrFromValue оборачивает time.Time значение (не указатель).
func timePtrFromValue(t time.Time) *string {
	if t.IsZero() {
		return nil
	}
	s := t.UTC().Format(time.RFC3339)
	return &s
}

// prModelToDTO конвертирует PullRequestModel + список ревьюверов в DTO.
func prModelToDTO(pr *repository.PullRequestModel, reviewers []string) *models.PullRequest {
	return &models.PullRequest{
		PullRequestID:     pr.PullRequestID,
		PullRequestName:   pr.PullRequestName,
		AuthorID:          pr.AuthorID,
		Status:            pr.Status,
		AssignedReviewers: reviewers,
		CreatedAt:         timePtrFromValue(pr.CreatedAt),
		MergedAt:          timePtr(pr.MergedAt),
	}
}

// ==================== Team ====================

func (s *service) CreateTeam(ctx context.Context, input models.CreateTeamInput) (*models.Team, error) {
	log := logger.GetOrCreateLoggerFromCtx(ctx)

	exists, err := s.repo.TeamExists(ctx, input.TeamName)
	if err != nil {
		log.Error(ctx, "failed to check team exists", zap.Error(err))
		return nil, err
	}
	if exists {
		return nil, apperror.ErrTeamExists
	}

	teamModel, err := s.repo.CreateTeam(ctx, input.TeamName)
	if err != nil {
		log.Error(ctx, "failed to create team", zap.Error(err))
		return nil, err
	}

	for _, m := range input.Members {
		ue, err := s.repo.UserExists(ctx, m.UserID)
		if err != nil {
			log.Error(ctx, "failed to check user exists", zap.Error(err))
			return nil, err
		}
		if ue {
			if _, err := s.repo.UpdateUser(ctx, m.UserID, m.Username, teamModel.ID, m.IsActive); err != nil {
				log.Error(ctx, "failed to update user", zap.Error(err))
				return nil, err
			}
		} else {
			if _, err := s.repo.CreateUser(ctx, m.UserID, m.Username, teamModel.ID, m.IsActive); err != nil {
				log.Error(ctx, "failed to create user", zap.Error(err))
				return nil, err
			}
		}
	}

	users, err := s.repo.GetUsersByTeamID(ctx, teamModel.ID)
	if err != nil {
		log.Error(ctx, "failed to fetch team users", zap.Error(err))
		return nil, err
	}

	members := make([]models.TeamMember, 0, len(users))
	for _, u := range users {
		members = append(members, models.TeamMember{
			UserID:   u.UserID,
			Username: u.Username,
			IsActive: u.IsActive,
		})
	}

	return &models.Team{TeamName: teamModel.TeamName, Members: members}, nil
}

func (s *service) GetTeam(ctx context.Context, teamName string) (*models.Team, error) {
	log := logger.GetOrCreateLoggerFromCtx(ctx)

	tm, err := s.repo.GetTeamByName(ctx, teamName)
	if err != nil {
		log.Info(ctx, "team not found", zap.String("team", teamName), zap.Error(err))
		return nil, apperror.ErrNotFound
	}

	users, err := s.repo.GetUsersByTeamID(ctx, tm.ID)
	if err != nil {
		log.Error(ctx, "failed to get users by team id", zap.Error(err))
		return nil, err
	}

	members := make([]models.TeamMember, 0, len(users))
	for _, u := range users {
		members = append(members, models.TeamMember{
			UserID:   u.UserID,
			Username: u.Username,
			IsActive: u.IsActive,
		})
	}

	return &models.Team{TeamName: tm.TeamName, Members: members}, nil
}

// ==================== User ====================

func (s *service) SetIsActive(ctx context.Context, input models.SetIsActiveInput) (*models.User, error) {
	log := logger.GetOrCreateLoggerFromCtx(ctx)

	exists, err := s.repo.UserExists(ctx, input.UserID)
	if err != nil {
		log.Error(ctx, "failed to check user exists", zap.Error(err))
		return nil, err
	}
	if !exists {
		return nil, apperror.ErrNotFound
	}

	u, err := s.repo.SetIsActive(ctx, input.UserID, input.IsActive)
	if err != nil {
		log.Error(ctx, "failed to set is_active", zap.Error(err))
		return nil, err
	}

	team, err := s.repo.GetTeamByID(ctx, u.TeamID)
	if err != nil {
		log.Error(ctx, "failed to get team for user", zap.Error(err))
		return nil, err
	}

	return &models.User{
		UserID:   u.UserID,
		Username: u.Username,
		TeamName: team.TeamName,
		IsActive: u.IsActive,
	}, nil
}

func (s *service) GetUserReviews(ctx context.Context, userID string) (*models.UserReviewsOutput, error) {
	log := logger.GetOrCreateLoggerFromCtx(ctx)

	exists, err := s.repo.UserExists(ctx, userID)
	if err != nil {
		log.Error(ctx, "failed to check user exists", zap.Error(err))
		return nil, err
	}
	if !exists {
		return nil, apperror.ErrNotFound
	}

	prs, err := s.repo.GetPRsByReviewerID(ctx, userID)
	if err != nil {
		log.Error(ctx, "failed to get prs by reviewer", zap.Error(err))
		return nil, err
	}

	out := make([]models.PullRequestShort, 0, len(prs))
	for _, p := range prs {
		out = append(out, models.PullRequestShort{
			PullRequestID:   p.PullRequestID,
			PullRequestName: p.PullRequestName,
			AuthorID:        p.AuthorID,
			Status:          p.Status,
		})
	}

	return &models.UserReviewsOutput{UserID: userID, PullRequests: out}, nil
}

// ==================== Pull Request ====================

func (s *service) CreatePullRequest(ctx context.Context, input models.CreatePullRequestInput) (*models.PullRequest, error) {
	log := logger.GetOrCreateLoggerFromCtx(ctx)

	author, err := s.repo.GetUserByID(ctx, input.AuthorID)
	if err != nil {
		log.Info(ctx, "author not found", zap.String("author_id", input.AuthorID), zap.Error(err))
		return nil, apperror.ErrNotFound
	}

	exists, err := s.repo.PullRequestExists(ctx, input.PullRequestID)
	if err != nil {
		log.Error(ctx, "failed to check pr exists", zap.Error(err))
		return nil, err
	}
	if exists {
		return nil, apperror.ErrPRExists
	}

	prModel, err := s.repo.CreatePullRequest(ctx, input.PullRequestID, input.PullRequestName, input.AuthorID)
	if err != nil {
		log.Error(ctx, "failed to create pr", zap.Error(err))
		return nil, err
	}

	candidates, err := s.repo.GetActiveUsersInTeam(ctx, author.TeamID)
	if err != nil {
		log.Error(ctx, "failed to get active users in team", zap.Error(err))
		return nil, err
	}

	assigned := make([]string, 0, 2)
	for _, c := range candidates {
		if c.UserID == input.AuthorID {
			continue
		}
		if len(assigned) >= 2 {
			break
		}
		if err := s.repo.AssignReviewer(ctx, input.PullRequestID, c.UserID); err != nil {
			log.Warn(ctx, "failed to assign reviewer", zap.String("user_id", c.UserID), zap.Error(err))
			continue
		}
		assigned = append(assigned, c.UserID)
	}

	return prModelToDTO(prModel, assigned), nil
}

func (s *service) MergePullRequest(ctx context.Context, input models.MergePullRequestInput) (*models.PullRequest, error) {
	log := logger.GetOrCreateLoggerFromCtx(ctx)

	pr, err := s.repo.GetPullRequestByID(ctx, input.PullRequestID)
	if err != nil {
		log.Info(ctx, "pr not found", zap.String("pull_request_id", input.PullRequestID), zap.Error(err))
		return nil, apperror.ErrNotFound
	}

	// идемпотентность: PR уже смерджен — возвращаем текущее состояние
	if pr.Status == "MERGED" {
		reviewers, err := s.repo.GetReviewersByPRID(ctx, input.PullRequestID)
		if err != nil {
			log.Error(ctx, "failed to get reviewers for merged pr", zap.Error(err))
			return nil, err
		}
		return prModelToDTO(pr, reviewers), nil
	}

	updated, err := s.repo.MergePullRequest(ctx, input.PullRequestID)
	if err != nil {
		log.Error(ctx, "failed to merge pr", zap.Error(err))
		return nil, err
	}

	reviewers, err := s.repo.GetReviewersByPRID(ctx, input.PullRequestID)
	if err != nil {
		log.Error(ctx, "failed to get reviewers after merge", zap.Error(err))
		return nil, err
	}

	return prModelToDTO(updated, reviewers), nil
}

func (s *service) ReassignReviewer(ctx context.Context, input models.ReassignReviewerInput) (*models.ReassignReviewerOutput, error) {
	log := logger.GetOrCreateLoggerFromCtx(ctx)

	prWith, err := s.repo.GetPullRequestWithReviewers(ctx, input.PullRequestID)
	if err != nil {
		log.Info(ctx, "pr not found for reassign", zap.String("pull_request_id", input.PullRequestID), zap.Error(err))
		return nil, apperror.ErrNotFound
	}
	if prWith.PullRequest.Status == "MERGED" {
		return nil, apperror.ErrPRMerged
	}

	assigned, err := s.repo.IsReviewerAssigned(ctx, input.PullRequestID, input.OldReviewerID)
	if err != nil {
		log.Error(ctx, "failed to check reviewer assigned", zap.Error(err))
		return nil, err
	}
	if !assigned {
		return nil, apperror.ErrNotAssigned
	}

	oldUser, err := s.repo.GetUserByID(ctx, input.OldReviewerID)
	if err != nil {
		log.Error(ctx, "failed to get old reviewer", zap.String("user_id", input.OldReviewerID), zap.Error(err))
		return nil, err
	}

	candidates, err := s.repo.GetActiveUsersInTeam(ctx, oldUser.TeamID)
	if err != nil {
		log.Error(ctx, "failed to fetch candidates", zap.Error(err))
		return nil, err
	}

	excluded := make(map[string]struct{}, len(prWith.Reviewers)+1)
	excluded[prWith.PullRequest.AuthorID] = struct{}{}
	for _, r := range prWith.Reviewers {
		excluded[r] = struct{}{}
	}

	var chosen string
	for _, c := range candidates {
		if _, skip := excluded[c.UserID]; skip {
			continue
		}
		chosen = c.UserID
		break
	}
	if chosen == "" {
		return nil, apperror.ErrNoCandidate
	}

	if err := s.repo.ReplaceReviewer(ctx, input.PullRequestID, input.OldReviewerID, chosen); err != nil {
		log.Error(ctx, "failed to replace reviewer", zap.Error(err))
		return nil, err
	}

	updated, err := s.repo.GetPullRequestWithReviewers(ctx, input.PullRequestID)
	if err != nil {
		log.Error(ctx, "failed to fetch updated pr after reassign", zap.Error(err))
		return nil, err
	}

	return &models.ReassignReviewerOutput{
		PR:         prModelToDTO(updated.PullRequest, updated.Reviewers),
		ReplacedBy: chosen,
	}, nil
}

// ==================== Stats ====================

func (s *service) GetStats(ctx context.Context) (*models.StatsOutput, error) {
	log := logger.GetOrCreateLoggerFromCtx(ctx)

	reviewerStatsRaw, err := s.repo.GetReviewerStats(ctx)
	if err != nil {
		log.Error(ctx, "failed to get reviewer stats", zap.Error(err))
		return nil, err
	}

	prStatsRaw, err := s.repo.GetPRStats(ctx)
	if err != nil {
		log.Error(ctx, "failed to get pr stats", zap.Error(err))
		return nil, err
	}

	reviewerStats := make([]models.ReviewerStat, 0, len(reviewerStatsRaw))
	for _, row := range reviewerStatsRaw {
		reviewerStats = append(reviewerStats, models.ReviewerStat{
			UserID:        row.UserID,
			Username:      row.Username,
			AssignedCount: row.AssignedCount,
		})
	}

	prStats := make([]models.PRStat, 0, len(prStatsRaw))
	for _, row := range prStatsRaw {
		prStats = append(prStats, models.PRStat{
			PullRequestID:   row.PullRequestID,
			PullRequestName: row.PullRequestName,
			AuthorID:        row.AuthorID,
			Status:          row.Status,
			ReviewerCount:   row.ReviewerCount,
		})
	}

	return &models.StatsOutput{
		ReviewerStats: reviewerStats,
		PRStats:       prStats,
	}, nil
}

// проверка реализации интерфейса Service на этапе компиляции.
var _ Service = (*service)(nil)
