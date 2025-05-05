package bootstrap

import (
	"context"

	"github.com/endor42/common-go/http/server"
	"github.com/endor42/common-go/http/server/api"
	"github.com/endor42/common-go/http/server/metrics"
	prometheus "github.com/endor42/common-go/metrics"
	"github.com/spf13/viper"
)

type Kernel struct {
	App           *App
	ApiServer     *api.ApiServer
	MetricsServer *metrics.MetricsServer
	Prometheus    *prometheus.PrometheusMiddleware
}

func NewKernel(app *App) *Kernel {
	prometheus := prometheus.NewPrometheusMiddleware(app.Env.AppName)

	// Create Metrics Server
	metricsConfig := server.NewConfig()
	metricsConfig.HttpServerPort = viper.GetInt("APP_METRICS_HTTP_PORT")
	app.Logger.Sugar().Debugf("Creating new Api Server with config: %v", metricsConfig)
	metricsServer, err := server.NewServer(metricsConfig, app.Logger, prometheus)

	if err != nil {
		app.Logger.Sugar().Errorf("Could not create Api Server: %s", err.Error())
	}

	// Create Http Server
	appConfig := server.NewConfig()
	app.Logger.Sugar().Debugf("Creating new Api Server with config: %v", appConfig)
	apiServer, err := server.NewServer(appConfig, app.Logger, prometheus)
	if err != nil {
		app.Logger.Sugar().Errorf("Could not create Api Server: %s", err.Error())
	}

	return &Kernel{
		App:           app,
		ApiServer:     api.NewApiServer(apiServer),
		MetricsServer: metrics.NewMetricsServer(metricsServer),
		Prometheus:    prometheus,
	}
}

func (k *Kernel) Start() {
	// Start the kernel
	k.App.Logger.Sugar().Info("Starting kernel")

	// Create Metrics Server
	k.App.Logger.Sugar().Info("Starting Metrics Server")
	k.MetricsServer.ListenAndServe()

	// Create Http Server
	k.App.Logger.Sugar().Info("Starting HTTP Server")
	k.ApiServer.ListenAndServe()
}

func (k *Kernel) Shutdown(ctx context.Context) {
	// Shutdown the kernel
	k.App.Logger.Sugar().Info("Shutting down kernel")
	k.ApiServer.Context.Shutdown(ctx)
	k.MetricsServer.Context.Shutdown(ctx)

	k.App.Logger.Sugar().Info("Shutting down kernel complete")
}
