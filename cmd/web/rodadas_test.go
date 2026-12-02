package main

import (
	"sync"    // WaitGroup, para esperar as goroutines do teste
	"testing" // o pacote de testes

	"github.com/Lincon3bz/cara-cracha/internal/game"
)

func TestRodadasAbertasRetirarSoUmaVez(t *testing.T) {
	ra := novasRodadasAbertas()
	id := ra.guardar(game.Rodada{Comum: game.Pessoa{ID: 7, Nome: "Gabi"}})

	// a primeira retirada devolve a rodada guardada
	r, ok := ra.retirar(id)
	if !ok || r.Comum.ID != 7 {
		t.Fatalf("esperava a rodada com Gabi em comum, veio %v (ok=%v)", r.Comum, ok)
	}
	// a segunda não acha mais nada: a rodada já foi respondida
	if _, ok := ra.retirar(id); ok {
		t.Fatal("a mesma rodada foi retirada duas vezes")
	}
	// um código inventado também não acha nada
	if _, ok := ra.retirar("CODIGO-INVENTADO"); ok {
		t.Fatal("um código que nunca existiu devolveu uma rodada")
	}
}

func TestRodadasAbertasConcorrencia(t *testing.T) {
	ra := novasRodadasAbertas()
	var wg sync.WaitGroup
	for range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			id := ra.guardar(game.Rodada{})
			if _, ok := ra.retirar(id); !ok {
				t.Error("uma rodada recém-guardada sumiu")
			}
		}()
	}
	wg.Wait()
}
