package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

type SolicitudPago struct {
	ClaveIdempotencia string `json:"clave_idempotencia"`
	Referencia        string `json:"referencia"`
	UsuarioID         int64  `json:"usuario_id"`
	MontoCentavos     int64  `json:"monto_centavos"`
	Cupon             string `json:"cupon"`
	Tarjeta           string `json:"tarjeta"`
}

type RegistroPago struct {
	ClaveIdempotencia string     `json:"clave_idempotencia"`
	Referencia        string     `json:"referencia"`
	UsuarioID         int64      `json:"usuario_id"`
	MontoOriginal     int64      `json:"monto_original_centavos"`
	DescuentoCentavos int64      `json:"descuento_centavos"`
	MontoFinal        int64      `json:"monto_final_centavos"`
	Estado            string     `json:"estado"`
	Motivo            string     `json:"motivo"`
	ProcesadoEn       *time.Time `json:"procesado_en,omitempty"`
	CobrosEjecutados  int        `json:"cobros_ejecutados"`
}

type ProcesadorPagos struct {
	db       *sql.DB
	mu       sync.Mutex
	pagos    map[string]RegistroPago
	pendings []SolicitudPago
}

func NuevoProcesadorPagos(bd ...*sql.DB) *ProcesadorPagos {
	p := &ProcesadorPagos{
		pagos: make(map[string]RegistroPago),
	}
	if len(bd) > 0 {
		p.db = bd[0]
	}
	return p
}

func normalizarTarjeta(raw string) string {
	var b strings.Builder
	for _, r := range raw {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func calcularDescuento(monto int64, cupon string) int64 {
	codigo := strings.ToUpper(strings.TrimSpace(cupon))
	switch codigo {
	case "KEMA10", "LIBRO10":
		return monto / 10
	case "KEMA20":
		return monto / 5
	default:
		return 0
	}
}

// procesarInterno se conserva para las pruebas unitarias en memoria.
// El servicio real utiliza PostgreSQL.
func (p *ProcesadorPagos) procesarInterno(sol SolicitudPago) RegistroPago {
	descuento := calcularDescuento(sol.MontoCentavos, sol.Cupon)
	final := sol.MontoCentavos - descuento

	estado := "aprobado"
	motivo := "tarjeta de prueba aprobada"
	cobros := 1

	switch normalizarTarjeta(sol.Tarjeta) {
	case "4000000000000002":
		estado = "rechazado"
		motivo = "tarjeta de prueba rechazada"
		final = 0
		cobros = 0
	case "":
		estado = "rechazado"
		motivo = "tarjeta invalida"
		final = 0
		cobros = 0
	}

	ahora := time.Now().UTC()
	return RegistroPago{
		ClaveIdempotencia: sol.ClaveIdempotencia,
		Referencia:        sol.Referencia,
		UsuarioID:         sol.UsuarioID,
		MontoOriginal:     sol.MontoCentavos,
		DescuentoCentavos: descuento,
		MontoFinal:        final,
		Estado:            estado,
		Motivo:            motivo,
		ProcesadoEn:       &ahora,
		CobrosEjecutados:  cobros,
	}
}

func (p *ProcesadorPagos) Encolar(sol SolicitudPago) (RegistroPago, bool, error) {
	if strings.TrimSpace(sol.ClaveIdempotencia) == "" {
		return RegistroPago{}, false, fmt.Errorf("clave_idempotencia es obligatoria")
	}
	if strings.TrimSpace(sol.Referencia) == "" {
		return RegistroPago{}, false, fmt.Errorf("referencia es obligatoria")
	}
	if sol.UsuarioID <= 0 {
		return RegistroPago{}, false, fmt.Errorf("usuario_id debe ser mayor que cero")
	}
	if sol.MontoCentavos <= 0 {
		return RegistroPago{}, false, fmt.Errorf("monto_centavos debe ser mayor que cero")
	}
	if normalizarTarjeta(sol.Tarjeta) == "" {
		return RegistroPago{}, false, fmt.Errorf("tarjeta de prueba invalida")
	}

	// Compatibilidad con las pruebas unitarias existentes.
	if p.db == nil {
		p.mu.Lock()
		defer p.mu.Unlock()

		if existente, ok := p.pagos[sol.ClaveIdempotencia]; ok {
			return existente, false, nil
		}

		p.pendings = append(p.pendings, sol)
		reg := p.procesarInterno(sol)
		p.pagos[sol.ClaveIdempotencia] = reg
		return reg, true, nil
	}

	rechazo := normalizarTarjeta(sol.Tarjeta) == "4000000000000002"

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	resultado, err := p.db.ExecContext(ctx, `
		INSERT INTO cola_pagos (
			clave_idempotencia,
			referencia,
			usuario_id,
			monto_original_centavos,
			cupon,
			simular_rechazo,
			estado
		)
		VALUES ($1, $2, $3, $4, $5, $6, 'pendiente')
		ON CONFLICT (clave_idempotencia) DO NOTHING
	`,
		sol.ClaveIdempotencia,
		sol.Referencia,
		sol.UsuarioID,
		sol.MontoCentavos,
		strings.ToUpper(strings.TrimSpace(sol.Cupon)),
		rechazo,
	)
	if err != nil {
		return RegistroPago{}, false, fmt.Errorf("no se pudo registrar el pago: %w", err)
	}

	filas, err := resultado.RowsAffected()
	if err != nil {
		return RegistroPago{}, false, err
	}

	reg, err := p.Obtener(sol.ClaveIdempotencia)
	if err != nil {
		return RegistroPago{}, false, err
	}

	return reg, filas == 1, nil
}

func (p *ProcesadorPagos) Obtener(clave string) (RegistroPago, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var reg RegistroPago
	var procesado sql.NullTime

	err := p.db.QueryRowContext(ctx, `
		SELECT clave_idempotencia, referencia, usuario_id,
		       monto_original_centavos, descuento_centavos,
		       monto_final_centavos, estado, motivo,
		       procesado_en, cobros_ejecutados
		FROM cola_pagos
		WHERE clave_idempotencia = $1
	`, clave).Scan(
		&reg.ClaveIdempotencia,
		&reg.Referencia,
		&reg.UsuarioID,
		&reg.MontoOriginal,
		&reg.DescuentoCentavos,
		&reg.MontoFinal,
		&reg.Estado,
		&reg.Motivo,
		&procesado,
		&reg.CobrosEjecutados,
	)
	if err != nil {
		return RegistroPago{}, err
	}

	if procesado.Valid {
		reg.ProcesadoEn = &procesado.Time
	}

	return reg, nil
}

// ProcesarSiguiente toma y procesa un pago pendiente dentro de una
// transacciÃ³n. SKIP LOCKED permite que varios trabajadores no tomen
// simultÃ¡neamente la misma solicitud.
func (p *ProcesadorPagos) ProcesarSiguiente(ctx context.Context) (bool, error) {
	tx, err := p.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()

	var id int64
	var monto int64
	var cupon string
	var rechazo bool

	err = tx.QueryRowContext(ctx, `
		SELECT id, monto_original_centavos, cupon, simular_rechazo
		FROM cola_pagos
		WHERE estado = 'pendiente'
		ORDER BY creado_en, id
        LIMIT 1
        FOR UPDATE SKIP LOCKED
	`).Scan(&id, &monto, &cupon, &rechazo)

	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	descuento := calcularDescuento(monto, cupon)
	final := monto - descuento
	estado := "aprobado"
	motivo := "pago de prueba aprobado"
	cobros := 1

	if rechazo {
		estado = "rechazado"
		motivo = "pago de prueba rechazado"
		final = 0
		cobros = 0
	}

	_, err = tx.ExecContext(ctx, `
		UPDATE cola_pagos
		SET descuento_centavos = $1,
		    monto_final_centavos = $2,
		    estado = $3,
		    motivo = $4,
		    intentos = intentos + 1,
		    cobros_ejecutados = $5,
		    procesado_en = NOW()
		WHERE id = $6
	`, descuento, final, estado, motivo, cobros, id)
	if err != nil {
		return false, err
	}

	if err := tx.Commit(); err != nil {
		return false, err
	}

	slog.Info("pago procesado",
		"registro_id", id,
		"estado", estado,
		"monto_final_centavos", final,
	)

	return true, nil
}

func (p *ProcesadorPagos) IniciarTrabajador(ctx context.Context) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			for {
				limite, cancel := context.WithTimeout(ctx, 10*time.Second)
				procesado, err := p.ProcesarSiguiente(limite)
				cancel()

				if err != nil {
					slog.Error("error procesando cola de pagos", "error", err)
					break
				}
				if !procesado {
					break
				}
			}
		}
	}
}

func escribirJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func corsPagos(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origen := r.Header.Get("Origin")

		if origen == "http://localhost:5173" {
			w.Header().Set("Access-Control-Allow-Origin", origen)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Idempotency-Key")
		}

		if r.Method == http.MethodOptions {
			if origen != "" && origen != "http://localhost:5173" {
				escribirJSON(w, http.StatusForbidden, map[string]string{"error": "origen no permitido"})
				return
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	colaURL := os.Getenv("COLA_URL")
	if colaURL == "" {
		slog.Error("falta configurar COLA_URL")
		os.Exit(1)
	}

	db, err := sql.Open("pgx", colaURL)
	if err != nil {
		slog.Error("no se pudo abrir PostgreSQL", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	if err := db.PingContext(ctx); err != nil {
		cancel()
		slog.Error("no se pudo conectar con PostgreSQL", "error", err)
		os.Exit(1)
	}
	cancel()

	procesador := NuevoProcesadorPagos(db)

	ctxTrabajador, detenerTrabajador := context.WithCancel(context.Background())
	defer detenerTrabajador()
	go procesador.IniciarTrabajador(ctxTrabajador)

	puerto := os.Getenv("PUERTO")
	if puerto == "" {
		puerto = os.Getenv("PORT")
	}
	if puerto == "" {
		puerto = "8081"
	}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /salud", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()

		if err := db.PingContext(ctx); err != nil {
			escribirJSON(w, http.StatusServiceUnavailable, map[string]string{"estado": "error"})
			return
		}

		escribirJSON(w, http.StatusOK, map[string]string{
			"estado":   "ok",
			"servicio": "pagos",
			"cola":     "postgresql",
		})
	})

	mux.HandleFunc("POST /pagos", func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

		var sol SolicitudPago
		dec := json.NewDecoder(r.Body)
		if err := dec.Decode(&sol); err != nil {
			escribirJSON(w, http.StatusBadRequest, map[string]string{"error": "cuerpo JSON invalido"})
			return
		}

		if clave := r.Header.Get("Idempotency-Key"); clave != "" {
			sol.ClaveIdempotencia = clave
		}

		reg, nuevo, err := procesador.Encolar(sol)
		if err != nil {
			escribirJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}

		slog.Info("solicitud registrada en cola",
			"nuevo_registro", nuevo,
			"estado", reg.Estado,
		)

		escribirJSON(w, http.StatusAccepted, map[string]any{
			"nuevo_registro": nuevo,
			"mensaje":        "solicitud registrada para procesamiento",
			"pago":           reg,
		})
	})

	mux.HandleFunc("GET /pagos/{clave}", func(w http.ResponseWriter, r *http.Request) {
		clave := strings.TrimSpace(r.PathValue("clave"))
		if clave == "" {
			escribirJSON(w, http.StatusBadRequest, map[string]string{"error": "clave invalida"})
			return
		}

		reg, err := procesador.Obtener(clave)
		if err == sql.ErrNoRows {
			escribirJSON(w, http.StatusNotFound, map[string]string{"error": "pago no encontrado"})
			return
		}
		if err != nil {
			slog.Error("error consultando pago", "error", err)
			escribirJSON(w, http.StatusInternalServerError, map[string]string{"error": "no se pudo consultar el pago"})
			return
		}

		escribirJSON(w, http.StatusOK, map[string]any{"pago": reg})
	})

	srv := &http.Server{
		Addr:              ":" + puerto,
		Handler:           corsPagos(mux),
		ReadHeaderTimeout: 5 * time.Second,
	}

	slog.Info("microservicio de pagos iniciado", "puerto", puerto)

	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		slog.Error("error en microservicio de pagos", "error", err)
		os.Exit(1)
	}
}
