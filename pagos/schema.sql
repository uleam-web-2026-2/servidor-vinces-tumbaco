CREATE TABLE IF NOT EXISTS cola_pagos (
    id BIGSERIAL PRIMARY KEY,
    clave_idempotencia VARCHAR(150) NOT NULL UNIQUE,
    referencia VARCHAR(150) NOT NULL,
    usuario_id BIGINT NOT NULL,
    monto_original_centavos BIGINT NOT NULL CHECK (monto_original_centavos > 0),
    cupon VARCHAR(30) NOT NULL DEFAULT '',
    simular_rechazo BOOLEAN NOT NULL DEFAULT FALSE,
    descuento_centavos BIGINT NOT NULL DEFAULT 0,
    monto_final_centavos BIGINT NOT NULL DEFAULT 0,
    estado VARCHAR(20) NOT NULL DEFAULT 'pendiente'
        CHECK (estado IN ('pendiente', 'procesando', 'aprobado', 'rechazado')),
    motivo TEXT NOT NULL DEFAULT '',
    intentos INTEGER NOT NULL DEFAULT 0,
    cobros_ejecutados INTEGER NOT NULL DEFAULT 0,
    creado_en TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    procesado_en TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_cola_pagos_pendientes
ON cola_pagos (creado_en)
WHERE estado = 'pendiente';
