// Aqui se inicializa la aplicación: 
// se conecta a la base de datos, se configuran las rutas y middlewares, y se inicia el servidor HTTP.

package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"metazone/database"
	"metazone/handlers"
	"metazone/middleware"

	"github.com/gorilla/mux"
	"github.com/gorilla/sessions"
)

func main() {
	// 1. Conectar a MySQL (Laragon)
	db, err := database.Conectar()
	if err != nil {
		log.Fatalf("Error conectando a la BD: %v", err)
	}
	defer db.Close()

	// 2. Crear tablas si no existen + datos de ejemplo
	if err := database.Migrate(db); err != nil {
		log.Fatalf("Error creando tablas: %v", err)
	}

	// 3. Clave para firmar las cookies de sesión
	claveSecreta := os.Getenv("SESSION_SECRET")
	if claveSecreta == "" {
		claveSecreta = "metazone-clave-secreta-dev-2024"
	}
	store := sessions.NewCookieStore([]byte(claveSecreta))

	// 4. Router principal
	r := mux.NewRouter()

	// 5. Registrar todas las rutas
	handlers.RegistrarRutas(r, db, store)

	// 6. Archivos estáticos (imágenes, CSS propios)
	r.PathPrefix("/static/").Handler(
		http.StripPrefix("/static/", http.FileServer(http.Dir("./static"))),
	)

	// 7. Middleware global de logging
	handler := middleware.Logger(r)

	// 8. Iniciar servidor
	puerto := os.Getenv("PORT")
	if puerto == "" {
		puerto = "8080"
	}
	fmt.Printf("\nMetaZone corriendo en http://localhost:%s\n", puerto)
	fmt.Println("   Presiona Ctrl+C para detener\n")

	if err := http.ListenAndServe(":"+puerto, handler); err != nil {
		log.Fatalf("Error iniciando servidor: %v", err)
	}
}
