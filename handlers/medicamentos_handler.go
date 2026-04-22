package handlers

import (
	"encoding/json"
	"net/http"

	"pets-app/database"
	"pets-app/models"
)

func GetMedicamentos(w http.ResponseWriter, r *http.Request) {
	rows, _ := database.DB.Query("SELECT * FROM medicamentos")

	var lista []models.Medicamento
	for rows.Next() {
		var m models.Medicamento
		rows.Scan(&m.ID, &m.Nombre, &m.Descripcion, &m.Dosis)
		lista = append(lista, m)
	}
	json.NewEncoder(w).Encode(lista)
}

func CreateMedicamento(w http.ResponseWriter, r *http.Request) {
	var m models.Medicamento
	json.NewDecoder(r.Body).Decode(&m)

	_, err := database.DB.Exec(
		"INSERT INTO medicamentos (nombre,descripcion,dosis) VALUES (?,?,?)",
		m.Nombre, m.Descripcion, m.Dosis,
	)

	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	w.Write([]byte("OK"))
}

func DeleteMedicamento(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	_, err := database.DB.Exec("DELETE FROM medicamentos WHERE id = ?", id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Write([]byte("OK"))
}
