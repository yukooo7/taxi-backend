package main

import (
	"context"
	"net/http"
	"taxi-backend/internal/config"

	"go.uber.org/fx"
)

func main() {
	app := fx.New(
		fx.Provide(config.NewConfig),
		fx.Invoke(runServer),
	)
	app.Run()
}

func runServer(lc fx.Lifecycle, con *config.Config) {
	http.HandleFunc("/test", testHandler)
	server := &http.Server{
		Addr: ":" + con.HTTPPort,
	}
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {

			go server.ListenAndServe()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			return server.Shutdown(ctx)
		},
	})
}

func testHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Hello World its Working"))
}
