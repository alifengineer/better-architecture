package main

import (
	"cmp"
	"net/http"
	"os"

	"better-arch/adapter/input"
	"better-arch/adapter/output"
	"better-arch/application"
	"better-arch/provider"
	"better-arch/provider/postgres"

	"go.uber.org/fx"
)

func main() {
	fx.New(
		provider.Module,
		output.Module,
		application.Module,
		input.Module,
		fx.Supply(
			postgres.Config{DSN: os.Getenv("POSTGRES_DSN")},
			input.HTTPServerConfig{Addr: cmp.Or(os.Getenv("HTTP_ADDR"), ":8080")},
		),
		fx.Invoke(func(*http.Server) {}),
	).Run()
}
