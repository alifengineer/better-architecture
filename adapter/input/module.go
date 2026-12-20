package input

import (
	"go.uber.org/fx"
)

var Module = fx.Module(
	"input-adapters",
	fx.Provide(
		NewUserCreateHandler,
		NewUserGetByIDHandler,
		NewServeMux,
		NewHTTPServer,
	),
)
