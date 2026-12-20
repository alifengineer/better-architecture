package output

import (
	"better-arch/application/user"

	"go.uber.org/fx"
)

var Module = fx.Module(
	"output-adapters",
	fx.Provide(
		EmailProviderAdapter,
		UserStoreManagerAdapter,
		UserCreateRepositoryProvider,
		UserGetByIDRepositoryProvider,
	),
)

func UserCreateRepositoryProvider(repo *UserRepoImpl) user.UserCreateRepository {
	return repo
}

func UserGetByIDRepositoryProvider(repo *UserRepoImpl) user.UserGetByIDRepository {
	return repo
}
