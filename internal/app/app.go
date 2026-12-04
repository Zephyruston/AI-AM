package app

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"aiam/internal/auth"
	"aiam/internal/catalog"
	"aiam/internal/config"
	"aiam/internal/eventstore"
	"aiam/internal/platform/database"
	"aiam/internal/platform/migrations"
	"aiam/internal/projection"
	"aiam/internal/transfer"
	"aiam/internal/workflow"
)

type App struct {
	Config    config.Config
	DB        *sql.DB
	Store     *eventstore.Store
	Projector *projection.Projector
	Auth      *auth.Service
	Catalog   *catalog.Service
	Workflow  *workflow.Service
	Scheduler *workflow.Scheduler
	Transfer  *transfer.Service
}

func New(cfg config.Config) (*App, error) {
	db, err := database.Open(cfg.DBPath)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := migrations.Run(ctx, db); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}
	projector := NewProjector()
	store := eventstore.NewStore(db, projector)
	catalogService := catalog.New(db, store)
	workflowService := workflow.New(db, store)
	return &App{
		Config: cfg, DB: db, Store: store, Projector: projector,
		Auth: auth.New(db, store, cfg.SessionTTL), Catalog: catalogService,
		Workflow: workflowService, Scheduler: workflow.NewScheduler(workflowService, 15*time.Minute),
		Transfer: transfer.New(db, catalogService, workflowService),
	}, nil
}

func NewProjector() *projection.Projector {
	projector := projection.New()
	auth.RegisterProjection(projector)
	catalog.RegisterProjection(projector)
	workflow.RegisterProjection(projector)
	return projector
}

func (a *App) Close() error {
	return a.DB.Close()
}
