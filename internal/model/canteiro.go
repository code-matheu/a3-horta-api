// Package model define as entidades do sistema e suas regras de validação.
package model

import (
	"strings"
	"time"
)

type Canteiro struct {
	ID          int64   `json:"id"`
	Nome        string  `json:"nome"`
	AreaM2      float64 `json:"area_m2"`
	TipoSolo    string  `json:"tipo_solo"`
	Responsavel string  `json:"responsavel"`
	DataCriacao Data    `json:"data_criacao"`
}

var tiposSolo = map[string]bool{
	"argiloso": true,
	"arenoso":  true,
	"humoso":   true,
	"misto":    true,
}

// Validar normaliza os textos e devolve a lista de problemas encontrados.
// Lista vazia significa que os dados são válidos.
func (c *Canteiro) Validar() []string {
	c.Nome = strings.TrimSpace(c.Nome)
	c.Responsavel = strings.TrimSpace(c.Responsavel)
	c.TipoSolo = strings.ToLower(strings.TrimSpace(c.TipoSolo))

	var erros []string
	if n := len([]rune(c.Nome)); n < 2 || n > 100 {
		erros = append(erros, "nome é obrigatório e deve ter entre 2 e 100 caracteres")
	}
	if c.AreaM2 <= 0 || c.AreaM2 > 10000 {
		erros = append(erros, "area_m2 deve ser maior que 0 e no máximo 10000")
	}
	if !tiposSolo[c.TipoSolo] {
		erros = append(erros, "tipo_solo deve ser: argiloso, arenoso, humoso ou misto")
	}
	if n := len([]rune(c.Responsavel)); n < 2 || n > 100 {
		erros = append(erros, "responsavel é obrigatório e deve ter entre 2 e 100 caracteres")
	}
	if c.DataCriacao.IsZero() {
		erros = append(erros, "data_criacao é obrigatória (AAAA-MM-DD)")
	} else if time.Time(c.DataCriacao).After(time.Now()) {
		erros = append(erros, "data_criacao não pode estar no futuro")
	}
	return erros
}
