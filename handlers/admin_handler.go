//Panel de administración con KPIs, gestión de productos, stock, pedidos y usuarios. 
// Solo accesible para admins.

package handlers

import (
	"net/http"
	"strconv"

	"metazone/models"
	"metazone/services"
)

func (c *Ctx) AdminDashboard(w http.ResponseWriter, r *http.Request) {
	type kpis struct {
		TotalUsuarios  int
		TotalProductos int
		TotalPedidos   int
		TotalVentas    float64
	}
	var d kpis
	c.DB.QueryRow("SELECT COUNT(*) FROM usuarios").Scan(&d.TotalUsuarios)
	c.DB.QueryRow("SELECT COUNT(*) FROM productos WHERE activo = TRUE").Scan(&d.TotalProductos)
	c.DB.QueryRow("SELECT COUNT(*) FROM pedidos").Scan(&d.TotalPedidos)
	c.DB.QueryRow("SELECT COALESCE(SUM(total),0) FROM pedidos WHERE estado != 'cancelado'").Scan(&d.TotalVentas)

	render(w, r, c, "admin/dashboard.html", &TemplateData{
		Titulo: "Dashboard — Admin MetaZone",
		Datos:  d,
	})
}

func (c *Ctx) AdminProductos(w http.ResponseWriter, r *http.Request) {
	productos, _ := services.ListarProductosAdmin(c.DB)
	render(w, r, c, "admin/productos.html", &TemplateData{
		Titulo: "Gestión de Productos",
		Datos:  productos,
	})
}

func (c *Ctx) AdminProductoForm(w http.ResponseWriter, r *http.Request) {
	categorias, _ := services.ListarCategorias(c.DB)
	render(w, r, c, "admin/producto_form.html", &TemplateData{
		Titulo: "Nuevo Producto",
		Datos:  categorias,
	})
}

func (c *Ctx) AdminProductoCreate(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	precio, _      := strconv.ParseFloat(r.FormValue("precio"), 64)
	stock, _       := strconv.Atoi(r.FormValue("stock"))
	categoriaID, _ := strconv.Atoi(r.FormValue("categoria_id"))

	input := models.ProductoInput{
		Nombre:      r.FormValue("nombre"),
		Descripcion: r.FormValue("descripcion"),
		Precio:      precio,
		Stock:       stock,
		Imagen:      r.FormValue("imagen"),
		CategoriaID: categoriaID,
	}
	if errores := input.Validar(); len(errores) > 0 {
		categorias, _ := services.ListarCategorias(c.DB)
		render(w, r, c, "admin/producto_form.html", &TemplateData{
			Titulo: "Nuevo Producto",
			Error:  errores[0],
			Datos:  categorias,
		})
		return
	}
	services.CrearProducto(c.DB, input)
	http.Redirect(w, r, "/admin/productos", http.StatusSeeOther)
}

func (c *Ctx) AdminProductoEditForm(w http.ResponseWriter, r *http.Request) {
	id := paramInt(r, "id")
	producto, err := services.ObtenerProducto(c.DB, id)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	categorias, _ := services.ListarCategorias(c.DB)
	type editData struct {
		Producto   interface{}
		Categorias interface{}
	}
	render(w, r, c, "admin/producto_form.html", &TemplateData{
		Titulo: "Editar Producto",
		Datos:  editData{Producto: producto, Categorias: categorias},
	})
}

func (c *Ctx) AdminProductoUpdate(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	id            := paramInt(r, "id")
	precio, _      := strconv.ParseFloat(r.FormValue("precio"), 64)
	stock, _       := strconv.Atoi(r.FormValue("stock"))
	categoriaID, _ := strconv.Atoi(r.FormValue("categoria_id"))

	input := models.ProductoInput{
		Nombre:      r.FormValue("nombre"),
		Descripcion: r.FormValue("descripcion"),
		Precio:      precio,
		Stock:       stock,
		Imagen:      r.FormValue("imagen"),
		CategoriaID: categoriaID,
	}
	services.ActualizarProducto(c.DB, id, input)
	http.Redirect(w, r, "/admin/productos", http.StatusSeeOther)
}

func (c *Ctx) AdminStock(w http.ResponseWriter, r *http.Request) {
	productos, _ := services.ListarProductosAdmin(c.DB)
	render(w, r, c, "admin/stock.html", &TemplateData{
		Titulo: "Control de Stock",
		Datos:  productos,
	})
}

func (c *Ctx) AdminStockUpdate(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	id         := paramInt(r, "id")
	nuevoStock, _ := strconv.Atoi(r.FormValue("stock"))
	services.ActualizarStock(c.DB, id, nuevoStock)
	http.Redirect(w, r, "/admin/stock", http.StatusSeeOther)
}

func (c *Ctx) AdminPedidos(w http.ResponseWriter, r *http.Request) {
	pedidos, _ := services.ListarTodosPedidos(c.DB)
	render(w, r, c, "admin/pedidos.html", &TemplateData{
		Titulo: "Gestión de Pedidos",
		Datos:  pedidos,
	})
}

func (c *Ctx) AdminPedidoEstado(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	id     := paramInt(r, "id")
	estado := r.FormValue("estado")
	services.ActualizarEstadoPedido(c.DB, id, estado)
	http.Redirect(w, r, "/admin/pedidos", http.StatusSeeOther)
}

func (c *Ctx) AdminUsuarios(w http.ResponseWriter, r *http.Request) {
	usuarios, _ := services.ListarUsuarios(c.DB)
	render(w, r, c, "admin/usuarios.html", &TemplateData{
		Titulo: "Gestión de Usuarios",
		Datos:  usuarios,
	})
}
