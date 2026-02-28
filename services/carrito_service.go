//Logica de negocio del carrito de compras: 
// obtener carrito, agregar producto, actualizar cantidad, eliminar producto y vaciar carrito.

package services

import (
	"database/sql"
	"errors"
	"fmt"

	"metazone/models"
)

func ObtenerCarrito(db *sql.DB, usuarioID int) (*models.ResumenCarrito, error) {
	var carritoID int
	err := db.QueryRow("SELECT id FROM carritos WHERE usuario_id = ?", usuarioID).Scan(&carritoID)
	if err == sql.ErrNoRows {
		result, _ := db.Exec("INSERT INTO carritos (usuario_id) VALUES (?)", usuarioID)
		id, _ := result.LastInsertId()
		carritoID = int(id)
	} else if err != nil {
		return nil, fmt.Errorf("error obteniendo carrito: %w", err)
	}

	rows, err := db.Query(`
		SELECT ci.id, ci.carrito_id, ci.producto_id, ci.cantidad,
		       p.nombre, p.precio, COALESCE(p.imagen,''), p.stock
		FROM carrito_items ci
		JOIN productos p ON ci.producto_id = p.id
		WHERE ci.carrito_id = ? ORDER BY ci.id`, carritoID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	resumen := &models.ResumenCarrito{}
	for rows.Next() {
		var item models.CarritoItem
		rows.Scan(&item.ID, &item.CarritoID, &item.ProductoID, &item.Cantidad,
			&item.Nombre, &item.Precio, &item.Imagen, &item.Stock)
		resumen.Items = append(resumen.Items, item)
	}
	resumen.CalcularTotales()
	return resumen, nil
}

func AgregarAlCarrito(db *sql.DB, usuarioID, productoID, cantidad int) error {
	var stock int
	err := db.QueryRow("SELECT stock FROM productos WHERE id = ? AND activo = TRUE", productoID).Scan(&stock)
	if err == sql.ErrNoRows {
		return errors.New("producto no encontrado")
	}
	if stock < cantidad {
		return fmt.Errorf("solo hay %d unidades disponibles", stock)
	}

	var carritoID int
	err = db.QueryRow("SELECT id FROM carritos WHERE usuario_id = ?", usuarioID).Scan(&carritoID)
	if err == sql.ErrNoRows {
		result, _ := db.Exec("INSERT INTO carritos (usuario_id) VALUES (?)", usuarioID)
		id, _ := result.LastInsertId()
		carritoID = int(id)
	}

	_, err = db.Exec(`
		INSERT INTO carrito_items (carrito_id, producto_id, cantidad)
		VALUES (?, ?, ?)
		ON DUPLICATE KEY UPDATE cantidad = cantidad + VALUES(cantidad)`,
		carritoID, productoID, cantidad)
	return err
}

func ActualizarCantidad(db *sql.DB, usuarioID, itemID, cantidad int) error {
	if cantidad <= 0 {
		return EliminarDelCarrito(db, usuarioID, itemID)
	}
	_, err := db.Exec(`
		UPDATE carrito_items ci
		JOIN carritos c ON ci.carrito_id = c.id
		SET ci.cantidad = ?
		WHERE ci.id = ? AND c.usuario_id = ?`,
		cantidad, itemID, usuarioID)
	return err
}

func EliminarDelCarrito(db *sql.DB, usuarioID, itemID int) error {
	_, err := db.Exec(`
		DELETE ci FROM carrito_items ci
		JOIN carritos c ON ci.carrito_id = c.id
		WHERE ci.id = ? AND c.usuario_id = ?`,
		itemID, usuarioID)
	return err
}

func VaciarCarrito(db *sql.DB, usuarioID int) error {
	_, err := db.Exec(`
		DELETE ci FROM carrito_items ci
		JOIN carritos c ON ci.carrito_id = c.id
		WHERE c.usuario_id = ?`, usuarioID)
	return err
}
