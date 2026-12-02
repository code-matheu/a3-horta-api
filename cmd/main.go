// Comando server: lê a configuração e monta o sistema. Nenhuma regra de negócio aqui.
package main

import (
	"log"
	"net/http"
	"time"

	"horta/internal/config"
	"horta/internal/database"
	"horta/internal/handler"
	"horta/internal/repository"
	"horta/internal/security"
)

func main() {
	cfg, err := config.Carregar()
	if err != nil {
		log.Fatal(err)
	}

	db, err := database.Abrir(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("não foi possível conectar ao banco: %v", err)
	}
	defer db.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	canteiros := handler.NewCanteiroHandler(repository.NewCanteiroDAO(db))
	canteiros.Registrar(mux)

	keys := repository.NewAPIKeyDAO(db)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           security.Middleware(keys, mux),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}
	log.Printf("servidor ouvindo em %s", srv.Addr)
	log.Fatal(srv.ListenAndServe())
}
