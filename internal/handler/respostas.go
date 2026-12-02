// Package handler contém os handlers HTTP. Aqui não há SQL: só a interface do repositório.
package handler

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strconv"
)

func escreverJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("erro ao escrever resposta: %v", err)
	}
}

func escreverErro(w http.ResponseWriter, status int, mensagem string) {
	escreverJSON(w, status, map[string]string{"erro": mensagem})
}

func escreverErroValidacao(w http.ResponseWriter, erros []string) {
	escreverJSON(w, http.StatusBadRequest, map[string]any{
		"erro":     "dados inválidos",
		"detalhes": erros,
	})
}

// erroInterno registra o erro real no log e devolve ao cliente uma mensagem genérica.
func erroInterno(w http.ResponseWriter, err error) {
	log.Printf("erro interno: %v", err)
	escreverErro(w, http.StatusInternalServerError, "erro interno do servidor")
}

func decodificar(w http.ResponseWriter, r *http.Request, destino any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(destino); err != nil {
		escreverErro(w, http.StatusBadRequest,
			"corpo JSON inválido: verifique os campos, os tipos e a data no formato AAAA-MM-DD")
		return false
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		escreverErro(w, http.StatusBadRequest,
			"corpo JSON inválido: não é permitido enviar conteúdo JSON adicional")
		return false
	}
	return true
}

func lerID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		escreverErro(w, http.StatusBadRequest, "id inválido")
		return 0, false
	}
	return id, true
}
