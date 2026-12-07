package pagos

import (
	"errors"
	"testing"
	"time"
)

func TestCriterio8EfectivoConfirmacionSinComprobanteYVencimientoDosHoras(t *testing.T) {
	base := time.Date(2026, 12, 7, 15, 0, 0, 0, time.UTC)
	actual := base
	gestor := NuevoGestorPagosCliente()
	gestor.Ahora = func() time.Time { return actual }

	// 1. Iniciar pago en efectivo: queda pendiente, sin comprobante requerido
	pago, err := gestor.IniciarPago(101, MedioEfectivo)
	if err != nil {
		t.Fatalf("no se esperaba error al iniciar pago en efectivo: %v", err)
	}
	if pago.Estado != EstadoPagoPendiente {
		t.Fatalf("se esperaba estado pendiente, se obtuvo %s", pago.Estado)
	}

	// 2. Confirmar desde rol negocio sin comprobante
	confirmado, err := gestor.ConfirmarPago(101, "administrador", "")
	if err != nil {
		t.Fatalf("no se esperaba error al confirmar efectivo sin comprobante: %v", err)
	}
	if confirmado.Estado != EstadoPagoPagado {
		t.Fatalf("se esperaba estado pagado, se obtuvo %s", confirmado.Estado)
	}

	// 3. Impedir volver a pagar un registro ya pagado
	if _, err := gestor.IniciarPago(101, MedioEfectivo); !errors.Is(err, ErrPagoYaPagado) {
		t.Fatalf("se esperaba ErrPagoYaPagado al reintentar en registro pagado, se obtuvo %v", err)
	}

	// 4. Vencimiento a las 2 horas sin esperar tiempo real y reintento posterior
	actual = base.Add(2*time.Hour + time.Minute)
	vencido, err := gestor.IniciarPago(202, MedioEfectivo)
	if err != nil {
		t.Fatalf("error iniciando segundo pago en efectivo: %v", err)
	}
	actual = actual.Add(2 * time.Hour)
	estadoActual, err := gestor.ObtenerPorIntercambio(202)
	if err != nil {
		t.Fatalf("error consultando pago 202: %v", err)
	}
	if estadoActual.Estado != EstadoPagoVencido {
		t.Fatalf("se esperaba estado vencido tras 2 horas, se obtuvo %s", estadoActual.Estado)
	}
	if vencido.ID == "" {
		t.Fatal("se esperaba ID de pago valido")
	}

	nuevoPago, err := gestor.IniciarPago(202, MedioEfectivo)
	if err != nil {
		t.Fatalf("se esperaba poder iniciar un nuevo pago tras vencer el anterior: %v", err)
	}
	if nuevoPago.Estado != EstadoPagoPendiente {
		t.Fatalf("se esperaba nuevo pago pendiente, se obtuvo %s", nuevoPago.Estado)
	}
}

func TestCriterio9CancelarConPagoPendienteRechazaConfirmacionCon409(t *testing.T) {
	gestor := NuevoGestorPagosCliente()

	pago, err := gestor.IniciarPago(303, MedioEfectivo)
	if err != nil {
		t.Fatalf("error iniciando pago pendiente: %v", err)
	}
	if pago.Estado != EstadoPagoPendiente {
		t.Fatalf("se esperaba estado pendiente, se obtuvo %s", pago.Estado)
	}

	// Cancelar registro con pago pendiente: anula el pago pendiente
	anulado := gestor.MarcarCancelado(303)
	if anulado == nil || anulado.Estado != EstadoPagoAnulado {
		t.Fatalf("se esperaba pago anulado tras cancelar registro, se obtuvo %+v", anulado)
	}

	// Confirmacion posterior del pago anulado debe indicar ErrPagoAnulado (HTTP 409)
	if _, err := gestor.ConfirmarPago(303, "administrador", ""); !errors.Is(err, ErrPagoAnulado) {
		t.Fatalf("se esperaba ErrPagoAnulado (409), se obtuvo %v", err)
	}

	// Intentar iniciar nuevo pago en registro cancelado debe rechazarse
	if _, err := gestor.IniciarPago(303, MedioEfectivo); !errors.Is(err, ErrIntercambioCancelado) {
		t.Fatalf("se esperaba ErrIntercambioCancelado, se obtuvo %v", err)
	}
}
