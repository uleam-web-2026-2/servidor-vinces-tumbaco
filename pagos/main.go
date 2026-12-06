package main

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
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
	ClaveIdempotencia string    `json:"clave_idempotencia"`
	Referencia        string    `json:"referencia"`
	UsuarioID         int64     `json:"usuario_id"`
	MontoOriginal     int64     `json:"monto_original_centavos"`
	DescuentoCentavos int64     `json:"descuento_centavos"`
	MontoFinal        int64     `json:"monto_final_centavos"`
	Estado            string    `json:"estado"`
	Motivo            string    `json:"motivo"`
	ProcesadoEn       time.Time `json:"procesado_en"`
	CobrosEjecutados  int       `json:"cobros_ejecutados"`
}

type ProcesadorPagos struct {
	mu       sync.Mutex
	pagos    map[string]RegistroPago
	pendings []SolicitudPago
}

func NuevoProcesadorPagos() *ProcesadorPagos {
	return &ProcesadorPagos{
		pagos: make(map[string]RegistroPago),
	}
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
	if codigo == "" || monto <= 0 {
		return 0
	}
	switch codigo {
	case "KEMA10", "LIBRO10":
		return monto / 10
	case "KEMA20":
		return monto / 5
	default:
		return 0
	}
}

func (p *ProcesadorPagos) Encolar(sol SolicitudPago) (RegistroPago, bool, error) {
	if strings.TrimSpace(sol.ClaveIdempotencia) == "" {
		return RegistroPago{}, false, fmt.Errorf("clave_idempotencia es obligatoria")
	}
	if sol.MontoCentavos <= 0 {
		return RegistroPago{}, false, fmt.Errorf("monto_centavos debe ser mayor que cero")
	}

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

func (p *ProcesadorPagos) procesarInterno(sol SolicitudPago) RegistroPago {
	descuento := calcularDescuento(sol.MontoCentavos, sol.Cupon)
	if descuento > sol.MontoCentavos {
		descuento = sol.MontoCentavos
	}
	montoFinal := sol.MontoCentavos - descuento
	if montoFinal < 0 {
		montoFinal = 0
	}

	numTarjeta := normalizarTarjeta(sol.Tarjeta)
	estado := "aprobado"
	motivo := "cobro aprobado"
	cobros := 1

	switch numTarjeta {
	case "4242424242424242":
		estado = "aprobado"
		motivo = "tarjeta de prueba aprobada"
		cobros = 1
	case "4000000000000002":
		estado = "rechazado"
		motivo = "tarjeta de prueba rechazada"
		montoFinal = 0
		cobros = 0
	default:
		if numTarjeta == "" {
			estado = "rechazado"
			motivo = "tarjeta invalida"
			montoFinal = 0
			cobros = 0
		}
	}

	return RegistroPago{
		ClaveIdempotencia: sol.ClaveIdempotencia,
		Referencia:        sol.Referencia,
		UsuarioID:         sol.UsuarioID,
		MontoOriginal:     sol.MontoCentavos,
		DescuentoCentavos: descuento,
		MontoFinal:        montoFinal,
		Estado:            estado,
		Motivo:            motivo,
		ProcesadoEn:       time.Now().UTC(),
		CobrosEjecutados:  cobros,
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
			if origen != "http://localhost:5173" {
				http.Error(w, "Origen no permitido", http.StatusForbidden)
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

	puerto := os.Getenv("PUERTO")
	if puerto == "" {
		puerto = os.Getenv("PORT")
	}
	if puerto == "" {
		puerto = "8081"
	}

	procesador := NuevoProcesadorPagos()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /salud", func(w http.ResponseWriter, r *http.Request) {
		escribirJSON(w, http.StatusOK, map[string]string{"estado": "ok", "servicio": "pagos"})
	})

	mux.HandleFunc("POST /pagos", func(w http.ResponseWriter, r *http.Request) {
		var sol SolicitudPago
		if err := json.NewDecoder(r.Body).Decode(&sol); err != nil {
			escribirJSON(w, http.StatusBadRequest, map[string]string{"error": "cuerpo json invalido"})
			return
		}

		reg, nuevo, err := procesador.Encolar(sol)
		if err != nil {
			escribirJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}

		slog.Info("solicitud de pago evaluada",
			"clave_idempotencia", reg.ClaveIdempotencia,
			"nuevo_cobro", nuevo,
			"estado", reg.Estado,
			"monto_final_centavos", reg.MontoFinal,
		)

		escribirJSON(w, http.StatusOK, map[string]any{
			"nuevo_cobro": nuevo,
			"pago":        reg,
		})
	})

	srv := &http.Server{
		Addr:              ":" + puerto,
		Handler:           corsPagos(mux),
		ReadHeaderTimeout: 5 * time.Second,
	}

	slog.Info("microservicio de pagos iniciado", "puerto", puerto)
	if err := srv.ListenAndServe(); err != nil {
		slog.Error("error en microservicio de pagos", "error", err)
		os.Exit(1)
	}
}
