package handlers

import (
	"encoding/json"
	"net/http"

	"pets-app/database"
	"pets-app/models"
)

func GetMascotas(w http.ResponseWriter, r *http.Request) {
	rows, _ := database.DB.Query("SELECT * FROM mascotas")

	var lista []models.Mascota
	for rows.Next() {
		var m models.Mascota
		rows.Scan(&m.ID, &m.Nombre, &m.Raza, &m.Edad, &m.Peso, &m.ClienteID)
		lista = append(lista, m)
	}
	json.NewEncoder(w).Encode(lista)
}

func CreateMascota(w http.ResponseWriter, r *http.Request) {
	var m models.Mascota

	err := json.NewDecoder(r.Body).Decode(&m)
	if err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	if m.ClienteID == 0 {
		http.Error(w, "cliente_id es obligatorio", http.StatusBadRequest)
		return
	}

	_, err = database.DB.Exec(
		"INSERT INTO mascotas (nombre,raza,edad,peso,cliente_id) VALUES (?,?,?,?,?)",
		m.Nombre, m.Raza, m.Edad, m.Peso, m.ClienteID,
	)

	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	w.Write([]byte("Mascota creada correctamente"))
}

func AsignarMedicamento(w http.ResponseWriter, r *http.Request) {
	var data struct {
		MascotaID     int `json:"mascota_id"`
		MedicamentoID int `json:"medicamento_id"`
	}
	json.NewDecoder(r.Body).Decode(&data)

	_, err := database.DB.Exec(
		"INSERT INTO mascota_medicamento (mascota_id, medicamento_id) VALUES (?, ?)",
		data.MascotaID, data.MedicamentoID,
	)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	w.Write([]byte("OK"))
}

func DeleteMascota(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	_, err := database.DB.Exec("DELETE FROM mascotas WHERE id = ?", id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Write([]byte("OK"))
}
