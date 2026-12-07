package main

import (
	"fmt"
	"log"
	"net/url"
	"os"

	"github.com/uleam-web-2026-2/KEMA/internal/analitica"
	"github.com/uleam-web-2026-2/KEMA/internal/intercambios"
	"github.com/uleam-web-2026-2/KEMA/internal/pagos"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func validarConexion(databaseURL string) error {
	u, err := url.Parse(databaseURL)
	if err != nil {
		return fmt.Errorf("la URL de PostgreSQL no es válida")
	}

	if u.Scheme != "postgres" && u.Scheme != "postgresql" {
		return fmt.Errorf("el esquema debe ser postgres o postgresql")
	}

	if u.Hostname() == "" {
		return fmt.Errorf("falta el host de PostgreSQL")
	}

	sslMode := u.Query().Get("sslmode")
	if sslMode != "require" &&
		sslMode != "verify-ca" &&
		sslMode != "verify-full" {
		return fmt.Errorf("se requiere una conexión PostgreSQL con TLS")
	}

	return nil
}

func main() {
	databaseURL := os.Getenv("MIGRATION_DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("falta la variable MIGRATION_DATABASE_URL")
	}

	if err := validarConexion(databaseURL); err != nil {
		log.Fatalf("conexión bloqueada: %v", err)
	}

	db, err := gorm.Open(postgres.Open(databaseURL), &gorm.Config{})
	if err != nil {
		log.Fatalf("error al conectar con PostgreSQL: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("error al obtener la conexión: %v", err)
	}
	defer sqlDB.Close()

	if err := sqlDB.Ping(); err != nil {
		log.Fatalf("error al verificar la conexión: %v", err)
	}

	log.Println("Conexión con PostgreSQL correcta")

	err = db.AutoMigrate(
		&analitica.EventoEmbudo{},

		&intercambios.Usuario{},
		&intercambios.Libro{},
		&intercambios.Autor{},
		&intercambios.Categoria{},
		&intercambios.LibroAutor{},
		&intercambios.LibroCategoria{},
		&intercambios.EjemplarLibro{},
		&intercambios.SolicitudIntercambio{},
		&intercambios.Intercambio{},
		&intercambios.DetalleIntercambio{},
		&intercambios.Entrega{},
		&intercambios.Resena{},

		// Modelos de pagos del Hito 3.
		&pagos.SolicitudPago{},
		&pagos.MensajePago{},
	)

	if err != nil {
		log.Fatalf("error al ejecutar las migraciones: %v", err)
	}

	log.Println("Migraciones completadas correctamente")
}
