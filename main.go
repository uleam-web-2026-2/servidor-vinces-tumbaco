package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"strconv"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/go-chi/httprate"
	"github.com/uleam-web-2026-2/KEMA/internal/analitica"
	"github.com/uleam-web-2026-2/KEMA/internal/avisos"
	"github.com/uleam-web-2026-2/KEMA/internal/config"
	"github.com/uleam-web-2026-2/KEMA/internal/graphqlapi"
	"github.com/uleam-web-2026-2/KEMA/internal/ia"
	"github.com/uleam-web-2026-2/KEMA/internal/intercambios"
	"github.com/uleam-web-2026-2/KEMA/internal/repository"
	"github.com/uleam-web-2026-2/KEMA/internal/services"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func validarBaseDatos(databaseURL string) error {
	u, err := url.Parse(databaseURL)
	if err != nil {
		return fmt.Errorf("la dirección de PostgreSQL no es válida")
	}

	host := u.Hostname()
	puerto := u.Port()

	conexionLocal := (host == "localhost" || host == "127.0.0.1") && puerto == "5434"
	conexionDocker := host == "db" && (puerto == "" || puerto == "5432")
	sslMode := u.Query().Get("sslmode")
	conexionTLSNube := host != "" && (sslMode == "require" || sslMode == "verify-ca" || sslMode == "verify-full")

	if !conexionLocal && !conexionDocker && !conexionTLSNube {
		return fmt.Errorf(
			"conexión no permitida: host=%q, puerto=%q, sslmode=%q",
			host,
			puerto,
			sslMode,
		)
	}

	if conexionLocal && u.Path != "/intercambio_prueba" {
		return fmt.Errorf("por seguridad, en local se requiere la base de datos intercambio_prueba")
	}

	return nil
}

func porIP(r *http.Request) (string, error) {
	ip := middleware.GetClientIP(r.Context())
	return httprate.CanonicalizeIP(ip), nil
}

func ipDelCliente(cabecera string) func(http.Handler) http.Handler {
	if cabecera == "" {
		return middleware.ClientIPFromRemoteAddr
	}
	return middleware.ClientIPFromHeader(cabecera)
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	cfg, err := config.Cargar()
	if err != nil {
		slog.Error("error de configuración", "error", err)
		os.Exit(1)
	}

	if err := validarBaseDatos(cfg.DatabaseURL); err != nil {
		slog.Error("conexión bloqueada", "error", err)
		os.Exit(1)
	}

	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{})
	if err != nil {
		slog.Error("error al conectar con PostgreSQL", "error", err)
		os.Exit(1)
	}

	slog.Info("conexión con PostgreSQL correcta")
	handlerAnalitica := &analitica.Handler{DB: db}
	http.HandleFunc("/analitica/eventos", handlerAnalitica.Registrar)

	// Las tablas deben existir previamente.
	// Las migraciones se ejecutan mediante cmd/migrate.

	if err := intercambios.Sembrar(db); err != nil {
		slog.Error("error al insertar datos iniciales", "error", err)
		os.Exit(1)
	}

	intercambios.ConfigurarLoginDB(db)

	http.HandleFunc("/mis-libros", rutasMisLibros(db))
	http.HandleFunc("/mis-libros/", rutasMisLibros(db))

	sqlDB, err := db.DB()
	if err != nil {
		slog.Error("error al obtener sql.DB", "error", err)
		os.Exit(1)
	}

	repositorio := repository.NuevoIntercambiosRepository(db, sqlDB)

	administradorAvisos := avisos.Nuevo()

	servicio := services.NuevoIntercambiosService(repositorio, administradorAvisos)
	servicio.NotificadorCreacion = &notificadorCreacionRol{
		hub: administradorAvisos,
		rol: "administrador",
	}

	handler := &intercambios.Handler{
		Servicio: servicio,
	}

	graphqlHandler, err := graphqlapi.NuevoHandler(db)
	if err != nil {
		slog.Error("error al inicializar GraphQL", "error", err)
		os.Exit(1)
	}

	servicioIA := ia.NuevoServicioIA()

	http.HandleFunc("/ws", administradorAvisos.Conectar)
	http.Handle("/graphql", graphqlHandler)
	http.Handle("/ia/consultar", servicioIA.Handler())

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"mensaje":"Servidor de intercambio de libros funcionando"}`)
	})

	http.HandleFunc("/salud", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"estado":"ok"}`)
	})

	loginLimitado := httprate.LimitBy(
		5,
		60_000_000_000,
		porIP,
	)(http.HandlerFunc(intercambios.Login))

	http.Handle("/login", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			intercambios.Login(w, r)
			return
		}

		loginLimitado.ServeHTTP(w, r)
	}))

	// Registro de nuevos usuarios
	http.HandleFunc("/registro", intercambios.RegistrarUsuario)

	rutasIntercambios := intercambios.RutasProtegidas(handler)

	http.HandleFunc("/intercambios", rutasIntercambios)
	http.HandleFunc("/intercambios/", rutasIntercambios)

	manejadorCORS := cors.Handler(cors.Options{
		AllowedOrigins: cfg.OrigenesPermitidos,
		AllowedMethods: []string{
			"GET",
			"POST",
			"PUT",
			"PATCH",
			"DELETE",
		},
		AllowedHeaders: []string{
			"Authorization",
			"Content-Type",
		},
		MaxAge: 300,
	})

	servidor := &http.Server{
		Addr:         ":" + cfg.Puerto,
		ReadTimeout:  cfg.TiempoEspera,
		WriteTimeout: cfg.TiempoEspera,
		Handler: manejadorCORS(
			ipDelCliente(cfg.CabeceraIP)(
				middleware.Logger(http.DefaultServeMux),
			),
		),
	}

	slog.Info("servidor iniciado", "puerto", cfg.Puerto)

	if err := servidor.ListenAndServe(); err != nil {
		slog.Error("error al iniciar el servidor", "error", err)
		os.Exit(1)
	}
}

type notificadorCreacionRol struct {
	hub *avisos.Avisos
	rol string
}

func (n *notificadorCreacionRol) NotificarCreacion(intercambio *intercambios.Intercambio, creadorID uint) {
	if n == nil || n.hub == nil || intercambio == nil {
		return
	}

	n.hub.EnviarPorRol(
		n.rol,
		avisos.Aviso{
			ID:     intercambio.ID,
			Estado: intercambio.Estado,
			Evento: "intercambio_creado",
		},
		strconv.FormatUint(uint64(creadorID), 10),
	)
}
