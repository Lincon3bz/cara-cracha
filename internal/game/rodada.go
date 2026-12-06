package game

import (
	"errors"
	"math/rand/v2"
)

type Pessoa struct {
	ID   int
	Nome string
}

type Rodada struct {
	CartaA []Pessoa
	CartaB []Pessoa
	Comum  Pessoa
}

var ErrPoucasPessoas = errors.New("game: pessoas insuficientes para a rodada")

func NovaRodada(pessoas []Pessoa, porCarta int) (Rodada, error) {
	precisa := 2*porCarta - 1
	if porCarta < 2 || len(pessoas) < precisa {
		return Rodada{}, ErrPoucasPessoas
	}
	idx := rand.Perm(len(pessoas))[:precisa]
	comum := pessoas[idx[0]]
	cartaA := []Pessoa{comum}
	cartaB := []Pessoa{comum}

	for _, i := range idx[1:porCarta] {
		cartaA = append(cartaA, pessoas[i])
	}
	for _, i := range idx[porCarta:] {
		cartaB = append(cartaB, pessoas[i])
	}

	rand.Shuffle(len(cartaA), func(i, j int) { cartaA[i], cartaA[j] = cartaA[j], cartaA[i] })
	rand.Shuffle(len(cartaB), func(i, j int) { cartaB[i], cartaB[j] = cartaB[j], cartaB[i] })

	return Rodada{CartaA: cartaA, CartaB: cartaB, Comum: comum}, nil
}

func (r Rodada) Acertou(id int) bool {
	return id == r.Comum.ID
}
