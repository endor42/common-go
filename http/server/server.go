package server

import (
	"fmt"
	"net/http"

	"github.com/endor42/common-go/metrics"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type Server struct {
	Engine     *gin.Engine
	Logger     *zap.Logger
	Config     *Config
	Prometheus *metrics.PrometheusMiddleware
}

func NewServer(config *Config, logger *zap.Logger, prom *metrics.PrometheusMiddleware) (*Server, error) {

	logger.Sugar().Debugw("Creating new Http Server with congig:", zap.Any("config", config))

	srv := &Server{
		Engine:     gin.Default(),
		Logger:     logger,
		Config:     config,
		Prometheus: prom,
	}

	return srv, nil
}

func (s *Server) StartHttpServer() *http.Server {
	srv := &http.Server{
		Addr: fmt.Sprintf(":%v", s.Config.HttpServerPort),
		// WriteTimeout: s.config.HttpServerTimeout,
		// ReadTimeout:  s.config.HttpServerTimeout,
		// IdleTimeout:  2 * s.config.HttpServerTimeout,
		Handler: s.Engine,
	}

	if srv.Addr == ":0" {
		s.Logger.Fatal("HTTP server crashed", zap.Error(fmt.Errorf("invalid HTTP server port: %v", s.Config.HttpServerPort)))
	}

	// start the server in the background
	go func() {
		s.Logger.Info("Starting HTTP Server", zap.String("addr", srv.Addr))
		if err := srv.ListenAndServe(); err != http.ErrServerClosed {
			s.Logger.Fatal("HTTP server crashed", zap.Error(err))
		}
	}()

	return srv
}
