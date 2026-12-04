# Predicción y Métricas del Embudo — Hito 3 (KEMA)

> **Privacidad:** todas las métricas del embudo son agregadas y anónimas; no se almacenan nombres, correos, cédulas/matrículas ni datos personales identificables.

## 1. Etapas del embudo y origen
Las etapas registradas en `eventos_embudo` (`docs/hito3/esquema.sql`) y simuladas/registradas en `cliente/index.html` son:
- **Llegada (`llegada`):** apertura del cliente o ingreso desde un canal identificado por `origen`.
- **Registro (`registro`):** avance hacia la interacción/registro dentro del flujo del cliente.
- **Operación con cupón (`operacion_cupon`):** ejecución del flujo de pago/operación aplicando código de cupón (`KEMA10` u otro válido).

| Origen (`origen`) | Llegadas (`llegada`) | Registros (`registro`) | Operación cupón (`operacion_cupon`) | Conversión Llegada -> Cupón |
| :--- | :---: | :---: | :---: | :---: |
| `cliente_hito3` | [Completar] | [Completar] | [Completar] | [Completar %] |
| [Otro origen, p. ej. `difusion_hito3`] | [Completar] | [Completar] | [Completar] | [Completar %] |

## 2. Supuestos y modelo de proyección
- **Tasa de conversión observada ($p$):** $\hat{p} = \frac{\text{Eventos en etapa objetivo}}{\text{Eventos en etapa base}}$.
- **Proyección de operaciones con cupón:** $\text{Proyección} = N_{\text{llegadas proyectadas}} \times \hat{p}$, contrastando la estimación inicial frente a las métricas reales observadas tras la difusión y las pruebas.
- **Limitaciones:** muestra inicial acotada a pruebas académicas y sesiones de validación; se ajusta conforme ingresen visitas y eventos reales.

## 3. Comparación proyección vs. resultado real
| Métrica | Estimación inicial | Resultado observado | Diferencia / Observación |
| :--- | :---: | :---: | :--- |
| Llegadas totales | [Completar] | [Completar] | [Completar] |
| Registros / interacciones | [Completar] | [Completar] | [Completar] |
| Operaciones con cupón | [Completar] | [Completar] | [Completar] |