package middleware

import (
	"errors"
	"net/http"
	"nova_task/internal/model"
)

type ApiKeyCheckMiddleware struct {
	conf model.NhSystemConfigModel
	user model.NhUserModel
}

func NewApiKeyCheckMiddleware(conf model.NhSystemConfigModel) *ApiKeyCheckMiddleware {
	return &ApiKeyCheckMiddleware{conf: conf}
}

func (m *ApiKeyCheckMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		key, err := m.conf.GetCarvApiKey(r.Context())
		if err != nil {
			if !errors.Is(err, model.ErrNotFound) {
				http.Error(w, "system error", http.StatusInternalServerError)
				return
			}
		}
		apiKey := r.Header.Get("x-api-key")
		if apiKey == "" || apiKey != key {
			http.Error(w, "Invalid API key", http.StatusUnauthorized)
			return
		}

		next(w, r)
	}
}
