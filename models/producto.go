// Struct Producto y Categoria

package models

import "time"

type Producto struct {
	ID          int
	Nombre      string
	Descripcion string
	Precio      float64
	Stock       int
	Imagen      string
	CategoriaID int
	Categoria   string
	Activo      bool
	CreadoEn    time.Time
}

func (p *Producto) TieneStock() bool {
	return p.Stock > 0
}

func (p *Producto) EstadoStock() string {
	switch {
	case p.Stock == 0:
		return "agotado"
	case p.Stock < 5:
		return "bajo"
	default:
		return "disponible"
	}
}

type Categoria struct {
	ID     int
	Nombre string
	Slug   string
}

// ProductoInput — datos del formulario de producto
type ProductoInput struct {
	Nombre      string
	Descripcion string
	Precio      float64
	Stock       int
	Imagen      string
	CategoriaID int
}

func (p *ProductoInput) Validar() []string {
	var errores []string
	if p.Nombre == "" {
		errores = append(errores, "El nombre del producto es obligatorio")
	}
	if p.Precio <= 0 {
		errores = append(errores, "El precio debe ser mayor a 0")
	}
	return errores
}
