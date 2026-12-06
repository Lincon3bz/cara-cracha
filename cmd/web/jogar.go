package main

import (
	"html/template"
	"log"
	"net/http"
	"strconv"

	"github.com/Lincon3bz/cara-cracha/internal/game"
	"github.com/Lincon3bz/cara-cracha/templates"
)

var pessoasTeste = []game.Pessoa{
	{ID: 1, Nome: "Fulano"}, {ID: 2, Nome: "Beltrano"}, {ID: 3, Nome: "Sicrano"}, {ID: 4, Nome: "Bob"}, {ID: 5, Nome: "Flavin do Pneu"},
	{ID: 6, Nome: "Shaolin matador de porco"}, {ID: 7, Nome: "Tum já é certo"}, {ID: 8, Nome: "Carimbo"}, {ID: 9, Nome: "Café"}, {ID: 10, Nome: "Carpa Ornamental"},
}

var tmplJogar = template.Must(template.ParseFS(templates.Arquivos, "jogar.html"))
var tmplResultado = template.Must(template.ParseFS(templates.Arquivos, "resultado.html"))

var abertas = novasRodadasAbertas()

type dadosJogar struct {
	Codigo string
	Rodada game.Rodada
}

type dadosResultado struct {
	Acertou bool
	Comum   game.Pessoa
}

func jogar(w http.ResponseWriter, r *http.Request) {
	rodada, err := game.NovaRodada(pessoasTeste, 4)
	if err != nil {
		http.Error(w, "não há pessoas suficientes para jogar", http.StatusInternalServerError)
		return
	}
	codigo := abertas.guardar(rodada)
	if err := tmplJogar.Execute(w, dadosJogar{Codigo: codigo, Rodada: rodada}); err != nil {
		log.Printf("template jogar: %v", err)
	}
}

func responder(w http.ResponseWriter, r *http.Request) {
	rodada, ok := abertas.retirar(r.FormValue("rodada"))
	if !ok {
		http.Redirect(w, r, "/jogar", http.StatusSeeOther)
		return
	}
	escolhido, err := strconv.Atoi(r.FormValue("pessoa"))
	if err != nil {
		http.Error(w, "pessoa inválida", http.StatusBadRequest)
		return
	}
	dados := dadosResultado{Acertou: rodada.Acertou(escolhido), Comum: rodada.Comum}
	if err := tmplResultado.Execute(w, dados); err != nil {
		log.Printf("template resultado: %v", err)
	}
}
