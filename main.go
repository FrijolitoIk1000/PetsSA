package main

import (
	"encoding/json"
	"log"
	"net/http"

	"pets-app/database"
	"pets-app/graphqlschema"
	"pets-app/handlers"

	"github.com/graphql-go/graphql"
)

func main() {
	// 1. Inicializar la conexión a la base de datos
	database.Connect()

	// 2. Servir archivos estáticos (Interfaz Frontend)
	// Esto permite que si creas un index.html en la raíz, se cargue al entrar a http://localhost:8080
	http.Handle("/", http.FileServer(http.Dir("./")))

	// CLIENTES
	http.HandleFunc("/clientes", handlers.GetClientes)
	http.HandleFunc("/clientes/create", handlers.CreateCliente)
	http.HandleFunc("/clientes/update", handlers.UpdateCliente)
	http.HandleFunc("/clientes/delete", handlers.DeleteCliente)

	// MASCOTAS
	http.HandleFunc("/mascotas", handlers.GetMascotas)
	http.HandleFunc("/mascotas/create", handlers.CreateMascota)
	http.HandleFunc("/mascotas/delete", handlers.DeleteMascota)
	http.HandleFunc("/mascotas/asignar", handlers.AsignarMedicamento)

	// MEDICAMENTOS
	http.HandleFunc("/medicamentos", handlers.GetMedicamentos)
	http.HandleFunc("/medicamentos/create", handlers.CreateMedicamento)
	http.HandleFunc("/medicamentos/delete", handlers.DeleteMedicamento)

	// GRAPHQL

	http.HandleFunc("/graphql", func(w http.ResponseWriter, r *http.Request) {
		// Soporte para GET (GraphiQL) y POST (Consultas reales)
		var params struct {
			Query string `json:"query"`
		}

		if r.Method == "POST" {
			if err := json.NewDecoder(r.Body).Decode(&params); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
		} else {
			params.Query = r.URL.Query().Get("query")
		}

		result := graphql.Do(graphql.Params{
			Schema:        graphqlschema.Schema,
			RequestString: params.Query,
		})

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result)
	})

	// REPORTE
	http.HandleFunc("/reporte", handlersReporte)

	log.Println("Servidor iniciado en: http://localhost:8080")
	// Usar log.Fatal para capturar si el servidor no puede iniciar
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func handlersReporte(w http.ResponseWriter, r *http.Request) {
	// Es importante verificar que database.DB no sea nil
	if database.DB == nil {
		http.Error(w, "Base de datos no conectada", http.StatusInternalServerError)
		return
	}

	rows, err := database.DB.Query(`
		SELECT c.nombres, m.nombre, med.nombre
		FROM clientes c
		JOIN mascotas m ON m.cliente_id = c.id
		JOIN mascota_medicamento mm ON mm.mascota_id = m.id
		JOIN medicamentos med ON med.id = mm.medicamento_id
	`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var data []map[string]string
	for rows.Next() {
		var c, m, med string
		if err := rows.Scan(&c, &m, &med); err != nil {
			continue
		}
		data = append(data, map[string]string{
			"cliente":     c,
			"mascota":     m,
			"medicamento": med,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}
