package input

import (
	"net/http"

	"go.uber.org/fx"
)

type ServeMuxParams struct {
	fx.In

	UserCreate  *UserCreateHandler
	UserGetByID *UserGetByIDHandler
}

func NewServeMux(p ServeMuxParams) *http.ServeMux {
	mux := http.NewServeMux()
	mux.Handle("POST /users", p.UserCreate)
	mux.Handle("GET /users/{id}", p.UserGetByID)

	return mux
}
