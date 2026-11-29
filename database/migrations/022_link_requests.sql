-- Admin-mediated linking: a user who registers with a non-verified e-mail (e.g. a
-- personal Google account) nominates an unclaimed imported SGI account; an Admin
-- approves or rejects the request. Approving transfers the applicant's sign-in
-- identity to the imported account and tombstones the applicant's row.
-- Safe to re-run. The same table lives in database/init.sql for new databases.
CREATE TABLE IF NOT EXISTS solicitudes_vinculacion (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    usuario_id UUID NOT NULL REFERENCES usuarios(id),
    cuenta_importada_id UUID NOT NULL REFERENCES usuarios(id),
    correo_institucional TEXT NOT NULL,
    estado TEXT NOT NULL DEFAULT 'Radicada' CHECK (estado IN ('Radicada','Aprobada','Rechazada')),
    observacion TEXT,
    resuelto_por UUID REFERENCES usuarios(id),
    creado_en TIMESTAMPTZ NOT NULL DEFAULT now(),
    resuelto_en TIMESTAMPTZ
);
-- One pending request per applicant and per imported account.
CREATE UNIQUE INDEX IF NOT EXISTS solicitudes_vinculacion_usuario_pend
    ON solicitudes_vinculacion(usuario_id) WHERE estado = 'Radicada';
CREATE UNIQUE INDEX IF NOT EXISTS solicitudes_vinculacion_importada_pend
    ON solicitudes_vinculacion(cuenta_importada_id) WHERE estado = 'Radicada';
CREATE INDEX IF NOT EXISTS solicitudes_vinculacion_estado_idx
    ON solicitudes_vinculacion(estado, creado_en DESC);
