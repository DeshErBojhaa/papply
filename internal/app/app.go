package app

import "github.com/tamjid/apply/internal/config"

type App struct {
	Config *config.Config
}

func New(cfg *config.Config) *App {
	return &App{Config: cfg}
}
