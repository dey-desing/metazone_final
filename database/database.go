// Conexión MySQL y creación de tablas para MetaZone automáticamente al iniciar el servidor. 
// También inserta datos de ejemplo si las tablas están vacías.

package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/go-sql-driver/mysql"
)

// Conectar abre la conexión con MySQL en Laragon.
func Conectar() (*sql.DB, error) {
	host     := getEnv("DB_HOST", "localhost")
	puerto   := getEnv("DB_PORT", "3306")
	usuario  := getEnv("DB_USER", "root")
	password := getEnv("DB_PASSWORD", "")
	nombre   := getEnv("DB_NAME", "metazone")

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true&charset=utf8mb4&loc=Local",
		usuario, password, host, puerto, nombre)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("error configurando conexión: %w", err)
	}
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("no se pudo conectar a MySQL (%s:%s/%s): %w", host, puerto, nombre, err)
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	log.Printf("Conectado a la base de datos: %s", nombre)
	return db, nil
}

// Migrate crea las tablas si no existen.
func Migrate(db *sql.DB) error {
	sentencias := []string{
		`CREATE TABLE IF NOT EXISTS usuarios (
			id        INT AUTO_INCREMENT PRIMARY KEY,
			nombre    VARCHAR(100) NOT NULL,
			apellido  VARCHAR(100) NOT NULL,
			email     VARCHAR(200) NOT NULL UNIQUE,
			password  VARCHAR(255) NOT NULL,
			rol       ENUM('cliente','admin') DEFAULT 'cliente',
			activo    BOOLEAN DEFAULT TRUE,
			creado_en TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

		`CREATE TABLE IF NOT EXISTS categorias (
			id     INT AUTO_INCREMENT PRIMARY KEY,
			nombre VARCHAR(100) NOT NULL,
			slug   VARCHAR(100) NOT NULL UNIQUE
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

		`CREATE TABLE IF NOT EXISTS productos (
			id           INT AUTO_INCREMENT PRIMARY KEY,
			nombre       VARCHAR(200) NOT NULL,
			descripcion  TEXT,
			precio       DECIMAL(10,2) NOT NULL,
			stock        INT DEFAULT 0,
			imagen       VARCHAR(500),
			categoria_id INT,
			activo       BOOLEAN DEFAULT TRUE,
			creado_en    TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (categoria_id) REFERENCES categorias(id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

		`CREATE TABLE IF NOT EXISTS carritos (
			id         INT AUTO_INCREMENT PRIMARY KEY,
			usuario_id INT NOT NULL UNIQUE,
			creado_en  TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (usuario_id) REFERENCES usuarios(id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

		`CREATE TABLE IF NOT EXISTS carrito_items (
			id          INT AUTO_INCREMENT PRIMARY KEY,
			carrito_id  INT NOT NULL,
			producto_id INT NOT NULL,
			cantidad    INT DEFAULT 1,
			UNIQUE KEY uk_carrito_producto (carrito_id, producto_id),
			FOREIGN KEY (carrito_id)  REFERENCES carritos(id),
			FOREIGN KEY (producto_id) REFERENCES productos(id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

		`CREATE TABLE IF NOT EXISTS pedidos (
			id          INT AUTO_INCREMENT PRIMARY KEY,
			usuario_id  INT NOT NULL,
			total       DECIMAL(10,2) NOT NULL,
			metodo_pago VARCHAR(50),
			estado      ENUM('pendiente','procesando','enviado','entregado','cancelado') DEFAULT 'pendiente',
			direccion   TEXT,
			notas       TEXT,
			creado_en   TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (usuario_id) REFERENCES usuarios(id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,

		`CREATE TABLE IF NOT EXISTS pedido_items (
			id              INT AUTO_INCREMENT PRIMARY KEY,
			pedido_id       INT NOT NULL,
			producto_id     INT NOT NULL,
			cantidad        INT NOT NULL,
			precio_unitario DECIMAL(10,2) NOT NULL,
			FOREIGN KEY (pedido_id)   REFERENCES pedidos(id),
			FOREIGN KEY (producto_id) REFERENCES productos(id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`,
	}

	for _, s := range sentencias {
		if _, err := db.Exec(s); err != nil {
			return fmt.Errorf("error en migración: %w", err)
		}
	}
	log.Println("Tablas listas")
	return Seed(db)
}

// Seed inserta datos de ejemplo si las tablas están vacías.
func Seed(db *sql.DB) error {
	var count int
	db.QueryRow("SELECT COUNT(*) FROM categorias").Scan(&count)
	if count > 0 {
		return nil
	}

	cats := []struct{ nombre, slug string }{
		{"Electrónica", "electronica"},
		{"Ropa", "ropa"},
		{"Hogar", "hogar"},
		{"Deportes", "deportes"},
		{"Accesorios", "accesorios"},
	}
	for _, c := range cats {
		db.Exec("INSERT INTO categorias (nombre, slug) VALUES (?, ?)", c.nombre, c.slug)
	}

	prods := []struct {
		nombre, descripcion, imagen string
		precio                      float64
		stock, catID                int
	}{
		{"Laptop UltraSlim X1", "Procesador i7, 16GB RAM, SSD 512GB", "https://images.unsplash.com/photo-1496181133206-80ce9b88a853?w=400", 1299.99, 10, 1},
		{"Audífonos Pro 3000", "Cancelación de ruido activa, inalámbricos", "https://images.unsplash.com/photo-1505740420928-5e560c06d30e?w=400", 89.99, 25, 1},
		{"Camiseta Dry-Fit", "Secado rápido, disponible en 5 colores", "https://images.unsplash.com/photo-1521572163474-6864f9cf17ab?w=400", 24.99, 50, 2},
		{"Zapatillas Running Z5", "Amortiguación avanzada para correr", "https://images.unsplash.com/photo-1542291026-7eec264c27ff?w=400", 79.99, 15, 4},
		{"Smart Watch Fit Pro", "Monitor cardíaco y GPS integrado", "https://images.unsplash.com/photo-1523275335684-37898b6baf30?w=400", 199.99, 8, 5},
	}
	for _, p := range prods {
		db.Exec("INSERT INTO productos (nombre, descripcion, precio, stock, imagen, categoria_id) VALUES (?, ?, ?, ?, ?, ?)",
			p.nombre, p.descripcion, p.precio, p.stock, p.imagen, p.catID)
	}

	log.Println("Datos de ejemplo cargados (5 categorías, 5 productos)")
	return nil
}

func getEnv(clave, defecto string) string {
	if v := os.Getenv(clave); v != "" {
		return v
	}
	return defecto
}
