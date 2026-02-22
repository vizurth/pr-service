// Package apperror содержит sentinel-ошибки бизнес-логики приложения.
package apperror

import "errors"

// Ошибки уровня бизнес-логики.
var (
	// ErrNotFound возвращается, когда запрошенная сущность не найдена.
	ErrNotFound = errors.New("NOT_FOUND")

	// ErrTeamExists возвращается при попытке создать команду с уже существующим именем.
	ErrTeamExists = errors.New("TEAM_EXISTS")

	// ErrPRExists возвращается при попытке создать PR с уже существующим ID.
	ErrPRExists = errors.New("PR_EXISTS")

	// ErrPRMerged возвращается при попытке изменить уже смерженный PR.
	ErrPRMerged = errors.New("PR_MERGED")

	// ErrNotAssigned возвращается, когда ревьювер не назначен на данный PR.
	ErrNotAssigned = errors.New("NOT_ASSIGNED")

	// ErrNoCandidate возвращается, когда нет доступных кандидатов для замены ревьювера.
	ErrNoCandidate = errors.New("NO_CANDIDATE")
)
