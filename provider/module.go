package provider

import (
	"better-arch/provider/email"
	"better-arch/provider/postgres"

	"go.uber.org/fx"
)

var Module = fx.Module(
	"provider",
	fx.Provide(
		email.EmailProviderProvider,
		postgres.DBProvider,
	),
)
