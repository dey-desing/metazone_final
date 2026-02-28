//Esto permitirá pasar la conexión a la base de datos y 
// el store de sesiones a cada handler sin tener que usar variables globales.
//Con esto, cada handler recibe un contexto con las dependencias necesarias para funcionar.

package handlers

import (
	"database/sql"

	"github.com/gorilla/sessions"
)

// Ctx agrupa las dependencias que necesita cada handler.
type Ctx struct {
	DB    *sql.DB
	Store *sessions.CookieStore
}
