// Lógica de negocio relacionada con los usuarios: 
// registro, autenticación, obtención de datos y actualización de perfil.

package services

import (
	"database/sql"
	"errors"
	"fmt"

	"metazone/models"

	"golang.org/x/crypto/bcrypt"
)

func RegistrarUsuario(db *sql.DB, input models.RegistroInput) (*models.Usuario, error) {
	var existe int
	db.QueryRow("SELECT COUNT(*) FROM usuarios WHERE email = ?", input.Email).Scan(&existe)
	if existe > 0 {
		return nil, errors.New("ya existe una cuenta con ese email")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("error hasheando contraseña: %w", err)
	}

	result, err := db.Exec(
		"INSERT INTO usuarios (nombre, apellido, email, password) VALUES (?, ?, ?, ?)",
		input.Nombre, input.Apellido, input.Email, string(hash),
	)
	if err != nil {
		return nil, fmt.Errorf("error creando usuario: %w", err)
	}

	id, _ := result.LastInsertId()
	db.Exec("INSERT INTO carritos (usuario_id) VALUES (?)", id)

	return &models.Usuario{
		ID:       int(id),
		Nombre:   input.Nombre,
		Apellido: input.Apellido,
		Email:    input.Email,
		Rol:      "cliente",
		Activo:   true,
	}, nil
}

func AutenticarUsuario(db *sql.DB, email, password string) (*models.Usuario, error) {
	u := &models.Usuario{}
	err := db.QueryRow(
		"SELECT id, nombre, apellido, email, password, rol, activo FROM usuarios WHERE email = ? AND activo = TRUE",
		email,
	).Scan(&u.ID, &u.Nombre, &u.Apellido, &u.Email, &u.Password, &u.Rol, &u.Activo)

	if err == sql.ErrNoRows {
		return nil, errors.New("credenciales incorrectas")
	}
	if err != nil {
		return nil, fmt.Errorf("error buscando usuario: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password)); err != nil {
		return nil, errors.New("credenciales incorrectas")
	}
	return u, nil
}

func ObtenerUsuarioPorID(db *sql.DB, id int) (*models.Usuario, error) {
	u := &models.Usuario{}
	err := db.QueryRow(
		"SELECT id, nombre, apellido, email, rol, activo FROM usuarios WHERE id = ?", id,
	).Scan(&u.ID, &u.Nombre, &u.Apellido, &u.Email, &u.Rol, &u.Activo)
	if err == sql.ErrNoRows {
		return nil, errors.New("usuario no encontrado")
	}
	return u, err
}

func ActualizarPerfil(db *sql.DB, usuarioID int, nombre, apellido string) error {
	_, err := db.Exec(
		"UPDATE usuarios SET nombre = ?, apellido = ? WHERE id = ?",
		nombre, apellido, usuarioID,
	)
	return err
}

func ListarUsuarios(db *sql.DB) ([]models.Usuario, error) {
	rows, err := db.Query(
		"SELECT id, nombre, apellido, email, rol, activo, creado_en FROM usuarios ORDER BY creado_en DESC",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var lista []models.Usuario
	for rows.Next() {
		var u models.Usuario
		rows.Scan(&u.ID, &u.Nombre, &u.Apellido, &u.Email, &u.Rol, &u.Activo, &u.CreadoEn)
		lista = append(lista, u)
	}
	return lista, nil
}
