// Comando para gerar uma API key e salvar apenas seu hash no banco.
package main

import (
	"context"
	"log"

	"horta/internal/config"
	"horta/internal/database"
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

	key, err := security.GerarAPIKey()
	if err != nil {
		log.Fatalf("não foi possível gerar a chave: %v", err)
	}

	if err := repository.NewAPIKeyDAO(db).Criar(context.Background(), security.HashAPIKey(key)); err != nil {
		log.Fatalf("não foi possível salvar a chave: %v", err)
	}

	log.Printf("Nova API key criada. Guarde-a agora; ela não será exibida novamente:\n%s", key)
}
