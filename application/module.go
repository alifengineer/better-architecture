package application

import (
	"better-arch/application/user"

	"go.uber.org/fx"
)

var Module = fx.Module(
	"application",
	fx.Provide(
		user.UserCreateProvider,
		user.UserGetByIDProvider,
	),
)
