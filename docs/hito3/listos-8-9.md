# Criterios 8 y 9 listos
Los criterios 8 (pago en efectivo) y 9 (cancelacion con pago pendiente) estan implementados y verificados con pruebas automatizadas.

## Parte 9: Cierre, PR abierto y predicho vs. tocado de verdad

- **Pull Request abierto (sin fusionar):** https://github.com/uleam-web-2026-2/servidor-vinces-tumbaco/pull/6 (`cambio-del-cliente` -> `despliegue`, estado `Open`, sin fusionar, `Checks 0`)
- **Rama y commit actual:** `cambio-del-cliente` en `1505015` (`fix(graphql): derivar medio_pago desde referencia en reporte mediosPago`)

### Tabla: Predicho en análisis vs. tocado de verdad (`origin/despliegue...HEAD`)

| Archivo tocado en `origin/despliegue...HEAD` | Predicho en análisis (`[Sí / No]`) | Trabajo realizado frente a `despliegue` |
| :--- | :--- | :--- |
| `docs/hito3/prediccion.md` | No | Definición previa de archivos previstos para criterios 8 y 9 |
| `docs/hito3/listos-8-9.md` | No | Registro de cierre de criterios 8 y 9 y cierre de la Parte 9 |
| `internal/pagos/flujo_cliente.go` | No | Implementación de flujos de pago, confirmación por rol/comprobante, vencimiento y reintentos en `GestorPagosCliente` |
| `internal/pagos/criterios_1_7_test.go` | No | Pruebas automatizadas para criterios 1 a 7 (DeUna, roles/comprobante, vencimiento y reintento) |
| `internal/pagos/criterios_8_9_test.go` | No | Pruebas automatizadas para criterios 8 y 9 (efectivo, vencimiento y cancelación con pago pendiente) |
| `internal/graphqlapi/schema.go` | No | Ajuste del resolver `MediosPago()` con `CASE` sobre `referencia` para evitar `SQLSTATE 42703` |
