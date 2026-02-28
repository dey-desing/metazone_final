//Responsable de manejar todo lo relacionado con los usuarios: 
// registro, login, logout, perfil y actualización de datos personales.

package handlers

import (
	"net/http"

	"metazone/models"
	"metazone/services"
)

func (c *Ctx) Home(w http.ResponseWriter, r *http.Request) {
	productos, _ := services.ListarProductos(c.DB)
	if len(productos) > 4 {
		productos = productos[:4]
	}
	render(w, r, c, "landing.html", &TemplateData{
		Titulo: "MetaZone — Tu tienda online",
		Datos:  productos,
	})
}

func (c *Ctx) RegistroForm(w http.ResponseWriter, r *http.Request) {
	render(w, r, c, "registro.html", &TemplateData{Titulo: "Crear cuenta — MetaZone"})
}

func (c *Ctx) RegistroSubmit(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	input := models.RegistroInput{
		Nombre:          r.FormValue("nombre"),
		Apellido:        r.FormValue("apellido"),
		Email:           r.FormValue("email"),
		Password:        r.FormValue("password"),
		ConfirmPassword: r.FormValue("confirmar_password"),
	}
	if errores := input.Validar(); len(errores) > 0 {
		render(w, r, c, "registro.html", &TemplateData{Titulo: "Crear cuenta", Error: errores[0]})
		return
	}
	usuario, err := services.RegistrarUsuario(c.DB, input)
	if err != nil {
		render(w, r, c, "registro.html", &TemplateData{Titulo: "Crear cuenta", Error: err.Error()})
		return
	}
	guardarSesion(w, r, c, usuario)
	http.Redirect(w, r, "/productos", http.StatusSeeOther)
}

func (c *Ctx) LoginForm(w http.ResponseWriter, r *http.Request) {
	render(w, r, c, "login.html", &TemplateData{Titulo: "Iniciar sesión — MetaZone"})
}

func (c *Ctx) LoginSubmit(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	usuario, err := services.AutenticarUsuario(c.DB, r.FormValue("email"), r.FormValue("password"))
	if err != nil {
		render(w, r, c, "login.html", &TemplateData{Titulo: "Iniciar sesión", Error: "Email o contraseña incorrectos"})
		return
	}
	guardarSesion(w, r, c, usuario)

	sesion, _ := c.Store.Get(r, "metazone-session")
	redirectURL := "/productos"
	if url, ok := sesion.Values["redirect_after_login"].(string); ok && url != "" {
		redirectURL = url
		delete(sesion.Values, "redirect_after_login")
		sesion.Save(r, w)
	}
	http.Redirect(w, r, redirectURL, http.StatusSeeOther)
}

func (c *Ctx) Logout(w http.ResponseWriter, r *http.Request) {
	cerrarSesion(w, r, c)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (c *Ctx) Perfil(w http.ResponseWriter, r *http.Request) {
	render(w, r, c, "perfil.html", &TemplateData{Titulo: "Mi perfil — MetaZone"})
}

func (c *Ctx) PerfilUpdate(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	u := usuarioDeSesion(r, c)
	if u == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	if err := services.ActualizarPerfil(c.DB, u.ID, r.FormValue("nombre"), r.FormValue("apellido")); err != nil {
		render(w, r, c, "perfil.html", &TemplateData{Titulo: "Mi perfil", Error: "Error al actualizar"})
		return
	}
	render(w, r, c, "perfil.html", &TemplateData{Titulo: "Mi perfil", Exito: "Perfil actualizado correctamente"})
}
