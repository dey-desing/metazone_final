//PedidoHandler: Maneja el proceso de checkout, creación de pedidos, 
// listado de pedidos del usuario y detalles de cada pedido.

package handlers

import (
	"net/http"

	"metazone/middleware"
	"metazone/models"
	"metazone/services"
)

func (c *Ctx) CheckoutForm(w http.ResponseWriter, r *http.Request) {
	usuarioID := middleware.ObtenerUsuarioID(r)
	resumen, err := services.ObtenerCarrito(c.DB, usuarioID)
	if err != nil || resumen.EstaVacio() {
		http.Redirect(w, r, "/carrito", http.StatusSeeOther)
		return
	}
	render(w, r, c, "checkout.html", &TemplateData{
		Titulo: "Finalizar compra — MetaZone",
		Datos:  resumen,
	})
}

func (c *Ctx) CheckoutSubmit(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	usuarioID := middleware.ObtenerUsuarioID(r)

	input := models.CheckoutInput{
		Direccion:  r.FormValue("direccion"),
		MetodoPago: r.FormValue("metodo_pago"),
		Notas:      r.FormValue("notas"),
	}
	if errores := input.Validar(); len(errores) > 0 {
		resumen, _ := services.ObtenerCarrito(c.DB, usuarioID)
		render(w, r, c, "checkout.html", &TemplateData{
			Titulo: "Finalizar compra",
			Error:  errores[0],
			Datos:  resumen,
		})
		return
	}

	pedido, err := services.CrearPedido(c.DB, usuarioID, input)
	if err != nil {
		resumen, _ := services.ObtenerCarrito(c.DB, usuarioID)
		render(w, r, c, "checkout.html", &TemplateData{
			Titulo: "Finalizar compra",
			Error:  "Error procesando el pedido: " + err.Error(),
			Datos:  resumen,
		})
		return
	}
	http.Redirect(w, r, "/pedidos/"+itoa(pedido.ID), http.StatusSeeOther)
}

func (c *Ctx) Pedidos(w http.ResponseWriter, r *http.Request) {
	usuarioID := middleware.ObtenerUsuarioID(r)
	pedidos, err := services.ListarPedidosUsuario(c.DB, usuarioID)
	if err != nil {
		http.Error(w, "Error cargando pedidos", http.StatusInternalServerError)
		return
	}
	render(w, r, c, "pedidos.html", &TemplateData{
		Titulo: "Mis pedidos — MetaZone",
		Datos:  pedidos,
	})
}

func (c *Ctx) PedidoDetalle(w http.ResponseWriter, r *http.Request) {
	usuarioID := middleware.ObtenerUsuarioID(r)
	pedidoID  := paramInt(r, "id")

	pedido, err := services.ObtenerPedido(c.DB, pedidoID, usuarioID)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	render(w, r, c, "pedido_detalle.html", &TemplateData{
		Titulo: "Pedido #" + itoa(pedido.ID) + " — MetaZone",
		Datos:  pedido,
	})
}
