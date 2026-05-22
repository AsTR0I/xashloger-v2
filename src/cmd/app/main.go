package main

import (
	"context"
	"os/signal"
	"syscall"

	"github.com/lazutotchkin/CocobriMVNOProxy/internal/bootstrap"
	httptransport "github.com/lazutotchkin/CocobriMVNOProxy/internal/transport/http"
	siptransport "github.com/lazutotchkin/CocobriMVNOProxy/internal/transport/sip"
)

func main() {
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
		)

		runtime.Add(httpServer)
	}

	sipServer := siptransport.New(
		app.Config.SIP,
		app.Logger,
		app.State,
	)
	runtime.Add(sipServer)

	if err := runtime.Run(ctx); err != nil {
		panic(err)
	}
}
