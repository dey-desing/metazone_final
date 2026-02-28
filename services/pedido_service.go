// Funcionamiento del proceso de pedido: 
// creación de pedidos, listado de pedidos del usuario, detalles de cada pedido, listado de todos los pedidos (admin) y actualización del estado del pedido (admin).

package services

import (
	"database/sql"
	"errors"
	"fmt"

	"metazone/models"
)

func CrearPedido(db *sql.DB, usuarioID int, input models.CheckoutInput) (*models.Pedido, error) {
	resumen, err := ObtenerCarrito(db, usuarioID)
	if err != nil {
		return nil, err
	}
	if resumen.EstaVacio() {
		return nil, errors.New("el carrito está vacío")
	}

	// Iniciar transacción SQL
	tx, err := db.Begin()
	if err != nil {
		return nil, fmt.Errorf("error iniciando transacción: %w", err)
	}
	defer tx.Rollback() // Si falla algo antes del Commit, deshace todo

	// Verificar stock de cada producto
	for _, item := range resumen.Items {
		var stockActual int
		if err := tx.QueryRow("SELECT stock FROM productos WHERE id = ? FOR UPDATE", item.ProductoID).Scan(&stockActual); err != nil {
			return nil, fmt.Errorf("error verificando stock de %s: %w", item.Nombre, err)
		}
		if stockActual < item.Cantidad {
			return nil, fmt.Errorf("stock insuficiente para %s (disponible: %d)", item.Nombre, stockActual)
		}
	}

	// Crear el pedido
	result, err := tx.Exec(
		"INSERT INTO pedidos (usuario_id, total, metodo_pago, estado, direccion, notas) VALUES (?, ?, ?, 'pendiente', ?, ?)",
		usuarioID, resumen.Total, input.MetodoPago, input.Direccion, input.Notas,
	)
	if err != nil {
		return nil, fmt.Errorf("error creando pedido: %w", err)
	}
	pedidoID, _ := result.LastInsertId()

	// Insertar items con precio snapshot
	for _, item := range resumen.Items {
		if _, err := tx.Exec(
			"INSERT INTO pedido_items (pedido_id, producto_id, cantidad, precio_unitario) VALUES (?, ?, ?, ?)",
			pedidoID, item.ProductoID, item.Cantidad, item.Precio,
		); err != nil {
			return nil, fmt.Errorf("error guardando item: %w", err)
		}
	}

	// Reducir stock
	for _, item := range resumen.Items {
		if _, err := tx.Exec(
			"UPDATE productos SET stock = stock - ? WHERE id = ?",
			item.Cantidad, item.ProductoID,
		); err != nil {
			return nil, fmt.Errorf("error actualizando stock: %w", err)
		}
	}

	// Vaciar carrito
	tx.Exec(`DELETE ci FROM carrito_items ci JOIN carritos c ON ci.carrito_id = c.id WHERE c.usuario_id = ?`, usuarioID)

	// Confirmar transacción
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("error confirmando pedido: %w", err)
	}

	return &models.Pedido{
		ID:        int(pedidoID),
		UsuarioID: usuarioID,
		Total:     resumen.Total,
		Estado:    "pendiente",
	}, nil
}

func ListarPedidosUsuario(db *sql.DB, usuarioID int) ([]models.Pedido, error) {
	rows, err := db.Query(
		"SELECT id, total, metodo_pago, estado, COALESCE(direccion,''), creado_en FROM pedidos WHERE usuario_id = ? ORDER BY creado_en DESC",
		usuarioID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var lista []models.Pedido
	for rows.Next() {
		var p models.Pedido
		rows.Scan(&p.ID, &p.Total, &p.MetodoPago, &p.Estado, &p.Direccion, &p.CreadoEn)
		lista = append(lista, p)
	}
	return lista, nil
}

func ObtenerPedido(db *sql.DB, pedidoID, usuarioID int) (*models.Pedido, error) {
	pedido := &models.Pedido{}
	err := db.QueryRow(
		"SELECT id, usuario_id, total, metodo_pago, estado, COALESCE(direccion,''), COALESCE(notas,''), creado_en FROM pedidos WHERE id = ? AND usuario_id = ?",
		pedidoID, usuarioID,
	).Scan(&pedido.ID, &pedido.UsuarioID, &pedido.Total, &pedido.MetodoPago, &pedido.Estado, &pedido.Direccion, &pedido.Notas, &pedido.CreadoEn)

	if err == sql.ErrNoRows {
		return nil, errors.New("pedido no encontrado")
	}
	if err != nil {
		return nil, err
	}

	rows, err := db.Query(`
		SELECT pi.id, pi.pedido_id, pi.producto_id, pi.cantidad, pi.precio_unitario,
		       p.nombre, COALESCE(p.imagen,'')
		FROM pedido_items pi
		JOIN productos p ON pi.producto_id = p.id
		WHERE pi.pedido_id = ?`, pedidoID)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var item models.PedidoItem
			rows.Scan(&item.ID, &item.PedidoID, &item.ProductoID, &item.Cantidad,
				&item.PrecioUnitario, &item.ProductoNombre, &item.ProductoImagen)
			pedido.Items = append(pedido.Items, item)
		}
	}
	return pedido, nil
}

func ListarTodosPedidos(db *sql.DB) ([]models.Pedido, error) {
	rows, err := db.Query(`
		SELECT p.id, p.total, p.metodo_pago, p.estado, p.creado_en,
		       CONCAT(u.nombre,' ',u.apellido)
		FROM pedidos p
		JOIN usuarios u ON p.usuario_id = u.id
		ORDER BY p.creado_en DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var lista []models.Pedido
	for rows.Next() {
		var p models.Pedido
		rows.Scan(&p.ID, &p.Total, &p.MetodoPago, &p.Estado, &p.CreadoEn, &p.UsuarioNombre)
		lista = append(lista, p)
	}
	return lista, nil
}

func ActualizarEstadoPedido(db *sql.DB, pedidoID int, estado string) error {
	validos := map[string]bool{"pendiente": true, "procesando": true, "enviado": true, "entregado": true, "cancelado": true}
	if !validos[estado] {
		return errors.New("estado no válido")
	}
	_, err := db.Exec("UPDATE pedidos SET estado = ? WHERE id = ?", estado, pedidoID)
	return err
}
