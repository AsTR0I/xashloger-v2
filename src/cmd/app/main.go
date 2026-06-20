package main

import (
	"context"
	"os/signal"
	"syscall"
	"time"

	"github.com/AsTR0I/xashloger-v2/internal/bootstrap"
	hldstransport "github.com/AsTR0I/xashloger-v2/internal/pkg/hldslogtransport"
	httptransport "github.com/AsTR0I/xashloger-v2/internal/pkg/http"
)

func main() {
	time.Local = time.UTC

	app, err := bootstrap.New()
	if err != nil {
		panic(err)
	}

	ctx, stop := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
	)
	defer stop()

	runtime := bootstrap.NewRuntime()

	if app.Config.Web.Enabled {
		httpServer := httptransport.New(
			app.Config.Web,
			app.Logger,
			app.State,
			app.Handlers.PubHandler,
			app.Handlers.PrivateHandler,
		)

		runtime.Add(httpServer)
	}

	hldsServer := hldstransport.New(
		app.Config.HldsLog,
		app.Logger,
		app.State,
		app.Services.HLDSProcessor,
	)
	runtime.Add(hldsServer)

	runtime.Add(app.Services.EventCleanup)
	runtime.Add(app.Services.CpuUsage)

	if err := runtime.Run(ctx); err != nil {
		panic(err)
	}
}
