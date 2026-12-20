package output

import (
	"better-arch/application/user"

	"go.uber.org/fx"
)

var Module = fx.Module(
	"output-adapters",
	fx.Provide(
		EmailProviderAdapter,
		NewUserStore,
		UserCreateRepositoryProvider,
		UserGetByIDRepositoryProvider,
	),
)

func UserCreateRepositoryProvider(repo *UserStoreImpl) user.UserCreateRepository {
	return repo
}

func UserGetByIDRepositoryProvider(repo *UserStoreImpl) user.UserGetByIDRepository {
	return repo
}
