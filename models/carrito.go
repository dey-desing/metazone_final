// Structs del carrito de compras

package models

type CarritoItem struct {
	ID         int
	CarritoID  int
	ProductoID int
	Cantidad   int
	Nombre     string
	Precio     float64
	Imagen     string
	Stock      int
}

func (ci *CarritoItem) Subtotal() float64 {
	return ci.Precio * float64(ci.Cantidad)
}

type ResumenCarrito struct {
	Items      []CarritoItem
	Subtotal   float64
	Envio      float64
	Total      float64
	TotalItems int
}

func (r *ResumenCarrito) CalcularTotales() {
	r.Subtotal = 0
	r.TotalItems = 0
	for _, item := range r.Items {
		r.Subtotal += item.Subtotal()
		r.TotalItems += item.Cantidad
	}
	if r.Subtotal >= 100 {
		r.Envio = 0
	} else {
		r.Envio = 9.99
	}
	r.Total = r.Subtotal + r.Envio
}

func (r *ResumenCarrito) EstaVacio() bool {
	return len(r.Items) == 0
}
