package app

import (
	"github.com/tamjid/apply/internal/config"
	"github.com/tamjid/apply/internal/db"
)

type App struct {
	Config *config.Config
	DB     *db.DB
	Store  *db.Store
}

type Option func(*App)

func WithDB(conn *db.DB) Option {
	return func(a *App) {
		a.DB = conn
		if conn != nil {
			a.Store = conn.Store()
		}
	}
}

func New(cfg *config.Config, opts ...Option) *App {
	app := &App{Config: cfg}
	for _, opt := range opts {
		opt(app)
	}
	return app
}

func (a *App) Close() error {
	if a.DB == nil {
		return nil
	}
	return a.DB.Close()
}
