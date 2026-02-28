// Carrito de compras: Agregar productos, actualizar cantidades, eliminar items y ver resumen del carrito

package handlers

import (
	"net/http"
	"strconv"

	"metazone/middleware"
	"metazone/services"
)

func (c *Ctx) Carrito(w http.ResponseWriter, r *http.Request) {
	usuarioID := middleware.ObtenerUsuarioID(r)
	resumen, err := services.ObtenerCarrito(c.DB, usuarioID)
	if err != nil {
		http.Error(w, "Error cargando carrito", http.StatusInternalServerError)
		return
	}
	render(w, r, c, "carrito.html", &TemplateData{
		Titulo: "Mi carrito — MetaZone",
		Datos:  resumen,
	})
}

func (c *Ctx) CarritoAgregar(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	usuarioID  := middleware.ObtenerUsuarioID(r)
	productoID := paramInt(r, "id")
	cantidad   := 1
	if n, err := strconv.Atoi(r.FormValue("cantidad")); err == nil && n > 0 {
		cantidad = n
	}
	if err := services.AgregarAlCarrito(c.DB, usuarioID, productoID, cantidad); err != nil {
		http.Redirect(w, r, "/productos/"+itoa(productoID)+"?error=stock", http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/carrito", http.StatusSeeOther)
}

func (c *Ctx) CarritoActualizar(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	usuarioID := middleware.ObtenerUsuarioID(r)
	itemID    := paramInt(r, "id")
	cantidad, _ := strconv.Atoi(r.FormValue("cantidad"))
	services.ActualizarCantidad(c.DB, usuarioID, itemID, cantidad)
	http.Redirect(w, r, "/carrito", http.StatusSeeOther)
}

func (c *Ctx) CarritoEliminar(w http.ResponseWriter, r *http.Request) {
	usuarioID := middleware.ObtenerUsuarioID(r)
	itemID    := paramInt(r, "id")
	services.EliminarDelCarrito(c.DB, usuarioID, itemID)
	http.Redirect(w, r, "/carrito", http.StatusSeeOther)
}
