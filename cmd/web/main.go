package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/Lincon3bz/cara-cracha/migrations"
	"github.com/Lincon3bz/cara-cracha/templates"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
	"github.com/pressly/goose/v3"
)

type Evento struct {
	ID   int
	Nome string
	Data string
}

type formEvento struct {
	Nome  string
	Data  string
	Erros map[string]string
}

type paginaEventos struct {
	Eventos []Evento
	Form    formEvento
}

var repo RepositorioEventos = &repositorioMemoria{}
var tmplEventos = template.Must(template.ParseFS(templates.Arquivos, "eventos.html"))

func mostrarEventos(w http.ResponseWriter, r *http.Request, status int, form formEvento) { //entrega o html da página /eventos
	eventos, err := repo.Listar(r.Context())
	if err != nil {
		http.Error(w, "Erro ao carregar eventos", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(status)
	err = tmplEventos.Execute(w, paginaEventos{Eventos: eventos, Form: form})
	if err != nil {
		fmt.Println("erro ao montar a página:", err)
	}
}

func criarEvento(w http.ResponseWriter, r *http.Request) { //formulário e validação para criação de evento
	form := formEvento{
		Nome:  strings.TrimSpace(r.FormValue("nome")),
		Data:  strings.TrimSpace(r.FormValue("data")),
		Erros: map[string]string{},
	}
	if form.Nome == "" {
		form.Erros["nome"] = "Faltou o nome do evento "
	}
	if form.Data == "" { //TODO: tratar no futuro pra aceitar somente números (colocar '/' sozinho)
		form.Erros["data"] = "Informe a data" //TODO:tratar pra no futuro deixar enviar o formulário (checkbox "ainda não tenho data")

	} else {
		_, err := time.Parse("02/01/2006", form.Data)
		if err != nil {
			form.Erros["data"] = "Informe data válida e no formato DD/MM/AAAA"
		}
	}
	if len(form.Erros) > 0 {
		mostrarEventos(w, r, http.StatusUnprocessableEntity, form)
		return
	}
	err := repo.Adicionar(r.Context(), Evento{Nome: form.Nome, Data: form.Data})
	if err != nil {
		http.Error(w, "Erro ao registrar evento", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/eventos", http.StatusSeeOther)
}

func listarEventos(w http.ResponseWriter, r *http.Request) {
	mostrarEventos(w, r, http.StatusOK, formEvento{})
}

func rotas() http.Handler { //lista as possíveis rotas que o mux entrega
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", handleHealth)
	mux.HandleFunc("GET /eventos", listarEventos)
	mux.HandleFunc("POST /eventos", criarEvento)
	mux.HandleFunc("GET /jogar", jogar)
	mux.HandleFunc("POST /jogar/responder", responder)
	return mux
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "ok")
}

func main() {
	_ = godotenv.Load()
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		log.Fatal("defina a variável de ambiente DATABASE_URL")
	}

	pool, err := pgxpool.New(context.Background(), url)
	if err != nil {
		log.Fatal("DATABASE_URL inválida: ", err)
	}
	defer pool.Close()

	err = pool.Ping(context.Background())
	if err != nil {
		log.Fatal("não foi possível conectar DB: ", err)
	}
	err = rodarMigrations(url)
	if err != nil {
		log.Fatal("não foi possível rodar migrations: ", err)
	}
	repo = &repositorioPostgres{pool: pool}

	porta := os.Getenv("PORT")
	if porta == "" {
		porta = "8080"
	}

	fmt.Println("Servidor ligado! http://localhost:" + porta)
	srv := &http.Server{
		Addr:    ":" + porta,
		Handler: rotas(),
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Printf("servidor ouvindo em  %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("erro no servidor: %v", err)
		}
	}()
	<-ctx.Done()
	stop()
	log.Println("sinal recebido, desligando...")

	ctxDesligar, cancelar := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelar()
	if err := srv.Shutdown(ctxDesligar); err != nil {
		log.Printf("desligamento forçado: %v", err)
	}
	log.Println("servidor desligado")

}

func rodarMigrations(url string) error {
	db, err := sql.Open("pgx", url)
	if err != nil {
		return err
	}
	defer db.Close()

	goose.SetBaseFS(migrations.Arquivos)
	err = goose.SetDialect("postgres")
	if err != nil {
		return err
	}
	return goose.Up(db, ".")

}
