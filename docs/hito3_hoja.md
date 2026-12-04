# Hoja del Hito 3 — KEMA

## 1. Declaración del cliente y arquitectura
- **Plataforma del cliente:** aplicación web / cliente HTTP conectada al servidor KEMA y su microservicio de pagos.
- **Motivo de elección:** permite probar flujos completos de consulta, intercambios, pagos idempotentes, avisos en tiempo real (`/ws`), GraphQL y consulta asistida por IA de forma reproducible.
- **Servicios:** API principal en Go (`:8080`), microservicio de pagos (`:8081`), servidor MCP por `stdio` (`mcp/main.go`) y PostgreSQL con mínimo privilegio (`app_api`).

## 2. Verificación en vivo (Checklist para la demo)
- [ ] `GET /salud` responde `200 OK` sobre HTTPS.
- [ ] `POST /graphql` responde dentro del límite de profundidad (`<= 8`) y rechaza consultas más profundas (`> 8`).
- [ ] `POST /ia/consultar` responde con respaldo de proveedores y devuelve `429` al superar el límite de 20 solicitudes por minuto.
- [ ] `POST /pagos` aplica idempotencia con `clave_idempotencia` y descuentos válidos.
- [ ] Pruebas con usuarios (`P1`–`P5`), puntajes SUS, tabla `problema -> cambio -> commit`, analítica/embudo y PR de `cambio-del-cliente` listos.