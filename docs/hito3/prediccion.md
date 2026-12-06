# Predicción y Métricas del Embudo — Hito 3 (KEMA)

> **Privacidad:** todas las métricas del embudo son agregadas y anónimas. No se almacenan nombres, correos, cédulas, matrículas ni datos personales identificables en este informe.

**Fecha de corte:** 2026-12-06

## 1. Etapas del embudo y origen

Las etapas registradas en la tabla `eventos_embudo` son:

- **Llegada (`llegada`):** apertura del cliente o ingreso desde un canal identificado por `origen`.
- **Registro (`registro`):** avance hacia la interacción o registro dentro del flujo del cliente.
- **Operación con cupón (`operacion_cupon`):** ejecución de una operación aplicando un código de cupón válido, como `KEMA10`.

### Resultados reales por origen

| Origen | Llegadas | Registros | Operaciones con cupón | Conversión llegada → cupón |
|---|---:|---:|---:|---:|
| `cliente_hito3` | 1 | 1 | 1 | 100.0% |
| `difusion_hito3` | 0 | 0 | 0 | 0.0% |
| **Total** | **1** | **1** | **1** | **100.0%** |

Los resultados corresponden a los eventos registrados en Neon hasta la fecha de corte.

## 2. Supuestos y modelo de proyección

La tasa de conversión se calcula mediante:

\[
\hat{p} =
\frac{\text{Eventos de la etapa objetivo}}
{\text{Eventos de la etapa base}}
\]

La proyección de operaciones con cupón se calcula mediante:

\[
\text{Operaciones proyectadas} =
N_{\text{llegadas proyectadas}} \times \hat{p}
\]

### Estimación inicial

Se estableció una proyección de referencia de:

| Métrica | Proyección |
|---|---:|
| Llegadas | 10 |
| Registros o interacciones | 6 |
| Operaciones con cupón | 3 |

Estas cifras son estimaciones iniciales y no representan eventos reales registrados.

La proyección consideró una tasa estimada del 60 % para registros y del 30 % para operaciones con cupón respecto de las llegadas.

### Limitaciones

- Los resultados reales corresponden a una sesión de prueba registrada con origen `cliente_hito3`.
- No se registraron eventos con origen `difusion_hito3`.
- El proyecto todavía no se ha difundido públicamente en canales académicos ni redes sociales.
- El tamaño de la muestra no permite generalizar el comportamiento de los usuarios.

## 3. Comparación entre proyección y resultado real

| Métrica | Estimación inicial | Resultado real | Diferencia |
|---|---:|---:|---:|
| Llegadas | 10 | 1 | -9 |
| Registros o interacciones | 6 | 1 | -5 |
| Operaciones con cupón | 3 | 1 | -2 |

**Fuente de los resultados reales:** consulta SQL agrupada por origen sobre la tabla `eventos_embudo` de Neon, ejecutada el 2026-12-06.

## 4. Interpretación de los resultados

Se comprobó el registro de las tres etapas del embudo para el origen `cliente_hito3`.

La conversión observada de llegada a operación con cupón fue del 100 % (1 de 1). Sin embargo, este porcentaje corresponde únicamente a una sesión de prueba y no representa una tasa de conversión general.

El origen `difusion_hito3` no registró eventos, debido a que todavía no se ha realizado la difusión pública del proyecto.

## 5. Conclusión

El embudo de KEMA permitió verificar el registro de llegadas, registros e interacciones con cupón en el entorno de pruebas.

Los resultados reales fueron inferiores a las estimaciones iniciales, debido a que solo se registró una sesión de prueba y no se realizó difusión pública.

Se recomienda ampliar las pruebas y realizar la difusión académica antes de establecer conclusiones sobre el comportamiento de usuarios reales.