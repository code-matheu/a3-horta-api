package handler

import (
	"errors"
	"fmt"
	"net/http"

	"horta/internal/model"
	"horta/internal/repository"
)

type CanteiroHandler struct {
	repo repository.CanteiroRepository
}

func NewCanteiroHandler(repo repository.CanteiroRepository) *CanteiroHandler {
	return &CanteiroHandler{repo: repo}
}

func (h *CanteiroHandler) Registrar(mux *http.ServeMux) {
	mux.HandleFunc("GET /canteiros", h.listar)
	mux.HandleFunc("POST /canteiros", h.criar)
	mux.HandleFunc("GET /canteiros/{id}", h.buscar)
	mux.HandleFunc("PUT /canteiros/{id}", h.atualizar)
	mux.HandleFunc("DELETE /canteiros/{id}", h.excluir)
}

func (h *CanteiroHandler) listar(w http.ResponseWriter, r *http.Request) {
	lista, err := h.repo.Listar(r.Context())
	if err != nil {
		erroInterno(w, err)
		return
	}
	if lista == nil {
		lista = []model.Canteiro{}
	}
	escreverJSON(w, http.StatusOK, lista)
}

func (h *CanteiroHandler) buscar(w http.ResponseWriter, r *http.Request) {
	id, ok := lerID(w, r)
	if !ok {
		return
	}
	c, err := h.repo.BuscarPorID(r.Context(), id)
	if errors.Is(err, repository.ErrNaoEncontrado) {
		escreverErro(w, http.StatusNotFound, "canteiro não encontrado")
		return
	}
	if err != nil {
		erroInterno(w, err)
		return
	}
	escreverJSON(w, http.StatusOK, c)
}

func (h *CanteiroHandler) criar(w http.ResponseWriter, r *http.Request) {
	var c model.Canteiro
	if !decodificar(w, r, &c) {
		return
	}
	if erros := c.Validar(); len(erros) > 0 {
		escreverErroValidacao(w, erros)
		return
	}
	c.ID = 0 // o ID é sempre gerado pelo servidor
	if err := h.repo.Criar(r.Context(), &c); err != nil {
		erroInterno(w, err)
		return
	}
	w.Header().Set("Location", fmt.Sprintf("/canteiros/%d", c.ID))
	escreverJSON(w, http.StatusCreated, c)
}

func (h *CanteiroHandler) atualizar(w http.ResponseWriter, r *http.Request) {
	id, ok := lerID(w, r)
	if !ok {
		return
	}
	var c model.Canteiro
	if !decodificar(w, r, &c) {
		return
	}
	if erros := c.Validar(); len(erros) > 0 {
		escreverErroValidacao(w, erros)
		return
	}
	c.ID = id
	err := h.repo.Atualizar(r.Context(), &c)
	if errors.Is(err, repository.ErrNaoEncontrado) {
		escreverErro(w, http.StatusNotFound, "canteiro não encontrado")
		return
	}
	if err != nil {
		erroInterno(w, err)
		return
	}
	escreverJSON(w, http.StatusOK, c)
}

func (h *CanteiroHandler) excluir(w http.ResponseWriter, r *http.Request) {
	id, ok := lerID(w, r)
	if !ok {
		return
	}
	err := h.repo.Excluir(r.Context(), id)
	if errors.Is(err, repository.ErrNaoEncontrado) {
		escreverErro(w, http.StatusNotFound, "canteiro não encontrado")
		return
	}
	if err != nil {
		erroInterno(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
