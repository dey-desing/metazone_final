// Struct Usuario

package models

import "time"

type Usuario struct {
	ID       int
	Nombre   string
	Apellido string
	Email    string
	Password string
	Rol      string
	Activo   bool
	CreadoEn time.Time
}

func (u *Usuario) NombreCompleto() string {
	return u.Nombre + " " + u.Apellido
}

func (u *Usuario) EsAdmin() bool {
	return u.Rol == "admin"
}

// RegistroInput — datos del formulario de registro
type RegistroInput struct {
	Nombre          string
	Apellido        string
	Email           string
	Password        string
	ConfirmPassword string
}

func (r *RegistroInput) Validar() []string {
	var errores []string
	if r.Nombre == "" {
		errores = append(errores, "El nombre es obligatorio")
	}
	if r.Apellido == "" {
		errores = append(errores, "El apellido es obligatorio")
	}
	if r.Email == "" {
		errores = append(errores, "El email es obligatorio")
	}
	if len(r.Password) < 6 {
		errores = append(errores, "La contraseña debe tener mínimo 6 caracteres")
	}
	if r.Password != r.ConfirmPassword {
		errores = append(errores, "Las contraseñas no coinciden")
	}
	return errores
}
