package api

import (
	"net/http"

	"github.com/endor42/common-go/handlers/status"
	"github.com/endor42/common-go/http/router"
	"github.com/endor42/common-go/http/security"
	"github.com/endor42/common-go/http/server"
)

type ApiServer struct {
	Server   *server.Server
	Context  *http.Server
	Router   *router.Router
	Security *security.Security
}

func NewApiServer(server *server.Server) *ApiServer {
	return &ApiServer{
		Server:   server,
		Router:   router.NewRouter(),
		Security: security.NewSecurity(server.Logger),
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

	// Apply ACL middleware
	s.Server.Engine.Use(s.Security.ACL.ApplyACL())

	// Apply firewall middleware (selects one firewall per request based on pattern matching)
	s.Server.Engine.Use(s.Security.ApplyFirewalls())

	return nil
}

func (s *ApiServer) RegisterHandlers() error {
	s.Server.Logger.Sugar().Info("Registering handlers")

	// Register routes
	for _, route := range s.Router.Routes {
		for _, method := range route.Methods {
			s.Server.Engine.Handle(method, route.Path, route.HandlerFunc)
		}
	}

	s.Server.Engine.GET("/v1/status", status.GetStatus)
	s.Server.Engine.OPTIONS("/v1/status", status.GetStatus)
	s.Server.Engine.HEAD("/v1/status", status.GetStatus)

	return nil
}
