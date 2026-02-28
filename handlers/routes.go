// Registra todas las rutas de la aplicación y conecta cada URL con su handler correspondiente.
// También define funciones helper para middleware de autenticación y autorización.

package handlers

import (
	"database/sql"
	"net/http"

	"metazone/middleware"

	"github.com/gorilla/mux"
	"github.com/gorilla/sessions"
)

// RegistrarRutas conecta cada URL con su handler.
func RegistrarRutas(r *mux.Router, db *sql.DB, store *sessions.CookieStore) {
	c := &Ctx{DB: db, Store: store}

	// ── Públicas ────────────────────────────────────────────
	r.HandleFunc("/",                           c.Home).Methods("GET")
	r.HandleFunc("/productos",                  c.Productos).Methods("GET")
	r.HandleFunc("/productos/{id:[0-9]+}",      c.ProductoDetalle).Methods("GET")
	r.HandleFunc("/buscar",                     c.Buscar).Methods("GET")

	// ── Autenticación ────────────────────────────────────────
	r.HandleFunc("/registro",  c.RegistroForm).Methods("GET")
	r.HandleFunc("/registro",  c.RegistroSubmit).Methods("POST")
	r.HandleFunc("/login",     c.LoginForm).Methods("GET")
	r.HandleFunc("/login",     c.LoginSubmit).Methods("POST")
	r.HandleFunc("/logout",    c.Logout).Methods("GET")

	// ── Protegidas (requieren login) ─────────────────────────
	r.HandleFunc("/carrito",                         auth(store, c.Carrito)).Methods("GET")
	r.HandleFunc("/carrito/agregar/{id:[0-9]+}",     auth(store, c.CarritoAgregar)).Methods("POST")
	r.HandleFunc("/carrito/actualizar/{id:[0-9]+}",  auth(store, c.CarritoActualizar)).Methods("POST")
	r.HandleFunc("/carrito/eliminar/{id:[0-9]+}",    auth(store, c.CarritoEliminar)).Methods("POST")
	r.HandleFunc("/pago",                            auth(store, c.CheckoutForm)).Methods("GET")
	r.HandleFunc("/pago",                            auth(store, c.CheckoutSubmit)).Methods("POST")
	r.HandleFunc("/pedidos",                         auth(store, c.Pedidos)).Methods("GET")
	r.HandleFunc("/pedidos/{id:[0-9]+}",             auth(store, c.PedidoDetalle)).Methods("GET")
	r.HandleFunc("/perfil",                          auth(store, c.Perfil)).Methods("GET")
	r.HandleFunc("/perfil",                          auth(store, c.PerfilUpdate)).Methods("POST")

	// ── Admin (requieren rol admin) ──────────────────────────
	r.HandleFunc("/admin",                                   admin(store, c.AdminDashboard)).Methods("GET")
	r.HandleFunc("/admin/productos",                         admin(store, c.AdminProductos)).Methods("GET")
	r.HandleFunc("/admin/productos/nuevo",                   admin(store, c.AdminProductoForm)).Methods("GET")
	r.HandleFunc("/admin/productos/nuevo",                   admin(store, c.AdminProductoCreate)).Methods("POST")
	r.HandleFunc("/admin/productos/{id:[0-9]+}/editar",      admin(store, c.AdminProductoEditForm)).Methods("GET")
	r.HandleFunc("/admin/productos/{id:[0-9]+}/editar",      admin(store, c.AdminProductoUpdate)).Methods("POST")
	r.HandleFunc("/admin/stock",                             admin(store, c.AdminStock)).Methods("GET")
	r.HandleFunc("/admin/stock/{id:[0-9]+}",                 admin(store, c.AdminStockUpdate)).Methods("POST")
	r.HandleFunc("/admin/pedidos",                           admin(store, c.AdminPedidos)).Methods("GET")
	r.HandleFunc("/admin/pedidos/{id:[0-9]+}/estado",        admin(store, c.AdminPedidoEstado)).Methods("POST")
	r.HandleFunc("/admin/usuarios",                          admin(store, c.AdminUsuarios)).Methods("GET")
}

// auth es un atajo para middleware.Auth
func auth(store *sessions.CookieStore, fn http.HandlerFunc) http.HandlerFunc {
	return middleware.Auth(store, fn)
}

// admin es un atajo para middleware.AdminOnly
func admin(store *sessions.CookieStore, fn http.HandlerFunc) http.HandlerFunc {
	return middleware.AdminOnly(store, fn)
}
