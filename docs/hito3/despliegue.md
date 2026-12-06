# Despliegue Hito 3 (Neon PostgreSQL + Render HTTPS)

## Base de datos (Neon)
- Instancia PostgreSQL administrada en Neon, proyecto `kema-hito3`, base de datos `neondb`, con conexión TLS (`sslmode=require`).
- Rol de aplicación de producción `kema_api`, sin privilegios de superusuario, creación de bases de datos ni creación de roles.
- Verificación de permisos: 12 tablas con permisos de lectura, inserción, actualización y eliminación; 10 secuencias con permisos de uso.
- Las migraciones se ejecutan mediante `cmd/migrate` usando `MIGRATION_DATABASE_URL`, separada de la conexión de la aplicación.
- El usuario `api_app` se conserva para el entorno local Docker; no es el rol de producción de Neon.

## Variables de entorno requeridas en Render
- `DATABASE_URL`: cadena de conexion de Neon con `sslmode=require` (sin exponer credenciales en el repositorio).
- `JWT_SECRET`: clave secreta de al menos 32 caracteres.
- `DEMO_ADMIN_PASSWORD` y `DEMO_USER_PASSWORD`: credenciales de prueba configuradas en el entorno del servicio.
- `ORIGENES_PERMITIDOS`: lista separada por comas de origenes frontend autorizados.
- `CABECERA_IP`: cabecera de IP confiable detras de proxy si corresponde (por ejemplo `CF-Connecting-IP`).
- `GEMINI_API_KEY` / `GROQ_API_KEY`: configuradas unicamente como variables secretas en el panel de Render.

## Verificacion post-despliegue HTTPS
1. Comprobar `GET https://<tu-servicio>.onrender.com/salud` -> HTTP `200` (`{"estado":"ok"}`).
2. Comprobar `POST https://<tu-servicio>.onrender.com/graphql` con profundidad dentro del limite (`<= 8`) y rechazo si supera `8`.
3. Comprobar `POST https://<tu-servicio>.onrender.com/ia/consultar` y respuesta `429` al superar el limite de 20 solicitudes.
4. Verificar que no existan secretos, tokens ni archivos `.env` rastreados en Git.