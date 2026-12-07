# Prediccion - Criterios 8 y 9 (Hito 3)

## Criterio 8: Pago en efectivo
- Archivos previstos:
  - `internal/intercambios/modelos.go`: estados y validaciones de pago en efectivo, estado pendiente/vencido y regla de 2 horas o reintento tras vencimiento.
  - `internal/services/intercambios_service.go`: logica de inicio de pago en efectivo, confirmacion sin comprobante por rol de negocio, vencimiento a 2 horas y bloqueo si ya esta pagado.
  - `internal/intercambios/handlers.go` y `internal/intercambios/rutas.go`: manejo de solicitudes y respuestas HTTP de pago y confirmacion.
  - `internal/intercambios/criterio8_test.go` (`TestCriterio8...`): prueba automatizada de efectivo y vencimiento de 2 horas simulado.

## Criterio 9: Cancelar con pago pendiente
- Archivos previstos:
  - `internal/services/intercambios_service.go`: anulacion del pago pendiente al cancelar el registro manteniendo el estado cancelado.
  - `internal/intercambios/handlers.go`: respuesta HTTP 409 al intentar confirmar un pago anulado.
  - `internal/intercambios/criterio9_test.go` (`TestCriterio9...`): prueba automatizada de cancelacion con pago pendiente y rechazo 409 posterior.
