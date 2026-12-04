# Hoja del Hito 3 — KEMA

**Fecha de corte:** 2026-12-04

## 1. Declaración del cliente y arquitectura
- **Plataforma del cliente:** aplicación web ligera (`cliente/index.html`) y cliente HTTP conectada al servidor KEMA y su microservicio de pagos.
- **Motivo de elección:** permite probar flujos completos de consulta, intercambios, pagos idempotentes, avisos en tiempo real (`/ws`), GraphQL y consulta asistida por IA de forma reproducible.
- **Servicios:** API principal en Go (`:8080`), microservicio de pagos (`:8081`), servidor MCP por `stdio` (`mcp/main.go`) y PostgreSQL con mínimo privilegio (`app_api`).

## 2. Aviso de privacidad y analítica
- **Privacidad:** no se recolectan nombres, correos, cédulas/matrículas ni datos personales identificables de usuarios o participantes (`P1`–`P5`).
- **Analítica del embudo:** seguimiento de etapas (`fecha_llegada`, `fecha_registro`, `fecha_operacion_cupon`) por origen (`origen`) en `eventos_embudo` (`docs/hito3/esquema.sql` y `docs/hito3/prediccion.md`).

## 3. Guías y contratos de Pagos, IA y MCP
- **Microservicio de pagos (`pagos/main.go`):** expone `/pagos` con control por `clave_idempotencia` para evitar cobros duplicados, aplicación determinista de descuentos/cupones y registro en cola/historial (`pagos_solicitudes`).
- **Asistente de IA (`internal/ia/asistente.go`):** expone `POST /ia/consultar` con respaldo entre proveedores (`gemini` y `groq`), límite de 20 solicitudes por minuto (`429 Too Many Requests` al exceder) y logs estructurados con `log/slog`.
- **Servidor MCP (`mcp/main.go`):** opera mediante JSON-RPC 2.0 sobre `stdin`/`stdout` (`initialize`, `tools/list`, `tools/call`), enviando registros a `os.Stderr` para mantener limpio el canal de protocolo.

## 4. Verificación en vivo (Checklist para la demo)
- [ ] `GET /salud` responde `200 OK` sobre HTTPS (comprobado en local en `http://localhost:8080/salud`; pendiente URL HTTPS pública).
- [x] `POST /graphql` responde dentro del límite de profundidad (`<= 8`) y rechaza consultas más profundas (`> 8`) (verificado en local con `400` en consulta profunda tras commit `293262d`).
- [x] `POST /ia/consultar` responde con respaldo de proveedores y devuelve `429` al superar el límite de 20 solicitudes por minuto (verificado en local: `1..20 -> 200`, `21..22 -> 429`).
- [x] `POST /pagos` aplica idempotencia con `clave_idempotencia` y descuentos válidos (verificado en local con `KEMA10` y reintento con misma clave).
- [ ] Pruebas con usuarios (`P1`–`P5`), puntajes SUS, tabla `problema -> cambio -> commit`, analítica/embudo y PR de `cambio-del-cliente` listos (corte inicial al `2026-12-04` registrado; pendiente completar `P1`–`P5`, capturas y PR).