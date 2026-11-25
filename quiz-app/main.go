package main

import (
	"database/sql"
	"flag"
	"fmt"
	"log"
	"net/http"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func openDB(dsn string) (*sql.DB, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping db: %w", err)
	}

	if err := migrate(db, "migrations"); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}

	return db, nil
}

func main() {
	addr := flag.String("addr", ":8080", "address to listen on")
	dsn := flag.String("db", "postgres://quiz:quiz@localhost:5432/quiz?sslmode=disable", "postgres DSN")

	flag.Parse()

	db, err := openDB(*dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	srv := &server{
		store: NewNoteStore(db),
		users: NewUserStore(db),
	}

	mux := http.NewServeMux()

	mux.HandleFunc("POST /signup", srv.signup)
	mux.HandleFunc("POST /login", srv.login)
	mux.HandleFunc("/signup", methodNotAllowed("POST"))
	mux.HandleFunc("/login", methodNotAllowed("POST"))

	mux.HandleFunc("GET /notes", srv.listNotes)
	mux.HandleFunc("POST /notes", srv.createNote)
	mux.HandleFunc("GET /notes/{id}", srv.getNote)
	mux.HandleFunc("PUT /notes/{id}", srv.updateNote)
	mux.HandleFunc("DELETE /notes/{id}", srv.deleteNote)

	mux.HandleFunc("/notes", methodNotAllowed("GET, POST"))
	mux.HandleFunc("/notes/{id}", methodNotAllowed("GET, PUT, DELETE"))
	mux.HandleFunc("/", notFound)

	log.Println("listening on", *addr)
	log.Fatal(http.ListenAndServe(*addr, mux))
}
