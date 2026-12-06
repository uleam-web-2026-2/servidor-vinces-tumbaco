# ============================================================================
# HITO 3 - KEMA
# CONFIGURACION Y VERIFICACION DEL ESQUEMA DE NEON POSTGRESQL
# ============================================================================

# Proyecto Neon: kema-hito3
# Base de datos: neondb
# Esquema de aplicacion: public
# Propietario de objetos existentes: neondb_owner
# Usuario de aplicacion: kema_api
#
# OBJETIVO:
# Documentar la configuracion del usuario de aplicacion con privilegios
# minimos, separado del usuario administrativo utilizado para migraciones.
#
# IMPORTANTE:
# - Las migraciones del proyecto se ejecutan mediante cmd/migrate.
# - La aplicacion debe utilizar el usuario restringido kema_api.
# - El usuario administrativo no debe utilizarse como usuario habitual
#   de la API.
# - Este archivo documenta los permisos y sus verificaciones.
# - No contiene contraseñas ni cadenas de conexion.
# - No se deben ejecutar nuevamente las migraciones desde este archivo.

# ============================================================================
# 1. USUARIO DE APLICACION
# ============================================================================

# El usuario kema_api fue creado mediante SQL en Neon.
#
# Sus atributos esperados son:
# LOGIN         : habilitado
# SUPERUSER     : deshabilitado
# CREATEDB      : deshabilitado
# CREATEROLE    : deshabilitado
# REPLICATION   : deshabilitado
#
# No se incluye una contraseña en este archivo para evitar exponer
# credenciales. La configuracion de autenticacion se gestiona de forma
# separada y segura.

# Consulta para comprobar que el usuario existe y revisar sus atributos:

SELECT
    rolname,
    rolcanlogin,
    rolsuper,
    rolcreatedb,
    rolcreaterole,
    rolreplication
FROM pg_roles
WHERE rolname = 'kema_api';


# ============================================================================
# 2. PERMISOS DE CONEXION Y ACCESO AL ESQUEMA
# ============================================================================

# Permitir que kema_api se conecte a la base de datos.

GRANT CONNECT ON DATABASE neondb TO kema_api;

# Permitir el uso del esquema public.

GRANT USAGE ON SCHEMA public TO kema_api;


# ============================================================================
# 3. PERMISOS SOBRE TABLAS EXISTENTES
# ============================================================================

# Permitir operaciones CRUD sobre las tablas existentes del esquema public.

GRANT SELECT, INSERT, UPDATE, DELETE
ON ALL TABLES IN SCHEMA public
TO kema_api;


# ============================================================================
# 4. PERMISOS SOBRE SECUENCIAS EXISTENTES
# ============================================================================

# Permitir utilizar y consultar secuencias necesarias para generar
# identificadores de registros.

GRANT USAGE, SELECT
ON ALL SEQUENCES IN SCHEMA public
TO kema_api;


# ============================================================================
# 5. PRIVILEGIOS PREDETERMINADOS PARA OBJETOS FUTUROS
# ============================================================================

# Las migraciones se ejecutan mediante el propietario neondb_owner.
# Por ello, se configuran los privilegios predeterminados para los objetos
# nuevos creados por ese propietario.

ALTER DEFAULT PRIVILEGES
FOR ROLE neondb_owner
IN SCHEMA public
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO kema_api;

ALTER DEFAULT PRIVILEGES
FOR ROLE neondb_owner
IN SCHEMA public
GRANT USAGE, SELECT ON SEQUENCES TO kema_api;


# ============================================================================
# 6. VERIFICACION DE MEMBRESIA ADMINISTRATIVA
# ============================================================================

# Esta consulta debe devolver FALSE.
# El usuario kema_api no debe pertenecer al rol neon_superuser.

SELECT
    pg_has_role(
        'kema_api',
        'neon_superuser',
        'MEMBER'
    ) AS es_miembro_neon_superuser;


# ============================================================================
# 7. VERIFICACION DE PERMISOS SOBRE EL ESQUEMA
# ============================================================================

SELECT
    has_schema_privilege(
        'kema_api',
        'public',
        'USAGE'
    ) AS tiene_uso_esquema;


# ============================================================================
# 8. VERIFICACION DE PERMISOS CRUD SOBRE TABLAS
# ============================================================================

SELECT
    COUNT(*) AS tablas_con_permisos_crud
FROM information_schema.tables
WHERE table_schema = 'public'
  AND table_type = 'BASE TABLE'
  AND has_table_privilege(
      'kema_api',
      format('%I.%I', table_schema, table_name),
      'SELECT'
  )
  AND has_table_privilege(
      'kema_api',
      format('%I.%I', table_schema, table_name),
      'INSERT'
  )
  AND has_table_privilege(
      'kema_api',
      format('%I.%I', table_schema, table_name),
      'UPDATE'
  )
  AND has_table_privilege(
      'kema_api',
      format('%I.%I', table_schema, table_name),
      'DELETE'
  );


# ============================================================================
# 9. VERIFICACION DE PERMISOS SOBRE SECUENCIAS
# ============================================================================

SELECT
    COUNT(*) AS secuencias_con_permisos
FROM information_schema.sequences
WHERE sequence_schema = 'public'
  AND has_sequence_privilege(
      'kema_api',
      format('%I.%I', sequence_schema, sequence_name),
      'USAGE'
  );


# ============================================================================
# 10. RESULTADOS REGISTRADOS EN LA VERIFICACION DE NEON
# ============================================================================

# Base de datos: neondb
# Usuario de aplicacion: kema_api
#
# Resultados registrados:
# - Usuario sin privilegio SUPERUSER.
# - Usuario sin privilegio CREATEDB.
# - Usuario sin privilegio CREATEROLE.
# - Sin membresia de neon_superuser.
# - Permisos CRUD verificados sobre 12 tablas.
# - Permisos USAGE verificados sobre 10 secuencias.
# - Permiso USAGE sobre el esquema public.
#
# Estos resultados deben coincidir con las consultas de verificacion
# ejecutadas en Neon.


# ============================================================================
# 11. SEPARACION ENTRE MIGRACIONES Y OPERACION DE LA API
# ============================================================================

# La ejecucion de migraciones se realiza mediante:
#
#   cmd/migrate
#
# La variable utilizada para la conexion de migraciones es:
#
#   MIGRATION_DATABASE_URL
#
# La aplicacion utiliza:
#
#   DATABASE_URL
#
# El usuario de migraciones y el usuario de aplicacion tienen funciones
# diferentes. La API debe trabajar con los permisos limitados de kema_api.
#
# La configuracion efectiva de DATABASE_URL en Render debe verificarse
# por separado antes de afirmar que el despliegue utiliza kema_api.


# ============================================================================
# FIN DEL DOCUMENTO
# ============================================================================