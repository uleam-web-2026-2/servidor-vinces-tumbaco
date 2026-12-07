package pagos

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

const (
	MedioEfectivo = "efectivo"
	MedioDeUna    = "deuna"
	MedioTarjeta  = "tarjeta"

	EstadoPagoPendiente = "pendiente"
	EstadoPagoPagado    = "pagado"
	EstadoPagoVencido   = "vencido"
	EstadoPagoAnulado   = "anulado"

	DuracionVencimientoEfectivo = 2 * time.Hour
	DuracionVencimientoDeUna    = 24 * time.Hour
)

var (
	ErrPagoYaPagado         = errors.New("el registro ya se encuentra pagado")
	ErrPagoAnulado          = errors.New("el pago fue anulado por cancelacion del registro")
	ErrPagoVencido          = errors.New("el pago se encuentra vencido")
	ErrRolNoAutorizado      = errors.New("rol no autorizado para confirmar pagos")
	ErrComprobanteRequerido = errors.New("el numero de comprobante es obligatorio")
	ErrPagoNoEncontrado     = errors.New("pago no encontrado")
	ErrMedioPagoInvalido    = errors.New("medio de pago no valido")
	ErrIntercambioCancelado = errors.New("el intercambio esta cancelado")
)

type RegistroPagoCliente struct {
	ID            string     `json:"id"`
	IntercambioID uint       `json:"intercambio_id"`
	MedioPago     string     `json:"medio_pago"`
	Estado        string     `json:"estado"`
	Referencia    string     `json:"referencia,omitempty"`
	Comprobante   string     `json:"comprobante,omitempty"`
	CreadoEn      time.Time  `json:"creado_en"`
	VenceEn       time.Time  `json:"vence_en"`
	ConfirmadoEn  *time.Time `json:"confirmado_en,omitempty"`
	AnuladoEn     *time.Time `json:"anulado_en,omitempty"`
}

type GestorPagosCliente struct {
	mu           sync.Mutex
	Ahora        func() time.Time
	pagosPorID   map[string]*RegistroPagoCliente
	ultimoPorInt map[uint]string
	pagadoInt    map[uint]bool
	canceladoInt map[uint]bool
	secuencia    int
}

func NuevoGestorPagosCliente() *GestorPagosCliente {
	return &GestorPagosCliente{
		Ahora:        time.Now,
		pagosPorID:   make(map[string]*RegistroPagoCliente),
		ultimoPorInt: make(map[uint]string),
		pagadoInt:    make(map[uint]bool),
		canceladoInt: make(map[uint]bool),
	}
}

func (g *GestorPagosCliente) ahora() time.Time {
	if g.Ahora != nil {
		return g.Ahora()
	}
	return time.Now()
}

func EsRolNegocio(rol string) bool {
	switch rol {
	case "admin", "administrador", "negocio":
		return true
	default:
		return false
	}
}

func (g *GestorPagosCliente) refrescarVencimientoLocked(p *RegistroPagoCliente, ahora time.Time) {
	if p == nil || p.Estado != EstadoPagoPendiente {
		return
	}
	if !ahora.Before(p.VenceEn) {
		p.Estado = EstadoPagoVencido
	}
}

func (g *GestorPagosCliente) MarcarCancelado(intercambioID uint) *RegistroPagoCliente {
	g.mu.Lock()
	defer g.mu.Unlock()

	ahora := g.ahora()
	g.canceladoInt[intercambioID] = true

	idPago, ok := g.ultimoPorInt[intercambioID]
	if !ok {
		return nil
	}
	pago, ok := g.pagosPorID[idPago]
	if !ok {
		return nil
	}
	g.refrescarVencimientoLocked(pago, ahora)
	if pago.Estado == EstadoPagoPendiente {
		pago.Estado = EstadoPagoAnulado
		pago.AnuladoEn = &ahora
	}
	copia := *pago
	return &copia
}

func (g *GestorPagosCliente) IniciarPago(intercambioID uint, medioPago string) (*RegistroPagoCliente, error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	ahora := g.ahora()
	if g.canceladoInt[intercambioID] {
		return nil, ErrIntercambioCancelado
	}
	if g.pagadoInt[intercambioID] {
		return nil, ErrPagoYaPagado
	}

	var duracion time.Duration
	var referencia string
	switch medioPago {
	case MedioEfectivo:
		duracion = DuracionVencimientoEfectivo
	case MedioDeUna:
		duracion = DuracionVencimientoDeUna
		g.secuencia++
		referencia = fmt.Sprintf("DEUNA-%d-%d", intercambioID, g.secuencia)
	case MedioTarjeta:
		duracion = DuracionVencimientoDeUna
	default:
		return nil, ErrMedioPagoInvalido
	}

	if idAnterior, ok := g.ultimoPorInt[intercambioID]; ok {
		if anterior, existe := g.pagosPorID[idAnterior]; existe {
			g.refrescarVencimientoLocked(anterior, ahora)
			if anterior.Estado == EstadoPagoPendiente {
				return nil, errors.New("ya existe un pago pendiente activo para este intercambio")
			}
		}
	}

	g.secuencia++
	pago := &RegistroPagoCliente{
		ID:            fmt.Sprintf("pago-%d-%d", intercambioID, g.secuencia),
		IntercambioID: intercambioID,
		MedioPago:     medioPago,
		Estado:        EstadoPagoPendiente,
		Referencia:    referencia,
		CreadoEn:      ahora,
		VenceEn:       ahora.Add(duracion),
	}

	g.pagosPorID[pago.ID] = pago
	g.ultimoPorInt[intercambioID] = pago.ID

	copia := *pago
	return &copia, nil
}

func (g *GestorPagosCliente) ConfirmarPago(intercambioID uint, rol string, comprobante string) (*RegistroPagoCliente, error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	ahora := g.ahora()
	idPago, ok := g.ultimoPorInt[intercambioID]
	if !ok {
		return nil, ErrPagoNoEncontrado
	}
	pago, ok := g.pagosPorID[idPago]
	if !ok {
		return nil, ErrPagoNoEncontrado
	}

	if pago.Estado == EstadoPagoAnulado || g.canceladoInt[intercambioID] {
		return nil, ErrPagoAnulado
	}

	if !EsRolNegocio(rol) {
		return nil, ErrRolNoAutorizado
	}

	g.refrescarVencimientoLocked(pago, ahora)
	if pago.Estado == EstadoPagoVencido {
		return nil, ErrPagoVencido
	}

	if pago.Estado == EstadoPagoPagado || g.pagadoInt[intercambioID] {
		return nil, ErrPagoYaPagado
	}

	if pago.MedioPago != MedioEfectivo && comprobante == "" {
		return nil, ErrComprobanteRequerido
	}

	pago.Estado = EstadoPagoPagado
	pago.Comprobante = comprobante
	pago.ConfirmadoEn = &ahora
	g.pagadoInt[intercambioID] = true

	copia := *pago
	return &copia, nil
}

func (g *GestorPagosCliente) ObtenerPorIntercambio(intercambioID uint) (*RegistroPagoCliente, error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	ahora := g.ahora()
	idPago, ok := g.ultimoPorInt[intercambioID]
	if !ok {
		return nil, ErrPagoNoEncontrado
	}
	pago, ok := g.pagosPorID[idPago]
	if !ok {
		return nil, ErrPagoNoEncontrado
	}
	g.refrescarVencimientoLocked(pago, ahora)
	copia := *pago
	return &copia, nil
}
