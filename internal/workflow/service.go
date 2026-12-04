package workflow

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"aiam/internal/auth"
	"aiam/internal/eventstore"
)

type Service struct {
	db    *sql.DB
	store *eventstore.Store
}

func New(db *sql.DB, store *eventstore.Store) *Service {
	return &Service{db: db, store: store}
}

func requireAdmin(principal *auth.Principal) error {
	if principal == nil {
		return auth.ErrUnauthorized
	}
	if principal.Role != auth.RoleAdmin {
		return auth.ErrForbidden
	}
	return nil
}

func (s *Service) append(ctx context.Context, principal *auth.Principal, aggregateType, aggregateID, eventType string, expectedVersion int, payload any) error {
	var actor *string
	if principal != nil {
		actor = &principal.UserID
	}
	_, _, err := s.store.Append(ctx, eventstore.AppendRequest{
		AggregateType: aggregateType, AggregateID: aggregateID, EventType: eventType, ExpectedVersion: expectedVersion,
		ActorUserID: actor, IdempotencyKey: eventstore.CommandKey(ctx, aggregateType, aggregateID, eventType), Payload: payload,
	})
	return err
}

func (s *Service) appendSystem(ctx context.Context, aggregateType, aggregateID, eventType string, expectedVersion int, payload any) error {
	_, _, err := s.store.Append(ctx, eventstore.AppendRequest{
		AggregateType: aggregateType, AggregateID: aggregateID, EventType: eventType, ExpectedVersion: expectedVersion,
		IdempotencyKey: eventstore.CommandKey(ctx, aggregateType, aggregateID, eventType), Payload: payload,
	})
	return err
}

func (s *Service) CreateRoleTemplate(ctx context.Context, principal *auth.Principal, input CreateRoleTemplateInput) (string, error) {
	if err := requireAdmin(principal); err != nil {
		return "", err
	}
	if strings.TrimSpace(input.Name) == "" {
		return "", fmt.Errorf("%w: template name is required", auth.ErrValidation)
	}
	items, err := normalizeTemplateItems(ctx, input.Items)
	if err != nil {
		return "", err
	}
	templateID := eventstore.NewID(ctx, "role-template")
	payload := roleTemplateCreatedPayload{TemplateID: templateID, Name: strings.TrimSpace(input.Name), Description: input.Description, IsActive: true, Items: items}
	if err := s.append(ctx, principal, "role_template", templateID, "RoleTemplateCreated", 0, payload); err != nil {
		return "", err
	}
	return templateID, nil
}

func (s *Service) UpdateRoleTemplate(ctx context.Context, principal *auth.Principal, templateID string, input UpdateRoleTemplateInput) error {
	if err := requireAdmin(principal); err != nil {
		return err
	}
	template, err := s.GetRoleTemplate(ctx, templateID)
	if err != nil {
		return err
	}
	if input.ExpectedVersion != template.Version {
		return fmt.Errorf("%w: template version conflict", eventstore.ErrVersionConflict)
	}
	if strings.TrimSpace(input.Name) == "" {
		return fmt.Errorf("%w: template name is required", auth.ErrValidation)
	}
	items, err := normalizeTemplateItems(ctx, input.Items)
	if err != nil {
		return err
	}
	payload := roleTemplateUpdatedPayload{TemplateID: templateID, Name: strings.TrimSpace(input.Name), Description: input.Description, IsActive: input.IsActive, Items: items}
	return s.append(ctx, principal, "role_template", templateID, "RoleTemplateUpdated", template.Version, payload)
}

func normalizeTemplateItems(ctx context.Context, input []RoleTemplateItemInput) ([]roleTemplateItemPayload, error) {
	items := make([]roleTemplateItemPayload, 0, len(input))
	for index, item := range input {
		strategy := item.Strategy
		if strategy == "" {
			strategy = "reuse_or_create"
		}
		if strategy != "reuse_or_create" && strategy != "reuse_only" && strategy != "create_new" {
			return nil, fmt.Errorf("%w: invalid template strategy", auth.ErrValidation)
		}
		if strings.TrimSpace(item.Tool) == "" || strings.TrimSpace(item.TaskTitle) == "" {
			return nil, fmt.Errorf("%w: template tool and task title are required", auth.ErrValidation)
		}
		items = append(items, roleTemplateItemPayload{ID: eventstore.NewID(ctx, fmt.Sprintf("role-template-item:%d", index)), Tool: strings.TrimSpace(item.Tool), PlanName: strings.TrimSpace(item.PlanName), Strategy: strategy, TaskTitle: strings.TrimSpace(item.TaskTitle), Instructions: item.Instructions, SortOrder: item.SortOrder + index})
	}
	return items, nil
}

func (s *Service) settingInt(ctx context.Context, key string, fallback int) (int, error) {
	var raw string
	if err := s.db.QueryRowContext(ctx, `SELECT value_json FROM settings WHERE key = ?`, key).Scan(&raw); err != nil {
		if err == sql.ErrNoRows {
			return fallback, nil
		}
		return 0, err
	}
	var value int
	if _, err := fmt.Sscanf(raw, "%d", &value); err != nil {
		return fallback, nil
	}
	return value, nil
}

func (s *Service) lifecycleDueDate(ctx context.Context) (*string, error) {
	days, err := s.settingInt(ctx, "lifecycle_due_days", 7)
	if err != nil {
		return nil, err
	}
	value := time.Now().AddDate(0, 0, days).Format("2006-01-02")
	return &value, nil
}
