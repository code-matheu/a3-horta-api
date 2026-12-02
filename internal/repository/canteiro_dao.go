package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"horta/internal/model"
)

// CanteiroDAO implementa CanteiroRepository usando database/sql.
type CanteiroDAO struct {
	db *sql.DB
}

func NewCanteiroDAO(db *sql.DB) *CanteiroDAO {
	return &CanteiroDAO{db: db}
}

const colunasCanteiro = "id, nome, area_m2, tipo_solo, responsavel, data_criacao"

func escanear(row interface{ Scan(...any) error }) (model.Canteiro, error) {
	var c model.Canteiro
	var data time.Time
	err := row.Scan(&c.ID, &c.Nome, &c.AreaM2, &c.TipoSolo, &c.Responsavel, &data)
	c.DataCriacao = model.Data(data)
	return c, err
}

func (d *CanteiroDAO) Listar(ctx context.Context) ([]model.Canteiro, error) {
	rows, err := d.db.QueryContext(ctx, "SELECT "+colunasCanteiro+" FROM canteiros ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var lista []model.Canteiro
	for rows.Next() {
		c, err := escanear(rows)
		if err != nil {
			return nil, err
		}
		lista = append(lista, c)
	}
	return lista, rows.Err()
}

func (d *CanteiroDAO) BuscarPorID(ctx context.Context, id int64) (model.Canteiro, error) {
	row := d.db.QueryRowContext(ctx, "SELECT "+colunasCanteiro+" FROM canteiros WHERE id = $1", id)
	c, err := escanear(row)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Canteiro{}, ErrNaoEncontrado
	}
	return c, err
}

func (d *CanteiroDAO) Criar(ctx context.Context, c *model.Canteiro) error {
	return d.db.QueryRowContext(ctx,
		`INSERT INTO canteiros (nome, area_m2, tipo_solo, responsavel, data_criacao)
		 VALUES ($1, $2, $3, $4, $5) RETURNING id`,
		c.Nome, c.AreaM2, c.TipoSolo, c.Responsavel, time.Time(c.DataCriacao),
	).Scan(&c.ID)
}

func (d *CanteiroDAO) Atualizar(ctx context.Context, c *model.Canteiro) error {
	res, err := d.db.ExecContext(ctx,
		`UPDATE canteiros
		 SET nome = $1, area_m2 = $2, tipo_solo = $3, responsavel = $4, data_criacao = $5
		 WHERE id = $6`,
		c.Nome, c.AreaM2, c.TipoSolo, c.Responsavel, time.Time(c.DataCriacao), c.ID)
	if err != nil {
		return err
	}
	return verificarAfetadas(res)
}

func (d *CanteiroDAO) Excluir(ctx context.Context, id int64) error {
	res, err := d.db.ExecContext(ctx, "DELETE FROM canteiros WHERE id = $1", id)
	if err != nil {
		return err
	}
	return verificarAfetadas(res)
}

func verificarAfetadas(res sql.Result) error {
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNaoEncontrado
	}
	return nil
}
