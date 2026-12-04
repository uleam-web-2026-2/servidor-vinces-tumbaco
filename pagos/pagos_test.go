package main

import "testing"

func TestIdempotenciaPagoDobleEnvioCobraUnaVez(t *testing.T) {
proc := NuevoProcesadorPagos()
sol := SolicitudPago{
ClaveIdempotencia: "idem-orden-9001",
Referencia:        "intercambio-45",
UsuarioID:         7,
MontoCentavos:     10000,
Cupon:             "KEMA10",
Tarjeta:           "4242 4242 4242 4242",
}

primero, nuevo1, err := proc.Encolar(sol)
if err != nil {
t.Fatalf("primer envio fallo: %v", err)
}
if !nuevo1 {
t.Fatalf("esperaba que el primer envio ejecutara el cobro")
}
if primero.CobrosEjecutados != 1 {
t.Fatalf("esperaba 1 cobro ejecutado, obtuve %d", primero.CobrosEjecutados)
}
if primero.MontoFinal != 9000 {
t.Fatalf("esperaba monto final 9000 con cupon KEMA10, obtuve %d", primero.MontoFinal)
}

segundo, nuevo2, err := proc.Encolar(sol)
if err != nil {
t.Fatalf("segundo envio fallo: %v", err)
}
if nuevo2 {
t.Fatalf("esperaba que el segundo envio NO ejecutara un nuevo cobro")
}
if segundo.CobrosEjecutados != 1 {
t.Fatalf("esperaba mantener 1 solo cobro total, obtuve %d", segundo.CobrosEjecutados)
}
}

func TestTarjetaRechazada(t *testing.T) {
proc := NuevoProcesadorPagos()
reg, _, err := proc.Encolar(SolicitudPago{
ClaveIdempotencia: "idem-rechazo-1",
Referencia:        "intercambio-46",
UsuarioID:         8,
MontoCentavos:     5000,
Tarjeta:           "4000 0000 0000 0002",
})
if err != nil {
t.Fatalf("error inesperado: %v", err)
}
if reg.Estado != "rechazado" {
t.Fatalf("esperaba estado rechazado, obtuve %s", reg.Estado)
}
}
