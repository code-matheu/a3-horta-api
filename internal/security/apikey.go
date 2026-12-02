// Package security implementa autenticação por API key.
package security

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"net/http"

	"horta/internal/repository"
)

const HeaderAPIKey = "X-API-Key"

// GerarAPIKey cria uma chave aleatória. A chave em texto puro só deve ser exibida ao usuário.
func GerarAPIKey() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return "horta_" + base64.RawURLEncoding.EncodeToString(bytes), nil
}

// HashAPIKey devolve o hash hexadecimal seguro para guardar no banco.
func HashAPIKey(key string) string {
	hash := sha256.Sum256([]byte(key))
	return hex.EncodeToString(hash[:])
}

// Middleware verifica a API key em todas as rotas, exceto /health.
func Middleware(keys repository.APIKeyRepository, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/health" {
			next.ServeHTTP(w, r)
			return
		}

		key := r.Header.Get(HeaderAPIKey)
		if key == "" {
			escrever401(w)
			return
		}

		existe, err := keys.Existe(r.Context(), HashAPIKey(key))
		if err != nil {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"erro":"erro interno do servidor"}`))
			return
		}
		if !existe {
			escrever401(w)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func escrever401(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusUnauthorized)
	_, _ = w.Write([]byte(`{"erro":"chave de API ausente ou inválida"}`))
}
