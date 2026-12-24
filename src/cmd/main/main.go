package main

import (
	"context"
	"github.com/ctfloyd/hazelmere-commons/pkg/hz_config"
	"github.com/ctfloyd/hazelmere-commons/pkg/hz_logger"
	"github.com/ctfloyd/hazelmere-commons/pkg/hz_otel"
	"github.com/ctfloyd/hazelmere-worker/src/internal"
	"os"
	"os/signal"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	config := hz_config.NewConfigWithAutomaticDetection()
	err := config.Read()
	if err != nil {
		panic(err)
	}

	logger := hz_logger.NewZeroLogAdapater(hz_logger.LogLevelFromString(config.ValueOrPanic("log.level")))

	otelCfg := hz_otel.Config{
		Enabled: config.BoolValueOrPanic("otel.enabled"),
	}
	if otelCfg.Enabled {
		otelCfg.ServiceName = config.ValueOrPanic("otel.serviceName")
		otelCfg.ServiceNamespace = config.ValueOrPanic("otel.serviceNamespace")
		otelCfg.Endpoint = config.ValueOrPanic("otel.endpoint")
		otelCfg.AuthHeader = config.ValueOrPanic("otel.authHeader")
	}
	otelShutdown, err := hz_otel.Init(ctx, otelCfg)
	if err != nil {
		panic(err)
	}
	defer otelShutdown(ctx)

	app := internal.Application{}
	app.Init(config, logger)
	app.Run(ctx, logger)
	app.Cleanup()
}
