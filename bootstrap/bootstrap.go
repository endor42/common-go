package bootstrap

import (
	"go.uber.org/zap"
)

func NewApp() *App {
	// Set defaults
	SetDefaults()

	app := App{}

	// Load configuration
	app.Env = NewEnv()

	// Set up logger
	app.Logger = zap.Must(zap.NewProduction())

	// Switch loger to dev mode if required
	if app.Env.AppMode == "dev" {
		app.Logger = zap.Must(zap.NewDevelopment())
	}

	// Dump the configuration
	app.Logger.Sugar().Debugw("Created App with new Env configuration:", zap.Any("config", app.Env))

	return &app
}
