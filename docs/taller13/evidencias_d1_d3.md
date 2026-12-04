# Evidencias D1 - D3 (Taller 13)

## Estado de servicios y base de datos
- API Go: `http://localhost:8080` (`/salud` verificado)
- PostgreSQL (`kema-pg-5434`): usuario `api_app`, base `intercambio_prueba` (puerto `5434`)
- Cliente estatico: `http://localhost:5173`

## D1. Autenticacion y control de acceso (`RutasProtegidas`)
- `POST /login` operativo para `admin@email.com` (`id: 3`, rol `administrador`), `ana@email.com` (`id: 1`, rol `usuario`) y `carlos@email.com` (`id: 2`, rol `usuario`).
- `GET /intercambios` y `GET /intercambios/{id}` permiten acceso autenticado (`200`).
- `POST`, `PUT`, `PATCH` y `DELETE` sobre `/intercambios` requieren rol `administrador` / `admin`.

## D2. Flujo CRUD y reglas de dominio de `intercambios`
Evidencia registrada en `docs/taller13/evidencia_6_peticiones.txt`:
1. `GET /intercambios` -> `200` (listado inicial de intercambios `1` y `2`).
2. `POST /intercambios` -> `201` (creacion de `id_intercambio: 3` con `estado: "pendiente"`, `usuario_ofrece_id: 3`, `usuario_recibe_id: 2`, ejemplar ofrecido `3` y deseado `2` en estado `disponible`).
3. `GET /intercambios/3` -> `200` (consulta del intercambio creado).
4. `PATCH /intercambios/3` -> `200` (transicion a `estado: "aceptado"` con `fecha_confirmacion` registrada).

## D3. WebSocket (`/ws`) y aislamiento entre sesiones (`http://localhost:5173`)
- `GET /ws` sin token -> `401` (rechazo verificado en `evidencia_6_peticiones.txt`).
- `GET /ws?token=...` con `Origin: http://localhost:9999` -> `426` (rechazo verificado en `evidencia_6_peticiones.txt`).
- Verificacion visual en dos ventanas de `http://localhost:5173` (04/12/2026):
  - Ventana 1 (Ana, usuario `1`): `[OK] Conectado a /ws`, sin recibir el evento del intercambio `3` (`usuario_ofrece_id: 3`, `usuario_recibe_id: 2`).
  - Ventana 2 (Carlos, usuario `2`): `[OK] Conectado a /ws` y `[AVISO] {"id":3,"estado":"aceptado","evento":"estado_cambiado"}`.
- Pendiente de adjuntar por el alumno si lo solicita la rubrica: captura directa del codigo actual (`handlers.go`, `rutas.go`, `intercambios_service.go` y `main.go`).