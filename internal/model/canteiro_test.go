package model

import (
	"testing"
	"time"
)

func TestCanteiroValido(t *testing.T) {
	canteiro := Canteiro{
		Nome:        "Canteiro central",
		AreaM2:      25,
		TipoSolo:    "misto",
		Responsavel: "Maria Lima",
		DataCriacao: Data(time.Now().Add(-24 * time.Hour)),
	}

	if erros := canteiro.Validar(); len(erros) != 0 {
		t.Fatalf("esperava dados válidos, recebeu: %v", erros)
	}
}

func TestCanteiroInvalido(t *testing.T) {
	canteiro := Canteiro{
		Nome:        "",
		AreaM2:      0,
		TipoSolo:    "pedroso",
		Responsavel: "",
	}

	erros := canteiro.Validar()
	if len(erros) != 5 {
		t.Fatalf("esperava 5 erros, recebeu %d: %v", len(erros), erros)
	}
}
