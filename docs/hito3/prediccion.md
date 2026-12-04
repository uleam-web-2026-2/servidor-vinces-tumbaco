# Predicción y Métricas del Embudo — Hito 3 (KEMA)

> **Privacidad:** todas las métricas del embudo son agregadas y anónimas; no se almacenan nombres, correos, cédulas/matrículas ni datos personales identificables.

**Fecha de corte:** 2026-12-04

## 1. Etapas del embudo y origen
Las etapas registradas en `eventos_embudo` (`docs/hito3/esquema.sql`) y en `cliente/index.html` son:
- **Llegada (`llegada`):** apertura del cliente o ingreso desde un canal identificado por `origen`.
- **Registro (`registro`):** avance hacia la interacción/registro dentro del flujo del cliente.
- **Operación con cupón (`operacion_cupon`):** ejecución del flujo de pago/operación aplicando código de cupón (`KEMA10` u otro válido).

| Origen (`origen`) | Llegadas (`llegada`) | Registros (`registro`) | Operación cupón (`operacion_cupon`) | Conversión Llegada -> Cupón |
| :--- | :---: | :---: | :---: | :---: |
| `cliente_hito3` | 0 (sin datos registrados al 2026-12-04) | 0 | 0 | 0.0% |
| `difusion_hito3` | 0 (sin datos registrados al 2026-12-04) | 0 | 0 | 0.0% |

## 2. Supuestos y modelo de proyección
- **Tasa de conversión observada ($p$):** $\hat{p} = \frac{\text{Eventos en etapa objetivo}}{\text{Eventos en etapa base}}$.
- **Proyección de operaciones con cupón:** $\text{Proyección} = N_{\text{llegadas proyectadas}} \times \hat{p}$, contrastando la estimación inicial frente a las métricas reales observadas tras la difusión y las pruebas.
- **Supuesto base (2026-12-04):** estimación inicial de referencia de `10` llegadas (`5` de sesiones `P1`–`P5` y `5` de difusión/pruebas locales), `6` registros (`60%`) y `3` operaciones con cupón (`30%` de conversión llegada -> cupón).
- **Limitaciones:** sin registros consolidados al 2026-12-04; se actualizará con los eventos reales de sesión o consulta a `eventos_embudo`.

## 3. Comparación proyección vs. resultado real
| Métrica | Estimación inicial | Resultado observado (2026-12-04) | Diferencia / Observación |
| :--- | :---: | :---: | :--- |
| Llegadas totales | 10 | 0 | Pendiente de consolidar eventos reales en `eventos_embudo` / sesión |
| Registros / interacciones | 6 | 0 | Pendiente de consolidar eventos reales |
| Operaciones con cupón | 3 | 0 | Pendiente de consolidar eventos reales |