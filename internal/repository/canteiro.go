// Package repository define as interfaces de acesso a dados e suas implementações (DAOs).
package repository

import (
	"context"
	"errors"

	"horta/internal/model"
)

var ErrNaoEncontrado = errors.New("registro não encontrado")

type CanteiroRepository interface {
	Listar(ctx context.Context) ([]model.Canteiro, error)
	BuscarPorID(ctx context.Context, id int64) (model.Canteiro, error)
	Criar(ctx context.Context, c *model.Canteiro) error
	Atualizar(ctx context.Context, c *model.Canteiro) error
	Excluir(ctx context.Context, id int64) error
}
