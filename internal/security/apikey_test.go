package security

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

type fakeAPIKeyRepository struct {
	validHash string
}

func (f fakeAPIKeyRepository) Existe(_ context.Context, hash string) (bool, error) {
	return hash == f.validHash, nil
}

func (f fakeAPIKeyRepository) Criar(context.Context, string) error {
	return nil
}

func TestMiddlewarePermiteHealthSemChave(t *testing.T) {
	handler := Middleware(fakeAPIKeyRepository{}, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	request := httptest.NewRequest(http.MethodGet, "/health", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("esperava 200, recebeu %d", response.Code)
	}
}

func TestMiddlewareRecusaSemChave(t *testing.T) {
	handler := Middleware(fakeAPIKeyRepository{}, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	request := httptest.NewRequest(http.MethodGet, "/canteiros", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != http.StatusUnauthorized {
		t.Fatalf("esperava 401, recebeu %d", response.Code)
	}
}

func TestMiddlewarePermiteChaveValida(t *testing.T) {
	key := "horta_teste"
	keys := fakeAPIKeyRepository{validHash: HashAPIKey(key)}
	handler := Middleware(keys, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	request := httptest.NewRequest(http.MethodGet, "/canteiros", nil)
	request.Header.Set(HeaderAPIKey, key)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("esperava 200, recebeu %d", response.Code)
	}
}
