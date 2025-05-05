package api

import (
	"net/http"

	"github.com/endor42/common-go/handlers/status"
	"github.com/endor42/common-go/http/server"
)

type ApiServer struct {
	Server  *server.Server
	Context *http.Server
}

func NewApiServer(server *server.Server) *ApiServer {
	return &ApiServer{
		Server: server,
	}
}

func (s *ApiServer) ListenAndServe() *http.Server {
	// Register middleware
	s.RegisterMiddlewares()

	// Register Handlers
	s.RegisterHandlers()

	s.Context = s.Server.StartHttpServer()

	return s.Context
}

func (s *ApiServer) RegisterMiddlewares() error {
	s.Server.Logger.Sugar().Info("Registering middlewares")

	s.Server.Engine.Use(s.Server.Prometheus.GinHandler)

	return nil
}

func (s *ApiServer) RegisterHandlers() error {
	s.Server.Logger.Sugar().Info("Registering handlers")

	s.Server.Engine.GET("/v1/status", status.GetStatus)
	s.Server.Engine.OPTIONS("/v1/status", status.GetStatus)
	s.Server.Engine.HEAD("/v1/status", status.GetStatus)

	return nil
}
