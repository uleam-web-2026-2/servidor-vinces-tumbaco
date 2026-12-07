package pagos

import (
	"errors"
	"testing"
	"time"
)

func TestCriterio2SoloRolNegocioConfirmaConComprobanteYRechaza403(t *testing.T) {
	gestor := NuevoGestorPagosCliente()

	pago, err := gestor.IniciarPago(401, MedioDeUna)
	if err != nil {
		t.Fatalf("error iniciando pago DeUna: %v", err)
	}
	if pago.Referencia == "" || pago.Estado != EstadoPagoPendiente {
		t.Fatalf("se esperaba referencia unica y estado pendiente, se obtuvo %+v", pago)
	}

	// Rol usuario no autorizado debe recibir ErrRolNoAutorizado (HTTP 403)
	if _, err := gestor.ConfirmarPago(401, "usuario", "COMP-123"); !errors.Is(err, ErrRolNoAutorizado) {
		t.Fatalf("se esperaba ErrRolNoAutorizado (403) para rol usuario, se obtuvo %v", err)
	}

	// Rol negocio sin comprobante en DeUna debe exigir comprobante
	if _, err := gestor.ConfirmarPago(401, "administrador", ""); !errors.Is(err, ErrComprobanteRequerido) {
		t.Fatalf("se esperaba ErrComprobanteRequerido, se obtuvo %v", err)
	}

	// Rol negocio con comprobante confirma correctamente
	confirmado, err := gestor.ConfirmarPago(401, "administrador", "COMP-123")
	if err != nil {
		t.Fatalf("error confirmando pago DeUna con rol negocio y comprobante: %v", err)
	}
	if confirmado.Estado != EstadoPagoPagado || confirmado.Comprobante != "COMP-123" {
		t.Fatalf("estado o comprobante inesperado: %+v", confirmado)
	}
}

func TestCriterio4ImpedirPagarDosVecesRegistroPagado(t *testing.T) {
	gestor := NuevoGestorPagosCliente()

	if _, err := gestor.IniciarPago(501, MedioDeUna); err != nil {
		t.Fatalf("error iniciando DeUna: %v", err)
	}
	if _, err := gestor.ConfirmarPago(501, "admin", "COMP-501"); err != nil {
		t.Fatalf("error confirmando DeUna: %v", err)
	}

	// Ni con DeUna ni con efectivo ni con tarjeta se puede volver a pagar un registro ya pagado
	for _, medio := range []string{MedioDeUna, MedioEfectivo, MedioTarjeta} {
		if _, err := gestor.IniciarPago(501, medio); !errors.Is(err, ErrPagoYaPagado) {
			t.Fatalf("se esperaba ErrPagoYaPagado para medio %s, se obtuvo %v", medio, err)
		}
	}
}

func TestCriterio5VencimientoDeUna24HorasSinEsperarYReintento(t *testing.T) {
	base := time.Date(2026, 12, 7, 15, 0, 0, 0, time.UTC)
	actual := base
	gestor := NuevoGestorPagosCliente()
	gestor.Ahora = func() time.Time { return actual }

	pago1, err := gestor.IniciarPago(601, MedioDeUna)
	if err != nil {
		t.Fatalf("error iniciando DeUna: %v", err)
	}

	// Avanzar 24 horas simuladas sin esperar tiempo real
	actual = base.Add(24 * time.Hour)
	consultado, err := gestor.ObtenerPorIntercambio(601)
	if err != nil {
		t.Fatalf("error consultando estado tras 24h: %v", err)
	}
	if consultado.Estado != EstadoPagoVencido {
		t.Fatalf("se esperaba estado vencido tras 24 horas, se obtuvo %s", consultado.Estado)
	}

	// Criterio 6: permitir iniciar un nuevo pago tras vencer DeUna
	pago2, err := gestor.IniciarPago(601, MedioDeUna)
	if err != nil {
		t.Fatalf("se esperaba poder reintentar pago tras vencimiento DeUna: %v", err)
	}
	if pago2.Estado != EstadoPagoPendiente || pago2.Referencia == pago1.Referencia {
		t.Fatalf("se esperaba nuevo pago pendiente con distinta referencia, se obtuvo %+v", pago2)
	}
}
