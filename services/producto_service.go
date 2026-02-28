// Logica del funcionamiento del proceso de pedido: 
// creación de pedidos, listado de pedidos del usuario, detalles de cada pedido, listado de todos los pedidos (admin) y actualización del estado del pedido (admin).

package services

import (
	"database/sql"
	"fmt"

	"metazone/models"
)

func ListarProductos(db *sql.DB) ([]models.Producto, error) {
	rows, err := db.Query(`
		SELECT p.id, p.nombre, p.descripcion, p.precio, p.stock,
		       COALESCE(p.imagen,''), COALESCE(c.nombre,'Sin categoría')
		FROM productos p
		LEFT JOIN categorias c ON p.categoria_id = c.id
		WHERE p.activo = TRUE ORDER BY p.creado_en DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var lista []models.Producto
	for rows.Next() {
		var p models.Producto
		rows.Scan(&p.ID, &p.Nombre, &p.Descripcion, &p.Precio, &p.Stock, &p.Imagen, &p.Categoria)
		lista = append(lista, p)
	}
	return lista, nil
}

func ListarProductosAdmin(db *sql.DB) ([]models.Producto, error) {
	rows, err := db.Query(`
		SELECT p.id, p.nombre, p.descripcion, p.precio, p.stock,
		       COALESCE(p.imagen,''), COALESCE(c.nombre,'Sin categoría'), p.activo
		FROM productos p
		LEFT JOIN categorias c ON p.categoria_id = c.id
		ORDER BY p.creado_en DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var lista []models.Producto
	for rows.Next() {
		var p models.Producto
		rows.Scan(&p.ID, &p.Nombre, &p.Descripcion, &p.Precio, &p.Stock, &p.Imagen, &p.Categoria, &p.Activo)
		lista = append(lista, p)
	}
	return lista, nil
}

func ObtenerProducto(db *sql.DB, id int) (*models.Producto, error) {
	p := &models.Producto{}
	err := db.QueryRow(`
		SELECT p.id, p.nombre, p.descripcion, p.precio, p.stock,
		       COALESCE(p.imagen,''), COALESCE(c.nombre,''), p.categoria_id
		FROM productos p
		LEFT JOIN categorias c ON p.categoria_id = c.id
		WHERE p.id = ? AND p.activo = TRUE`, id,
	).Scan(&p.ID, &p.Nombre, &p.Descripcion, &p.Precio, &p.Stock, &p.Imagen, &p.Categoria, &p.CategoriaID)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("producto no encontrado")
	}
	return p, err
}

func BuscarProductos(db *sql.DB, termino string) ([]models.Producto, error) {
	patron := "%" + termino + "%"
	rows, err := db.Query(`
		SELECT p.id, p.nombre, p.descripcion, p.precio, p.stock,
		       COALESCE(p.imagen,''), COALESCE(c.nombre,'')
		FROM productos p
		LEFT JOIN categorias c ON p.categoria_id = c.id
		WHERE p.activo = TRUE AND (p.nombre LIKE ? OR p.descripcion LIKE ? OR c.nombre LIKE ?)
		ORDER BY p.nombre`, patron, patron, patron)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var lista []models.Producto
	for rows.Next() {
		var p models.Producto
		rows.Scan(&p.ID, &p.Nombre, &p.Descripcion, &p.Precio, &p.Stock, &p.Imagen, &p.Categoria)
		lista = append(lista, p)
	}
	return lista, nil
}

func CrearProducto(db *sql.DB, input models.ProductoInput) error {
	_, err := db.Exec(
		"INSERT INTO productos (nombre, descripcion, precio, stock, imagen, categoria_id) VALUES (?, ?, ?, ?, ?, ?)",
		input.Nombre, input.Descripcion, input.Precio, input.Stock, input.Imagen, input.CategoriaID,
	)
	return err
}

func ActualizarProducto(db *sql.DB, id int, input models.ProductoInput) error {
	_, err := db.Exec(
		"UPDATE productos SET nombre=?, descripcion=?, precio=?, stock=?, imagen=?, categoria_id=? WHERE id=?",
		input.Nombre, input.Descripcion, input.Precio, input.Stock, input.Imagen, input.CategoriaID, id,
	)
	return err
}

func ActualizarStock(db *sql.DB, productoID, nuevoStock int) error {
	_, err := db.Exec("UPDATE productos SET stock = ? WHERE id = ?", nuevoStock, productoID)
	return err
}

func ListarCategorias(db *sql.DB) ([]models.Categoria, error) {
	rows, err := db.Query("SELECT id, nombre, slug FROM categorias ORDER BY nombre")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var lista []models.Categoria
	for rows.Next() {
		var c models.Categoria
		rows.Scan(&c.ID, &c.Nombre, &c.Slug)
		lista = append(lista, c)
	}
	return lista, nil
}
