package bootstrap

import (
	"go.uber.org/zap"
)

type App struct {
	Env    *Env
	Logger *zap.Logger
}
