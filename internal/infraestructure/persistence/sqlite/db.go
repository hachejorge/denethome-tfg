package sqlite

import (
	"database/sql"
	"fmt"
)

func OpenSQLite(path string) *sql.DB {
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		panic(fmt.Sprintf("error abriendo SQLite: %v", err))
	}
	if err := db.Ping(); err != nil {
		panic(fmt.Sprintf("error conectando a SQLite: %v", err))
	}

	db.SetMaxOpenConns(1)               // SQLite no soporta escrituras concurrentes
	db.Exec("PRAGMA journal_mode=WAL;") // WAL permite lecturas simultáneas a escrituras

	return db
}
