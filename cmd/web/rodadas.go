package main

import (
	"crypto/rand"
	"sync"

	"github.com/Lincon3bz/cara-cracha/internal/game"
)

type rodadasAbertas struct {
	mu      sync.Mutex
	rodadas map[string]game.Rodada
}

func novasRodadasAbertas() *rodadasAbertas {
	return &rodadasAbertas{rodadas: make(map[string]game.Rodada)}
}

func (ra *rodadasAbertas) guardar(r game.Rodada) string {
	id := rand.Text()
	ra.mu.Lock()
	defer ra.mu.Unlock()
	ra.rodadas[id] = r
	return id
}

func (ra *rodadasAbertas) retirar(id string) (game.Rodada, bool) {
	ra.mu.Lock()
	defer ra.mu.Unlock()
	r, ok := ra.rodadas[id]
	delete(ra.rodadas, id)
	return r, ok
}
