// Listado de productos, detalle de producto y búsqueda.

package handlers

import (
	"net/http"

	"metazone/services"
)

func (c *Ctx) Productos(w http.ResponseWriter, r *http.Request) {
	productos, err := services.ListarProductos(c.DB)
	if err != nil {
		http.Error(w, "Error cargando productos", http.StatusInternalServerError)
		return
	}
	type pageData struct {
		Productos interface{}
		Total     int
	}
	render(w, r, c, "productos.html", &TemplateData{
		Titulo: "Tienda — MetaZone",
		Datos:  pageData{Productos: productos, Total: len(productos)},
	})
}

func (c *Ctx) ProductoDetalle(w http.ResponseWriter, r *http.Request) {
	id := paramInt(r, "id")
	if id == 0 {
		http.NotFound(w, r)
		return
	}
	producto, err := services.ObtenerProducto(c.DB, id)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	render(w, r, c, "producto_detalle.html", &TemplateData{
		Titulo: producto.Nombre + " — MetaZone",
		Datos:  producto,
	})
}

func (c *Ctx) Buscar(w http.ResponseWriter, r *http.Request) {
	termino := r.URL.Query().Get("q")
	type pageData struct {
		Termino   string
		Productos interface{}
		Total     int
	}
	d := pageData{Termino: termino}
	if termino != "" {
		prods, _ := services.BuscarProductos(c.DB, termino)
		d.Productos = prods
		d.Total = len(prods)
	}
	render(w, r, c, "busqueda.html", &TemplateData{
		Titulo: "Búsqueda — MetaZone",
		Datos:  d,
	})
}
