package input

import (
	"encoding/json/v2"
	"errors"
	"log/slog"
	"net/http"

	"better-arch/application/user"
)

type UserGetByIDHandler struct {
	useCase user.UserGetByIDUseCase
}

func NewUserGetByIDHandler(useCase user.UserGetByIDUseCase) *UserGetByIDHandler {
	return &UserGetByIDHandler{
		useCase: useCase,
	}
}

func (h *UserGetByIDHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	resp, err := h.useCase.GetUserByID(r.Context(), id)
	switch {
	case errors.Is(err, user.ErrUserNotFound):
		http.Error(w, "user not found", http.StatusNotFound)
		return
	case err != nil:
		slog.ErrorContext(r.Context(), "get user by id", "id", id, "err", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.MarshalWrite(w, resp); err != nil {
		slog.ErrorContext(r.Context(), "write get user by id response", "id", id, "err", err)
	}
}
