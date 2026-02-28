// Aqui se definen los middlewares para la aplicación, como autenticación, autorización y logging.
// El middleware de autenticación verifica que el usuario tenga una sesión activa antes de acceder a ciertas rutas.
// El middleware de autorización verifica que el usuario tenga el rol adecuado (por ejemplo, admin) para acceder a rutas protegidas.
// El middleware de logging registra cada petición HTTP con su método, URL y tiempo de respuesta.

package middleware

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/sessions"
)

type contextKey string

const UsuarioIDKey contextKey = "usuarioID"
const UsuarioRolKey contextKey = "usuarioRol"

// Logger registra cada petición HTTP.
func Logger(siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		inicio := time.Now()
		siguiente.ServeHTTP(w, r)
		log.Printf("%-6s %-40s %v", r.Method, r.URL.Path, time.Since(inicio))
	})
}

// Auth verifica que el usuario tenga sesión activa.
func Auth(store *sessions.CookieStore, siguiente http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sesion, err := store.Get(r, "metazone-session")
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		usuarioID, ok := sesion.Values["usuario_id"].(int)
		if !ok || usuarioID == 0 {
			sesion.Values["redirect_after_login"] = r.URL.Path
			sesion.Save(r, w)
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		ctx := context.WithValue(r.Context(), UsuarioIDKey, usuarioID)
		ctx = context.WithValue(ctx, UsuarioRolKey, sesion.Values["usuario_rol"])
		siguiente.ServeHTTP(w, r.WithContext(ctx))
	}
}

// AdminOnly verifica que el usuario sea administrador.
func AdminOnly(store *sessions.CookieStore, siguiente http.HandlerFunc) http.HandlerFunc {
	return Auth(store, func(w http.ResponseWriter, r *http.Request) {
		rol, _ := r.Context().Value(UsuarioRolKey).(string)
		if rol != "admin" {
			http.Error(w, "Acceso denegado — se requieren permisos de administrador", http.StatusForbidden)
			return
		}
		siguiente.ServeHTTP(w, r)
	})
}

// ObtenerUsuarioID extrae el ID del usuario del contexto.
func ObtenerUsuarioID(r *http.Request) int {
	id, _ := r.Context().Value(UsuarioIDKey).(int)
	return id
}

// ObtenerRol extrae el rol del usuario del contexto.
func ObtenerRol(r *http.Request) string {
	rol, _ := r.Context().Value(UsuarioRolKey).(string)
	return rol
}
