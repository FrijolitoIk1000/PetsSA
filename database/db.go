package database

import (
	"database/sql"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

func Connect() {
	var err error
	DB, err = sql.Open("sqlite3", "./pets.db")
	if err != nil {
		log.Fatal(err)
	}
	createTables()
}

func createTables() {
	query := `
	CREATE TABLE IF NOT EXISTS clientes (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		cedula TEXT,
		nombres TEXT,
		apellidos TEXT,
		direccion TEXT,
		telefono TEXT
	);

	CREATE TABLE IF NOT EXISTS mascotas (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		nombre TEXT,
		raza TEXT,
		edad INTEGER,
		peso REAL,
		cliente_id INTEGER
	);

	CREATE TABLE IF NOT EXISTS medicamentos (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		nombre TEXT,
		descripcion TEXT,
		dosis TEXT
	);

	CREATE TABLE IF NOT EXISTS mascota_medicamento (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		mascota_id INTEGER,
		medicamento_id INTEGER
	);
	`
	_, err := DB.Exec(query)
	if err != nil {
		log.Fatal(err)
	}
}
