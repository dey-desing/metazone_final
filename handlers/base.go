
// Aqui se definen funciones comunes para los handlers, como 
// renderizar templates, manejar sesiones y extraer parámetros de la URL.

package handlers

import (
	"fmt"
	"html/template"
	"net/http"
	"path/filepath"
	"strconv"

	"metazone/models"

	"github.com/gorilla/mux"
)

// TemplateData es la estructura que se pasa a cada template HTML.
type TemplateData struct {
	Titulo       string
	Usuario      *models.Usuario
	EsAdmin      bool
	Error        string
	Exito        string
	Datos        interface{}
	CarritoTotal int
}

// render carga y ejecuta un template HTML.
// pagina puede ser "login.html" o "admin/dashboard.html"
func render(w http.ResponseWriter, r *http.Request, c *Ctx, pagina string, data *TemplateData) {
	// Cargar usuario de la sesión si no viene en data
	if data.Usuario == nil {
		data.Usuario = usuarioDeSesion(r, c)
	}
	if data.Usuario != nil {
		data.EsAdmin = data.Usuario.EsAdmin()
	}

	base := filepath.Join("templates", "layouts", "base.html")
	pag  := filepath.Join("templates", "pages", pagina)

	tmpl, err := template.ParseFiles(base, pag)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error cargando template '%s': %v", pagina, err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.ExecuteTemplate(w, "base", data); err != nil {
		http.Error(w, "Error renderizando página: "+err.Error(), http.StatusInternalServerError)
	}
}

// usuarioDeSesion lee la cookie y retorna el usuario logueado (o nil).
func usuarioDeSesion(r *http.Request, c *Ctx) *models.Usuario {
	sesion, err := c.Store.Get(r, "metazone-session")
	if err != nil {
		return nil
	}
	id, ok := sesion.Values["usuario_id"].(int)
	if !ok || id == 0 {
		return nil
	}
	var u models.Usuario
	err = c.DB.QueryRow(
		"SELECT id, nombre, apellido, email, rol FROM usuarios WHERE id = ?", id,
	).Scan(&u.ID, &u.Nombre, &u.Apellido, &u.Email, &u.Rol)
	if err != nil {
		return nil
	}
	return &u
}

// guardarSesion persiste el usuario en la cookie.
func guardarSesion(w http.ResponseWriter, r *http.Request, c *Ctx, u *models.Usuario) {
	sesion, _ := c.Store.Get(r, "metazone-session")
	sesion.Values["usuario_id"]  = u.ID
	sesion.Values["usuario_rol"] = u.Rol
	sesion.Save(r, w)
}

// cerrarSesion elimina la cookie de sesión.
func cerrarSesion(w http.ResponseWriter, r *http.Request, c *Ctx) {
	sesion, _ := c.Store.Get(r, "metazone-session")
	sesion.Options.MaxAge = -1
	sesion.Save(r, w)
}

// param extrae un parámetro de la URL: /productos/{id}
func param(r *http.Request, nombre string) string {
	return mux.Vars(r)[nombre]
}

// paramInt extrae un parámetro numérico de la URL.
func paramInt(r *http.Request, nombre string) int {
	n, _ := strconv.Atoi(param(r, nombre))
	return n
}

// itoa convierte int a string.
func itoa(n int) string {
	return strconv.Itoa(n)
}
