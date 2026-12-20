package input

import (
	"encoding/json/v2"
	"log/slog"
	"net/http"

	"better-arch/application/user"
)

const maxRequestBodyBytes = 1 << 20

type UserCreateHandler struct {
	useCase user.UserCreateUseCase
}

func NewUserCreateHandler(useCase user.UserCreateUseCase) *UserCreateHandler {
	return &UserCreateHandler{
		useCase: useCase,
	}
}

func (h *UserCreateHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var req user.UserCreateRequest
	body := http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)
	if err := json.UnmarshalRead(body, &req, json.RejectUnknownMembers(true)); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	resp, err := h.useCase.CreateUser(r.Context(), req)
	if err != nil {
		slog.ErrorContext(r.Context(), "create user", "err", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.MarshalWrite(w, resp); err != nil {
		slog.ErrorContext(r.Context(), "write create user response", "err", err)
	}
}
