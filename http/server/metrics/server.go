package metrics

import (
	"net/http"

	"github.com/endor42/common-go/http/server"
	"github.com/endor42/common-go/metrics"
)

type MetricsServer struct {
	Server  *server.Server
	Context *http.Server
}

func NewMetricsServer(server *server.Server) *MetricsServer {
	return &MetricsServer{
		Server: server,
	}
}

func (s *MetricsServer) ListenAndServe() *http.Server {
	// Register middleware

	// Register Handlers
	s.Server.Engine.GET("/metrics", metrics.PrometheusHandler())

	// Start the server
	s.Context = s.Server.StartHttpServer()

	return s.Context
}
