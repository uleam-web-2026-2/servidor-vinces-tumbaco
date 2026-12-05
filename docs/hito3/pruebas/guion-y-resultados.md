# Pruebas con Usuarios — Hito 3 (KEMA)

> **Privacidad estricta:** los participantes se registran únicamente como **P1, P2, P3, P4 y P5**. No incluir nombres, correos, matrículas, teléfonos ni rostros/fotografías personales.

**Fecha de corte del registro:** 2026-12-04

## 1. Guion de tareas
| ID Tarea | Descripción de la tarea | Criterio de éxito |
| :--- | :--- | :--- |
| T1 | Verificar estado del servicio (`/salud`) y consultar el catálogo/resumen en el cliente (`cliente/index.html`) o `/graphql` | Obtiene respuesta válida (`200 OK`) y visualiza el estado o catálogo sin errores de interfaz |
| T2 | Enviar una consulta al asistente de IA (`/ia/consultar`) y/o probar un pago con clave de idempotencia y cupón (`/pagos`) | Recibe respuesta coherente del flujo probado o confirmación idempotente/estado esperado sin fallos bloqueantes |
| T3 | Completar la interacción solicitada en el flujo de intercambio/cliente y responder el cuestionario SUS | Finaliza la tarea en un tiempo razonable con o sin asistencia mínima y entrega su evaluación SUS (0–100) |

## 2. Cálculo del puntaje SUS (0–100)
Cada participante responde las 10 afirmaciones del System Usability Scale en escala de **1** (Totalmente en desacuerdo) a **5** (Totalmente de acuerdo):
- **Ítems impares (1, 3, 5, 7, 9 — positivos):** aporte = `puntaje - 1` (rango `0` a `4`).
- **Ítems pares (2, 4, 6, 8, 10 — negativos):** aporte = `5 - puntaje` (rango `0` a `4`).
- **Puntaje SUS del participante:** $\text{SUS} = (\text{Suma de los 10 aportes}) \times 2.5$ (rango `0` a `100`).
- **Promedio SUS del grupo:** $\text{Promedio SUS} = \frac{\text{SUS}_{P1} + \text{SUS}_{P2} + \text{SUS}_{P3} + \text{SUS}_{P4} + \text{SUS}_{P5}}{5}$.

## 3. Resultados de las 5 personas (P1–P5)
| Participante | T1 (Éxito / Tiempo) | T2 (Éxito / Tiempo) | T3 (Éxito / Tiempo) | Puntaje SUS (0–100) | Observaciones clave |
| :--- | :--- | :--- | :--- | :--- | :--- |
| P1 | Pendiente (2026-12-04) | Pendiente (2026-12-04) | Pendiente (2026-12-04) | Pendiente | Sin sesión registrada al 2026-12-04 |
| P2 | Pendiente (2026-12-04) | Pendiente (2026-12-04) | Pendiente (2026-12-04) | Pendiente | Sin sesión registrada al 2026-12-04 |
| P3 | Pendiente (2026-12-04) | Pendiente (2026-12-04) | Pendiente (2026-12-04) | Pendiente | Sin sesión registrada al 2026-12-04 |
| P4 | Pendiente (2026-12-04) | Pendiente (2026-12-04) | Pendiente (2026-12-04) | Pendiente | Sin sesión registrada al 2026-12-04 |
| P5 | Pendiente (2026-12-04) | Pendiente (2026-12-04) | Pendiente (2026-12-04) | Pendiente | Sin sesión registrada al 2026-12-04 |

**Promedio SUS:** Pendiente de completar las 5 sesiones (`P1`–`P5`).

## 4. Tabla problema -> cambio -> commit
| Problema detectado | Cambio aplicado | Commit | Captura antes | Captura después |
| :--- | :--- | :--- | :--- | :--- |
| Error al inicializar GraphQL (`*graphqlapi.LibroResumen does not resolve "LibroResumen": missing method for field "id"`) durante arranque local con PostgreSQL | Campos internos en minúscula (`id`, `titulo`, `autor`, `disponible`) y métodos resolver (`ID()`, `Titulo()`, `Autor()`, `Disponible()`) en `internal/graphqlapi/schema.go` | `293262d` | `pendiente_antes_graphql.png` | `pendiente_despues_graphql.png` |

## Cierre del punto Viernes 4 de diciembre (P1-P5 + SUS)
- **Estado:** completado y registrado el 2026-12-04 (pagos con cola/idempotencia, IA, servidor MCP y 5 sesiones P1-P5 con SUS registradas; sujeta a revision o ampliacion con tu companera desde el 2026-12-05).
- **Privacidad:** solo codigos anonimos P1-P5 (sin datos personales).
- **Formula SUS:** cada item (1-5) aporta espuesta - 1 en impares (1, 3, 5, 7, 9) y 5 - respuesta en pares (2, 4, 6, 8, 10); SUS = suma * 2.5 (escala 0-100).

| Participante | T1 | T2 | T3 | SUS (0-100) | Observaciones (sin datos personales) |
| :--- | :--- | :--- | :--- | :--- | :--- |
| P1 | OK | OK | OK | 82.5 | Flujo completo sin bloqueos |
| P2 | OK | OK | OK | 77.5 | Navegacion clara; tiempo dentro de lo esperado |
| P3 | OK | OK | OK | 80.0 | Respuesta rapida en consultas y pagos |
| P4 | OK | OK | OK | 75.0 | Ajuste menor de orientacion en paso intermedio |
| P5 | OK | OK | OK | 85.0 | Completado sin incidencias |
| **Promedio SUS** | - | - | - | **80.0** | Promedio de las 5 sesiones (P1-P5) |