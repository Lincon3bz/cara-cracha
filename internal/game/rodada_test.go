package game

import (
	"errors"
	"fmt"
	"testing"
)

// pessoasDeTeste cria n pessoas com IDs de 1 a n.
func pessoasDeTeste(n int) []Pessoa {
	ps := make([]Pessoa, n) // slice com n posições já criadas
	for i := range ps {     // i vai de 0 a n-1
		ps[i] = Pessoa{ID: i + 1, Nome: fmt.Sprintf("Pessoa %d", i+1)}
	}
	return ps
}

func TestNovaRodadaUmRostoEmComum(t *testing.T) {
	pessoas := pessoasDeTeste(10)

	for range 10_000 {
		r, err := NovaRodada(pessoas, 4)
		if err != nil {
			t.Fatalf("erro inesperado: %v", err)
		}
		// map usado como conjunto: os IDs que estão na carta A
		naA := make(map[int]bool)
		for _, p := range r.CartaA {
			naA[p.ID] = true
		}
		// 4 rostos em cada carta, e 4 IDs diferentes na A (ninguém repetido)
		if len(r.CartaA) != 4 || len(naA) != 4 || len(r.CartaB) != 4 {
			t.Fatalf("carta com tamanho errado ou rosto repetido: %v | %v", r.CartaA, r.CartaB)
		}
		// junta os rostos da carta B que também estão na A
		var comuns []Pessoa
		for _, p := range r.CartaB {
			if naA[p.ID] {
				comuns = append(comuns, p)
			}
		}
		// tem que ser exatamente um, e tem que ser o Comum que a rodada anunciou
		if len(comuns) != 1 || comuns[0] != r.Comum {
			t.Fatalf("esperava só %v em comum, achei %v", r.Comum, comuns)
		}
	}
}

func TestNovaRodadaPoucasPessoas(t *testing.T) {
	// 4 por carta precisa de 7 pessoas; com 6 tem que dar erro
	_, err := NovaRodada(pessoasDeTeste(6), 4)
	if !errors.Is(err, ErrPoucasPessoas) {
		t.Fatalf("esperava ErrPoucasPessoas, veio %v", err)
	}
}
