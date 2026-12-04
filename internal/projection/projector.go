package projection

import (
	"context"
	"database/sql"
	"fmt"

	"aiam/internal/eventstore"
)

type Handler func(context.Context, *sql.Tx, eventstore.Event) error

type Projector struct {
	handlers map[string]Handler
}

func New() *Projector {
	return &Projector{handlers: make(map[string]Handler)}
}

func (p *Projector) Register(eventType string, handler Handler) {
	p.handlers[eventType] = handler
}

func (p *Projector) Apply(ctx context.Context, tx *sql.Tx, event eventstore.Event) error {
	handler, ok := p.handlers[event.EventType]
	if !ok {
		return fmt.Errorf("no projection handler for %s", event.EventType)
	}
	return handler(ctx, tx, event)
}

func (p *Projector) Reset(ctx context.Context, tx *sql.Tx) error {
	tables := []string{
		"notifications",
		"lifecycle_tasks",
		"role_template_items",
		"role_templates",
		"duplicate_dismissals",
		"account_flags",
		"monthly_budget_allocations",
		"payment_cost_allocations",
		"payments",
		"account_device_logins",
		"account_assignments",
		"accounts",
		"devices",
		"employees",
		"users",
	}
	for _, table := range tables {
		if _, err := tx.ExecContext(ctx, "DELETE FROM "+table); err != nil {
			return fmt.Errorf("reset %s: %w", table, err)
		}
	}
	return nil
}
