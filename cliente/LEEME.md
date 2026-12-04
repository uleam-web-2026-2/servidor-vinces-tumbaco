# Cliente KEMA — Hito 3

## 1. Propósito
Cliente web ligero para interactuar con los flujos principales del servidor KEMA:
- Consulta de estado (`/salud`) y catálogo/resumen vía GraphQL (`/graphql`).
- Consulta asistida por IA (`/ia/consultar`).
- Solicitudes de pago idempotentes (`/pagos` en el microservicio de pagos).

## 2. Ejecución local
1. Asegúrate de tener levantados los servicios del backend y pagos (`compose.yaml` o procesos locales).
2. Sirve la carpeta `cliente/` con un servidor estático local (por ejemplo `npx serve .` o `python -m http.server 5173`).
3. Ajusta la URL base de la API y del servicio de pagos según el entorno (local o despliegue HTTPS).