package handlers

import (
	"encoding/json"
	"net/http"

	"pets-app/database"
	"pets-app/models"
)

func GetClientes(w http.ResponseWriter, r *http.Request) {
	rows, _ := database.DB.Query("SELECT * FROM clientes")

	var lista []models.Cliente
	for rows.Next() {
		var c models.Cliente
		rows.Scan(&c.ID, &c.Cedula, &c.Nombres, &c.Apellidos, &c.Direccion, &c.Telefono)
		lista = append(lista, c)
	}
	json.NewEncoder(w).Encode(lista)
}

func CreateCliente(w http.ResponseWriter, r *http.Request) {
	var c models.Cliente
	json.NewDecoder(r.Body).Decode(&c)

	_, err := database.DB.Exec(
		"INSERT INTO clientes (cedula,nombres,apellidos,direccion,telefono) VALUES (?,?,?,?,?)",
		c.Cedula, c.Nombres, c.Apellidos, c.Direccion, c.Telefono,
	)

	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	w.Write([]byte("OK"))
}

func UpdateCliente(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	var c models.Cliente
	json.NewDecoder(r.Body).Decode(&c)

	_, err := database.DB.Exec(
		"UPDATE clientes SET cedula=?,nombres=?,apellidos=?,direccion=?,telefono=? WHERE id=?",
		c.Cedula, c.Nombres, c.Apellidos, c.Direccion, c.Telefono, id,
	)

	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	w.Write([]byte("UPDATED"))
}

func DeleteCliente(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")

	_, err := database.DB.Exec("DELETE FROM clientes WHERE id=?", id)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	w.Write([]byte("DELETED"))
}
