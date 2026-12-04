-- ============================================================================
-- HITO 3 - ESQUEMA BASE, EMBUDO, PAGOS Y MINIMO PRIVILEGIO (POSTGRESQL / NEON)
-- ============================================================================

-- 1. Usuario de aplicacion sin privilegios administrativos
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'app_api') THEN
        CREATE ROLE app_api WITH LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION;
    END IF;
END
$$;

-- 2. Tablas principales del dominio (referencia de esquema de aplicacion)
CREATE TABLE IF NOT EXISTS usuarios (
    id BIGSERIAL PRIMARY KEY,
    nombre VARCHAR(120) NOT NULL,
    correo VARCHAR(160) NOT NULL UNIQUE,
    clave_hash TEXT NOT NULL,
    rol VARCHAR(40) NOT NULL DEFAULT 'estudiante',
    creado_en TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS libros (
    id BIGSERIAL PRIMARY KEY,
    titulo VARCHAR(200) NOT NULL,
    autor_nombre VARCHAR(160) NOT NULL,
    estado VARCHAR(40) NOT NULL DEFAULT 'disponible',
    dueno_id BIGINT REFERENCES usuarios(id),
    creado_en TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS intercambios (
    id BIGSERIAL PRIMARY KEY,
    libro_id BIGINT NOT NULL REFERENCES libros(id),
    solicitante_id BIGINT NOT NULL REFERENCES usuarios(id),
    estado VARCHAR(40) NOT NULL DEFAULT 'solicitado',
    creado_en TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    actualizado_en TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 3. Tabla de eventos del embudo (origen de trafico y 3 hitos temporales)
CREATE TABLE IF NOT EXISTS eventos_embudo (
    id BIGSERIAL PRIMARY KEY,
    visitante_ref VARCHAR(120) NOT NULL,
    origen VARCHAR(80) NOT NULL,
    cupon_codigo VARCHAR(60),
    fecha_llegada TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    fecha_registro TIMESTAMPTZ,
    fecha_operacion_cupon TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_eventos_embudo_origen ON eventos_embudo(origen);

-- 4. Tabla de cola/pendientes de pagos e historial idempotente
CREATE TABLE IF NOT EXISTS pagos_solicitudes (
    id BIGSERIAL PRIMARY KEY,
    clave_idempotencia VARCHAR(128) NOT NULL UNIQUE,
    referencia_operacion VARCHAR(120) NOT NULL,
    usuario_id BIGINT NOT NULL,
    monto_centavos BIGINT NOT NULL CHECK (monto_centavos > 0),
    cupon_codigo VARCHAR(60),
    estado VARCHAR(32) NOT NULL DEFAULT 'pendiente',
    motivo VARCHAR(160),
    creado_en TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    procesado_en TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_pagos_solicitudes_estado ON pagos_solicitudes(estado);

-- 5. Permisos minimos para app_api (sin DROP ni CREATE sobre esquema public)
REVOKE CREATE ON SCHEMA public FROM PUBLIC;
GRANT USAGE ON SCHEMA public TO app_api;
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO app_api;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO app_api;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO app_api;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT USAGE, SELECT ON SEQUENCES TO app_api;
