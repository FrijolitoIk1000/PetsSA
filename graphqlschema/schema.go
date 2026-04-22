package graphqlschema

import (
	"pets-app/database"

	"github.com/graphql-go/graphql"
)

// --- DEFINICIÓN DE TIPOS (Models) ---

var MedicamentoType = graphql.NewObject(graphql.ObjectConfig{
	Name: "Medicamento",
	Fields: graphql.Fields{
		"id":          &graphql.Field{Type: graphql.Int},
		"nombre":      &graphql.Field{Type: graphql.String},
		"descripcion": &graphql.Field{Type: graphql.String},
		"dosis":       &graphql.Field{Type: graphql.String},
	},
})

var MascotaType = graphql.NewObject(graphql.ObjectConfig{
	Name: "Mascota",
	Fields: graphql.Fields{
		"id":     &graphql.Field{Type: graphql.Int},
		"nombre": &graphql.Field{Type: graphql.String},
		"raza":   &graphql.Field{Type: graphql.String},
		"medicamentos": &graphql.Field{
			Type: graphql.NewList(MedicamentoType),
			Resolve: func(p graphql.ResolveParams) (interface{}, error) {
				mascota := p.Source.(map[string]interface{})
				rows, _ := database.DB.Query(`
					SELECT m.id, m.nombre, m.dosis 
					FROM medicamentos m
					JOIN mascota_medicamento mm ON m.id = mm.medicamento_id
					WHERE mm.mascota_id = ?`, mascota["id"])
				var meds []map[string]interface{}
				for rows.Next() {
					var id int
					var n, d string
					rows.Scan(&id, &n, &d)
					meds = append(meds, map[string]interface{}{"id": id, "nombre": n, "dosis": d})
				}
				return meds, nil
			},
		},
	},
})

var ClienteType = graphql.NewObject(graphql.ObjectConfig{
	Name: "Cliente",
	Fields: graphql.Fields{
		"id":        &graphql.Field{Type: graphql.Int},
		"cedula":    &graphql.Field{Type: graphql.String},
		"nombres":   &graphql.Field{Type: graphql.String},
		"apellidos": &graphql.Field{Type: graphql.String},
		"mascotas": &graphql.Field{
			Type: graphql.NewList(MascotaType),
			Resolve: func(p graphql.ResolveParams) (interface{}, error) {
				cliente := p.Source.(map[string]interface{})
				rows, _ := database.DB.Query("SELECT id, nombre, raza FROM mascotas WHERE cliente_id = ?", cliente["id"])
				var lista []map[string]interface{}
				for rows.Next() {
					var id int
					var n, r string
					rows.Scan(&id, &n, &r)
					lista = append(lista, map[string]interface{}{"id": id, "nombre": n, "raza": r})
				}
				return lista, nil
			},
		},
	},
})

// --- QUERIES (Lectura para Informes) ---

var RootQuery = graphql.NewObject(graphql.ObjectConfig{
	Name: "Query",
	Fields: graphql.Fields{

		// Obtener todos los clientes
		"clientes": &graphql.Field{
			Type: graphql.NewList(ClienteType),
			Resolve: func(p graphql.ResolveParams) (interface{}, error) {
				rows, err := database.DB.Query("SELECT id, cedula, nombres, apellidos FROM clientes")
				if err != nil {
					return nil, err
				}
				defer rows.Close()

				var res []map[string]interface{}
				for rows.Next() {
					var id int
					var c, n, a string
					rows.Scan(&id, &c, &n, &a)
					res = append(res, map[string]interface{}{
						"id": id, "cedula": c, "nombres": n, "apellidos": a,
					})
				}
				return res, nil
			},
		},

		// Obtener mascotas
		"mascotas": &graphql.Field{
			Type: graphql.NewList(MascotaType),
			Resolve: func(p graphql.ResolveParams) (interface{}, error) {
				rows, _ := database.DB.Query("SELECT id, nombre, raza FROM mascotas")
				var res []map[string]interface{}

				for rows.Next() {
					var id int
					var n, r string
					rows.Scan(&id, &n, &r)
					res = append(res, map[string]interface{}{
						"id": id, "nombre": n, "raza": r,
					})
				}
				return res, nil
			},
		},

		// Obtener medicamentos
		"medicamentos": &graphql.Field{
			Type: graphql.NewList(MedicamentoType),
			Resolve: func(p graphql.ResolveParams) (interface{}, error) {
				rows, _ := database.DB.Query("SELECT id, nombre, dosis FROM medicamentos")
				var res []map[string]interface{}

				for rows.Next() {
					var id int
					var n, d string
					rows.Scan(&id, &n, &d)
					res = append(res, map[string]interface{}{
						"id": id, "nombre": n, "dosis": d,
					})
				}
				return res, nil
			},
		},

		// Tu informe (lo dejamos)
		"informeGeneral": &graphql.Field{
			Type: graphql.NewList(ClienteType),
			Resolve: func(p graphql.ResolveParams) (interface{}, error) {
				rows, _ := database.DB.Query("SELECT id, cedula, nombres, apellidos FROM clientes")
				var res []map[string]interface{}

				for rows.Next() {
					var id int
					var c, n, a string
					rows.Scan(&id, &c, &n, &a)
					res = append(res, map[string]interface{}{
						"id": id, "cedula": c, "nombres": n, "apellidos": a,
					})
				}
				return res, nil
			},
		},
	},
})

// --- MUTATIONS (CRUD completo) ---

var RootMutation = graphql.NewObject(graphql.ObjectConfig{
	Name: "Mutation",
	Fields: graphql.Fields{
		"crearCliente": &graphql.Field{
			Type: ClienteType,
			Args: graphql.FieldConfigArgument{
				"cedula":    &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.String)},
				"nombres":   &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.String)},
				"apellidos": &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.String)},
			},
			Resolve: func(p graphql.ResolveParams) (interface{}, error) {
				c := p.Args["cedula"].(string)
				n := p.Args["nombres"].(string)
				a := p.Args["apellidos"].(string)

				res, _ := database.DB.Exec("INSERT INTO clientes (cedula, nombres, apellidos) VALUES (?,?,?)", c, n, a)
				id, _ := res.LastInsertId()

				return map[string]interface{}{"id": id, "cedula": c, "nombres": n, "apellidos": a}, nil
			},
		},

		"eliminarCliente": &graphql.Field{
			Type: graphql.String,
			Args: graphql.FieldConfigArgument{
				"id": &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.Int)},
			},
			Resolve: func(p graphql.ResolveParams) (interface{}, error) {
				id := p.Args["id"].(int)
				database.DB.Exec("DELETE FROM clientes WHERE id = ?", id)
				return "Cliente eliminado", nil
			},
		},
		"crearMascota": &graphql.Field{
			Type: MascotaType,
			Args: graphql.FieldConfigArgument{
				"nombre":     &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.String)},
				"raza":       &graphql.ArgumentConfig{Type: graphql.String},
				"cliente_id": &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.Int)},
			},
			Resolve: func(p graphql.ResolveParams) (interface{}, error) {
				n := p.Args["nombre"].(string)
				r := p.Args["raza"].(string)
				clienteID := p.Args["cliente_id"].(int)

				res, _ := database.DB.Exec("INSERT INTO mascotas (nombre, raza, cliente_id) VALUES (?,?,?)", n, r, clienteID)
				id, _ := res.LastInsertId()

				return map[string]interface{}{"id": id, "nombre": n, "raza": r}, nil
			},
		},

		"eliminarMascota": &graphql.Field{
			Type: graphql.String,
			Args: graphql.FieldConfigArgument{
				"id": &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.Int)},
			},
			Resolve: func(p graphql.ResolveParams) (interface{}, error) {
				id := p.Args["id"].(int)
				database.DB.Exec("DELETE FROM mascotas WHERE id = ?", id)
				return "Mascota eliminada", nil
			},
		},
		"crearMedicamento": &graphql.Field{
			Type: MedicamentoType,
			Args: graphql.FieldConfigArgument{
				"nombre": &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.String)},
				"dosis":  &graphql.ArgumentConfig{Type: graphql.String},
			},
			Resolve: func(p graphql.ResolveParams) (interface{}, error) {
				n := p.Args["nombre"].(string)
				d, _ := p.Args["dosis"].(string)

				res, _ := database.DB.Exec("INSERT INTO medicamentos (nombre, dosis) VALUES (?,?)", n, d)
				id, _ := res.LastInsertId()

				return map[string]interface{}{"id": id, "nombre": n, "dosis": d}, nil
			},
		},
		"asignarMedicamento": &graphql.Field{
			Type: graphql.String,
			Args: graphql.FieldConfigArgument{
				"mascota_id":     &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.Int)},
				"medicamento_id": &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.Int)},
			},
			Resolve: func(p graphql.ResolveParams) (interface{}, error) {
				mID := p.Args["mascota_id"].(int)
				medID := p.Args["medicamento_id"].(int)

				_, err := database.DB.Exec("INSERT INTO mascota_medicamento (mascota_id, medicamento_id) VALUES (?,?)", mID, medID)
				if err != nil {
					return nil, err
				}

				return "Medicamento asignado", nil
			},
		},
	},
})

var Schema, _ = graphql.NewSchema(graphql.SchemaConfig{
	Query:    RootQuery,
	Mutation: RootMutation,
})
