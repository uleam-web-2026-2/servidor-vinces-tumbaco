# Hoja del Hito 3 — KEMA

**Fecha de corte:** 2026-12-04

## 1. Declaración del cliente y arquitectura
- **Plataforma del cliente:** aplicación web ligera (`cliente/index.html`) y cliente HTTP conectada al servidor KEMA y su microservicio de pagos.
- **Motivo de elección:** permite probar flujos completos de consulta, intercambios, pagos idempotentes, avisos en tiempo real (`/ws`), GraphQL y consulta asistida por IA de forma reproducible.
- **Servicios:** API principal en Go (`:8080`), microservicio de pagos (`:8081`), servidor MCP por `stdio` (`mcp/main.go`) y PostgreSQL en Neon.
- **Base de datos de producción:** proyecto `kema-hito3`, base `neondb`.
- **Usuario de ejecución:** `kema_api`, creado sin privilegios de superusuario, creación de bases de datos ni creación de roles.
- **Migraciones:** ejecutadas mediante `cmd/migrate` con la variable `MIGRATION_DATABASE_URL`, separada de la conexión de ejecución de la API.
- **Verificación de permisos:** 12 tablas con permisos de lectura, inserción, actualización y eliminación; 10 secuencias con permisos de uso.
- **Separación de privilegios:** la API utiliza `kema_api`; las migraciones utilizan una conexión administrativa.

## 2. Aviso de privacidad y analítica
- **Privacidad:** no se recolectan nombres, correos, cédulas/matrículas ni datos personales identificables de usuarios o participantes (`P1`–`P5`).
- **Analítica del embudo:** seguimiento de etapas (`fecha_llegada`, `fecha_registro`, `fecha_operacion_cupon`) por origen (`origen`) en `eventos_embudo` (`docs/hito3/esquema.sql` y `docs/hito3/prediccion.md`).

## 3. Guías y contratos de Pagos, IA y MCP
- **Microservicio de pagos (`pagos/main.go`):** expone `/pagos`, utiliza claves de idempotencia (`clave_idempotencia`) para controlar reintentos y aplica descuentos mediante cupones válidos, como `KEMA10`. El almacenamiento de solicitudes del microservicio es en memoria.
- **Asistente de IA (`internal/ia/asistente.go`):** expone `POST /ia/consultar`, utiliza proveedores de IA configurados y aplica un límite de 20 solicitudes por minuto, con respuesta HTTP `429` al superar el límite.
- **Servidor MCP (`mcp/main.go`):** implementa comunicación JSON-RPC mediante `stdin` y `stdout`. El ejecutable `kema-mcp.exe` fue compilado e iniciado correctamente. La ejecución de herramientas y su integración funcional con Claude Desktop están pendientes de validación.

## 4. Verificación en vivo (Checklist para la demo)
- [ ] `GET /salud` responde `200 OK` sobre HTTPS (comprobado en local en `http://localhost:8080/salud`; pendiente URL HTTPS pública).
- [x] `POST /graphql` responde dentro del límite de profundidad (`<= 8`) y rechaza consultas más profundas (`> 8`) (verificado en local con `400` en consulta profunda tras commit `293262d`).
- [x] `POST /ia/consultar` responde con respaldo de proveedores y devuelve `429` al superar el límite de 20 solicitudes por minuto (verificado en local: `1..20 -> 200`, `21..22 -> 429`).
- [x] `POST /pagos` aplica idempotencia con `clave_idempotencia` y descuentos válidos (verificado en local con `KEMA10` y reintento con misma clave).
- [x] Pruebas con usuarios (`P1`–`P5`), puntajes SUS, tabla `problema -> cambio -> commit`, analítica/embudo y capturas de respaldo documentados en `docs/hito3/`.