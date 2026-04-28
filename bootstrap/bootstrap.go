package bootstrap

import (
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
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
		// Use development logger but only attach stack traces to ERROR-level logs
		// and above. The default zap.NewDevelopment() attaches stacks starting at
		// WarnLevel, which produces misleading panic-like output for routine 403
		// access-denied decisions.
		app.Logger = zap.Must(zap.NewDevelopment(zap.AddStacktrace(zapcore.ErrorLevel)))
	}

	// Dump the configuration
	app.Logger.Sugar().Debugw("Created App with new Env configuration:", zap.Any("config", app.Env))

	return &app
}
