// package service orquestra as regras de negócio e o repo
package service

import (
	"context"
	"errors"

	"github.com/sousalelet/ai-usage-tracker/api/internal/domain"
)

var (
	ErrDuplicate    = errors.New("evento já registrado")
	ErrNotFound     = errors.New("developer sem dados")
	ErrInvalidToken = errors.New("next_token inválido")
)

// repository é o que o service precisa do banco ser uma interface permite testar sem DynamoDB
type Repository interface {
	Save(ctx context.Context, e domain.Event) error
	List(ctx context.Context, developerID string, limit int, token string) ([]domain.Event, string, error)
	ByMonth(ctx context.Context, developerID, month string) ([]domain.Event, error)
}

type Usage struct{ repo Repository }

func NewUsage(repo Repository) *Usage { return &Usage{repo: repo} }

func (u *Usage) Record(ctx context.Context, e domain.Event) error {
	return u.repo.Save(ctx, e)
}

// events devolve uma página de eventos, do mais recente para o mais antigo
func (u *Usage) Events(ctx context.Context, developerID string, limit int, token string) ([]domain.Event, string, error) {
	events, next, err := u.repo.List(ctx, developerID, limit, token)
	if err != nil {
		return nil, "", err
	}
	if len(events) == 0 && token == "" {
		return nil, "", ErrNotFound
	}
	return events, next, nil
}

// summary devolve ErrNotFound só quando a pessoa não tem nenhum evento
// mês sem uso de alguém conhecido devolve um resumo zerado
func (u *Usage) Summary(ctx context.Context, developerID, month string) (domain.Summary, error) {
	events, err := u.repo.ByMonth(ctx, developerID, month)
	if err != nil {
		return domain.Summary{}, err
	}
	if len(events) == 0 {
		if _, _, err := u.Events(ctx, developerID, 1, ""); err != nil {
			return domain.Summary{}, err
		}
	}
	return domain.BuildSummary(developerID, month, events), nil
}
