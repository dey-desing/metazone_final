//  Structs de Pedido

package models

import "time"

type Pedido struct {
	ID            int
	UsuarioID     int
	Total         float64
	MetodoPago    string
	Estado        string
	Direccion     string
	Notas         string
	CreadoEn      time.Time
	UsuarioNombre string
	Items         []PedidoItem
}

type PedidoItem struct {
	ID             int
	PedidoID       int
	ProductoID     int
	Cantidad       int
	PrecioUnitario float64
	ProductoNombre string
	ProductoImagen string
}

func (pi *PedidoItem) Subtotal() float64 {
	return pi.PrecioUnitario * float64(pi.Cantidad)
}

func (p *Pedido) ColorEstado() string {
	switch p.Estado {
	case "pendiente":
		return "tag-pendiente"
	case "procesando":
		return "tag-procesando"
	case "enviado":
		return "tag-enviado"
	case "entregado":
		return "tag-entregado"
	case "cancelado":
		return "tag-cancelado"
	default:
		return "tag-pendiente"
	}
}

// CheckoutInput — datos del formulario de pago
type CheckoutInput struct {
	Direccion  string
	MetodoPago string
	Notas      string
}

func (c *CheckoutInput) Validar() []string {
	var errores []string
	if c.Direccion == "" {
		errores = append(errores, "La dirección de envío es obligatoria")
	}
	if c.MetodoPago == "" {
		errores = append(errores, "Selecciona un método de pago")
	}
	return errores
}
