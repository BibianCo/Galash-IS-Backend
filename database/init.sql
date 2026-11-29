CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE usuarios (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    firebase_uid TEXT NOT NULL UNIQUE,
    nombre TEXT NOT NULL,
    apellido TEXT,
    tipo_dni TEXT,
    dni TEXT UNIQUE,
    codigo_estudiantil TEXT UNIQUE,
    fecha_nacimiento DATE,
    telefono TEXT,
    foto_url TEXT,
    email TEXT NOT NULL,
    correo_institucional TEXT,
    password_hash TEXT,
    rol TEXT NOT NULL DEFAULT 'visitante',
    estado TEXT NOT NULL DEFAULT 'activo',
    semillero_id UUID,
    creado_en TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS archivos_adjuntos (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    entidad_tipo TEXT NOT NULL,
    entidad_id UUID NOT NULL,
    nombre TEXT NOT NULL,
    tipo_contenido TEXT NOT NULL,
    tamano BIGINT NOT NULL CHECK (tamano > 0 AND tamano <= 10485760),
    contenido BYTEA NOT NULL,
    subido_por UUID NOT NULL REFERENCES usuarios(id),
    creado_en TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS archivos_adjuntos_entidad_idx ON archivos_adjuntos(entidad_tipo, entidad_id);

CREATE TABLE sesiones (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    usuario_id UUID NOT NULL REFERENCES usuarios(id),
    token_hash TEXT NOT NULL UNIQUE,
    expira_en TIMESTAMPTZ NOT NULL,
    revocada_en TIMESTAMPTZ
);

CREATE TABLE recuperaciones_password (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    usuario_id UUID NOT NULL REFERENCES usuarios(id),
    token_hash TEXT NOT NULL UNIQUE,
    expira_en TIMESTAMPTZ NOT NULL,
    usado_en TIMESTAMPTZ
);

CREATE TABLE lineas_investigacion (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    nombre TEXT NOT NULL UNIQUE,
    descripcion TEXT
);

CREATE TABLE semilleros (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    nombre TEXT NOT NULL UNIQUE,
    descripcion TEXT,
    linea_id UUID REFERENCES lineas_investigacion(id),
    lider_id UUID REFERENCES usuarios(id),
    palabras_clave TEXT[]
);

ALTER TABLE semilleros ADD COLUMN IF NOT EXISTS linea_investigacion TEXT;
ALTER TABLE semilleros ADD COLUMN IF NOT EXISTS objetivo TEXT;
ALTER TABLE semilleros ADD COLUMN IF NOT EXISTS email_contacto TEXT;
ALTER TABLE semilleros ADD COLUMN IF NOT EXISTS estado TEXT NOT NULL DEFAULT 'Borrador';
ALTER TABLE semilleros ADD COLUMN IF NOT EXISTS visibilidad TEXT NOT NULL DEFAULT 'Borrador';
ALTER TABLE semilleros ADD COLUMN IF NOT EXISTS temas JSONB NOT NULL DEFAULT '[]';
ALTER TABLE semilleros ADD COLUMN IF NOT EXISTS creado_en TIMESTAMPTZ NOT NULL DEFAULT now();
ALTER TABLE semilleros ADD COLUMN IF NOT EXISTS actualizado_en TIMESTAMPTZ NOT NULL DEFAULT now();

CREATE TABLE IF NOT EXISTS semillero_miembros (
    semillero_id UUID NOT NULL REFERENCES semilleros(id),
    usuario_id UUID NOT NULL REFERENCES usuarios(id),
    ingreso_en TIMESTAMPTZ NOT NULL DEFAULT now(),
    retirado_en TIMESTAMPTZ,
    PRIMARY KEY (semillero_id, usuario_id)
);
CREATE INDEX IF NOT EXISTS semillero_miembros_usuario_idx ON semillero_miembros(usuario_id);
ALTER TABLE semillero_miembros ADD COLUMN IF NOT EXISTS delegado BOOLEAN NOT NULL DEFAULT false;

ALTER TABLE usuarios
    ADD CONSTRAINT usuarios_semillero_fk
    FOREIGN KEY (semillero_id) REFERENCES semilleros(id);

CREATE TABLE solicitudes_registro (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    usuario_id UUID REFERENCES usuarios(id),
    semillero_id UUID REFERENCES semilleros(id),
    -- Personal data lives in usuarios; these columns only keep legacy anonymous requests.
    nombre TEXT,
    cc TEXT,
    cod TEXT,
    telefono TEXT,
    fecha_nacimiento DATE,
    lugar_nacimiento TEXT NOT NULL,
    direccion_residencia TEXT NOT NULL,
    link_cvlac TEXT NOT NULL,
    link_orcid TEXT NOT NULL,
    maximo_nivel_estudio TEXT NOT NULL,
    titulo_maximo_nivel_estudio TEXT NOT NULL,
    titulo_pregrado TEXT NOT NULL,
    vinculacion TEXT NOT NULL,
    categoria_actual_investigador TEXT NOT NULL,
    convocatoria_minciencias TEXT NOT NULL,
    estado TEXT NOT NULL DEFAULT 'Radicada',
    observacion TEXT,
    token_hash TEXT NOT NULL UNIQUE,
    responsable_id UUID REFERENCES usuarios(id),
    fecha_radicacion TIMESTAMPTZ NOT NULL DEFAULT now(),
    actualizado_en TIMESTAMPTZ NOT NULL DEFAULT now()
);

ALTER TABLE solicitudes_registro ADD COLUMN IF NOT EXISTS nombre TEXT;
ALTER TABLE solicitudes_registro ADD COLUMN IF NOT EXISTS cc TEXT;
ALTER TABLE solicitudes_registro ADD COLUMN IF NOT EXISTS cod TEXT;
ALTER TABLE solicitudes_registro ADD COLUMN IF NOT EXISTS telefono TEXT;
ALTER TABLE solicitudes_registro ADD COLUMN IF NOT EXISTS fecha_nacimiento DATE;
ALTER TABLE solicitudes_registro ADD COLUMN IF NOT EXISTS lugar_nacimiento TEXT;
ALTER TABLE solicitudes_registro ADD COLUMN IF NOT EXISTS direccion_residencia TEXT;
ALTER TABLE solicitudes_registro ADD COLUMN IF NOT EXISTS link_cvlac TEXT;
ALTER TABLE solicitudes_registro ADD COLUMN IF NOT EXISTS link_orcid TEXT;
ALTER TABLE solicitudes_registro ADD COLUMN IF NOT EXISTS maximo_nivel_estudio TEXT;
ALTER TABLE solicitudes_registro ADD COLUMN IF NOT EXISTS titulo_maximo_nivel_estudio TEXT;
ALTER TABLE solicitudes_registro ADD COLUMN IF NOT EXISTS titulo_pregrado TEXT;
ALTER TABLE solicitudes_registro ADD COLUMN IF NOT EXISTS vinculacion TEXT;
ALTER TABLE solicitudes_registro ADD COLUMN IF NOT EXISTS categoria_actual_investigador TEXT;
ALTER TABLE solicitudes_registro ADD COLUMN IF NOT EXISTS convocatoria_minciencias TEXT;
ALTER TABLE solicitudes_registro ADD COLUMN IF NOT EXISTS observacion TEXT;
ALTER TABLE solicitudes_registro ADD COLUMN IF NOT EXISTS token_hash TEXT;
ALTER TABLE solicitudes_registro ADD COLUMN IF NOT EXISTS responsable_id UUID REFERENCES usuarios(id);
ALTER TABLE solicitudes_registro ADD COLUMN IF NOT EXISTS fecha_radicacion TIMESTAMPTZ NOT NULL DEFAULT now();
ALTER TABLE solicitudes_registro ADD COLUMN IF NOT EXISTS actualizado_en TIMESTAMPTZ NOT NULL DEFAULT now();
ALTER TABLE solicitudes_registro ALTER COLUMN usuario_id DROP NOT NULL;
ALTER TABLE solicitudes_registro ALTER COLUMN semillero_id DROP NOT NULL;
ALTER TABLE solicitudes_registro ALTER COLUMN estado SET DEFAULT 'Radicada';
UPDATE solicitudes_registro SET estado='Radicada' WHERE estado='pendiente';
UPDATE solicitudes_registro SET estado='En revisión' WHERE estado='Informada';
UPDATE solicitudes_registro SET estado='Pendiente de información' WHERE estado='Detenida';

CREATE TABLE perfil_investigador (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    usuario_id UUID NOT NULL UNIQUE REFERENCES usuarios(id),
    formacion TEXT,
    orcid TEXT,
    google_scholar TEXT,
    scopus TEXT,
    proyectos_dirigidos INTEGER NOT NULL DEFAULT 0,
    articulos_publicados INTEGER NOT NULL DEFAULT 0
);
ALTER TABLE perfil_investigador ADD COLUMN IF NOT EXISTS area_investigacion TEXT;
ALTER TABLE perfil_investigador ADD COLUMN IF NOT EXISTS cvlac TEXT;
ALTER TABLE perfil_investigador ADD COLUMN IF NOT EXISTS visible_publicamente BOOLEAN NOT NULL DEFAULT true;

CREATE TABLE IF NOT EXISTS publicaciones (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    usuario_id UUID NOT NULL REFERENCES usuarios(id),
    titulo TEXT NOT NULL,
    descripcion TEXT,
    url TEXT,
    publicado_en TIMESTAMPTZ NOT NULL DEFAULT now(),
    visible BOOLEAN NOT NULL DEFAULT true
);
CREATE INDEX IF NOT EXISTS publicaciones_usuario_idx ON publicaciones(usuario_id, publicado_en DESC);

CREATE TABLE noticias (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    titulo TEXT NOT NULL,
    contenido TEXT NOT NULL,
    fecha_publicacion TIMESTAMPTZ NOT NULL DEFAULT now(),
    imagen_url TEXT,
    autor_id UUID NOT NULL REFERENCES usuarios(id)
);

CREATE TABLE seguimiento_solicitud (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    solicitud_id UUID NOT NULL REFERENCES solicitudes_registro(id),
    estado TEXT NOT NULL,
    comentario TEXT,
    responsable_id UUID NOT NULL REFERENCES usuarios(id),
    fecha TIMESTAMPTZ NOT NULL DEFAULT now()
);
ALTER TABLE seguimiento_solicitud ALTER COLUMN responsable_id DROP NOT NULL;

CREATE TABLE IF NOT EXISTS notificaciones (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    usuario_id UUID NOT NULL REFERENCES usuarios(id),
    tipo TEXT NOT NULL,
    mensaje TEXT NOT NULL,
    leida_en TIMESTAMPTZ,
    creada_en TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Same block as migrations/022_link_requests.sql.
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
CREATE UNIQUE INDEX IF NOT EXISTS solicitudes_vinculacion_usuario_pend
    ON solicitudes_vinculacion(usuario_id) WHERE estado = 'Radicada';
CREATE UNIQUE INDEX IF NOT EXISTS solicitudes_vinculacion_importada_pend
    ON solicitudes_vinculacion(cuenta_importada_id) WHERE estado = 'Radicada';
CREATE INDEX IF NOT EXISTS solicitudes_vinculacion_estado_idx
    ON solicitudes_vinculacion(estado, creado_en DESC);

CREATE TABLE proyectos (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    titulo TEXT NOT NULL,
    resumen TEXT,
    impacto TEXT,
    fecha_inicio DATE,
    fecha_fin DATE,
    semillero_id UUID NOT NULL REFERENCES semilleros(id),
    area_investigacion TEXT,
    estado TEXT NOT NULL DEFAULT 'Activo' CONSTRAINT proyectos_estado_check CHECK (estado IN ('Activo','Finalizado')), avance INTEGER NOT NULL DEFAULT 0 CHECK (avance BETWEEN 0 AND 100),
    responsables TEXT[] NOT NULL DEFAULT '{}', integrantes TEXT[] NOT NULL DEFAULT '{}', creado_por UUID REFERENCES usuarios(id), actualizado_en TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE actividades (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    titulo TEXT NOT NULL,
    descripcion TEXT,
    estado TEXT NOT NULL DEFAULT 'pendiente',
    fecha DATE,
    semillero_id UUID NOT NULL REFERENCES semilleros(id), responsables TEXT[] NOT NULL DEFAULT '{}', evidencias TEXT[] NOT NULL DEFAULT '{}', creado_en TIMESTAMPTZ NOT NULL DEFAULT now(), actualizado_en TIMESTAMPTZ NOT NULL DEFAULT now()
);
ALTER TABLE proyectos ADD COLUMN IF NOT EXISTS estado TEXT NOT NULL DEFAULT 'Activo';
ALTER TABLE proyectos ADD COLUMN IF NOT EXISTS avance INTEGER NOT NULL DEFAULT 0;
ALTER TABLE proyectos ADD COLUMN IF NOT EXISTS responsables TEXT[] NOT NULL DEFAULT '{}';
ALTER TABLE proyectos ADD COLUMN IF NOT EXISTS integrantes TEXT[] NOT NULL DEFAULT '{}';
ALTER TABLE proyectos ADD COLUMN IF NOT EXISTS creado_por UUID REFERENCES usuarios(id);
ALTER TABLE proyectos ADD COLUMN IF NOT EXISTS actualizado_en TIMESTAMPTZ NOT NULL DEFAULT now();
-- Proyectos del grupo (GrupLAC) pueden no pertenecer a un semillero. TODO: asignarles semillero.
ALTER TABLE proyectos ALTER COLUMN semillero_id DROP NOT NULL;
ALTER TABLE actividades ADD COLUMN IF NOT EXISTS responsables TEXT[] NOT NULL DEFAULT '{}';
ALTER TABLE actividades ADD COLUMN IF NOT EXISTS evidencias TEXT[] NOT NULL DEFAULT '{}';
ALTER TABLE actividades ADD COLUMN IF NOT EXISTS creado_en TIMESTAMPTZ NOT NULL DEFAULT now();
ALTER TABLE actividades ADD COLUMN IF NOT EXISTS actualizado_en TIMESTAMPTZ NOT NULL DEFAULT now();
CREATE TABLE IF NOT EXISTS proyecto_historial (id UUID PRIMARY KEY DEFAULT gen_random_uuid(), proyecto_id UUID NOT NULL REFERENCES proyectos(id) ON DELETE CASCADE, autor_id UUID REFERENCES usuarios(id), campo TEXT NOT NULL, valor TEXT NOT NULL, creado_en TIMESTAMPTZ NOT NULL DEFAULT now());
CREATE TABLE IF NOT EXISTS propuestas_investigacion (id UUID PRIMARY KEY DEFAULT gen_random_uuid(), semillero_id UUID REFERENCES semilleros(id), titulo TEXT NOT NULL, problema TEXT NOT NULL, objetivos TEXT NOT NULL, metodologia TEXT NOT NULL, estado TEXT NOT NULL DEFAULT 'Radicada', responsables TEXT[] NOT NULL DEFAULT '{}', anexos TEXT[] NOT NULL DEFAULT '{}', autor_id UUID NOT NULL REFERENCES usuarios(id), observaciones TEXT, creado_en TIMESTAMPTZ NOT NULL DEFAULT now(), actualizado_en TIMESTAMPTZ NOT NULL DEFAULT now());
ALTER TABLE propuestas_investigacion ADD COLUMN IF NOT EXISTS proyecto_id UUID REFERENCES proyectos(id);
CREATE TABLE IF NOT EXISTS propuesta_historial (id UUID PRIMARY KEY DEFAULT gen_random_uuid(), propuesta_id UUID NOT NULL REFERENCES propuestas_investigacion(id) ON DELETE CASCADE, autor_id UUID REFERENCES usuarios(id), estado TEXT, observacion TEXT, creado_en TIMESTAMPTZ NOT NULL DEFAULT now());
CREATE TABLE IF NOT EXISTS semillero_resenas (id UUID PRIMARY KEY DEFAULT gen_random_uuid(), semillero_id UUID NOT NULL REFERENCES semilleros(id), autor_id UUID NOT NULL REFERENCES usuarios(id), texto TEXT NOT NULL, estado TEXT NOT NULL DEFAULT 'pendiente', nota_moderacion TEXT, creado_en TIMESTAMPTZ NOT NULL DEFAULT now(), moderado_en TIMESTAMPTZ);
CREATE TABLE IF NOT EXISTS contenido_paginas (id UUID PRIMARY KEY DEFAULT gen_random_uuid(), slug TEXT NOT NULL UNIQUE, titulo TEXT NOT NULL, contenido TEXT NOT NULL, estado TEXT NOT NULL DEFAULT 'borrador', autor_id UUID NOT NULL REFERENCES usuarios(id), creado_en TIMESTAMPTZ NOT NULL DEFAULT now(), actualizado_en TIMESTAMPTZ NOT NULL DEFAULT now(), publicado_en TIMESTAMPTZ);
CREATE INDEX IF NOT EXISTS contenido_paginas_estado_idx ON contenido_paginas(estado, slug);
CREATE TABLE IF NOT EXISTS comunicados (id UUID PRIMARY KEY DEFAULT gen_random_uuid(), titulo TEXT NOT NULL, descripcion TEXT NOT NULL, adjuntos JSONB NOT NULL DEFAULT '[]', estado TEXT NOT NULL DEFAULT 'borrador', autor_id UUID NOT NULL REFERENCES usuarios(id), creado_en TIMESTAMPTZ NOT NULL DEFAULT now(), actualizado_en TIMESTAMPTZ NOT NULL DEFAULT now(), publicado_en TIMESTAMPTZ);
CREATE TABLE IF NOT EXISTS comunicados_lecturas (comunicado_id UUID NOT NULL REFERENCES comunicados(id) ON DELETE CASCADE, usuario_id UUID NOT NULL REFERENCES usuarios(id) ON DELETE CASCADE, confirmado_en TIMESTAMPTZ NOT NULL DEFAULT now(), PRIMARY KEY (comunicado_id, usuario_id));
CREATE INDEX IF NOT EXISTS comunicados_estado_idx ON comunicados(estado, creado_en DESC);

-- M9: cronograma interno por semillero y participantes.
CREATE TABLE IF NOT EXISTS cronograma_interno (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(), semillero_id UUID NOT NULL REFERENCES semilleros(id),
    tipo TEXT NOT NULL CHECK (tipo IN ('reunion','tutoria','hito')), titulo TEXT NOT NULL, descripcion TEXT,
    inicia_en TIMESTAMPTZ NOT NULL, termina_en TIMESTAMPTZ NOT NULL,
    organizador_id UUID NOT NULL REFERENCES usuarios(id), estado TEXT NOT NULL DEFAULT 'activo' CHECK (estado IN ('activo','cancelado')),
    creado_en TIMESTAMPTZ NOT NULL DEFAULT now(), actualizado_en TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS cronograma_interno_participantes (
    evento_id UUID NOT NULL REFERENCES cronograma_interno(id) ON DELETE CASCADE,
    usuario_id UUID NOT NULL REFERENCES usuarios(id), PRIMARY KEY (evento_id, usuario_id)
);
CREATE TABLE IF NOT EXISTS cronograma_interno_historial (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(), evento_id UUID NOT NULL REFERENCES cronograma_interno(id) ON DELETE CASCADE,
    accion TEXT NOT NULL, actor_id UUID REFERENCES usuarios(id), creado_en TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS cronograma_interno_agenda_idx ON cronograma_interno(semillero_id, inicia_en, estado);

CREATE TABLE eventos (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    titulo TEXT NOT NULL,
    descripcion TEXT,
    fecha TIMESTAMPTZ NOT NULL,
    semillero_id UUID NOT NULL REFERENCES semilleros(id)
);

-- M6: agenda pública de eventos, talleres y convocatorias.
ALTER TABLE eventos ADD COLUMN IF NOT EXISTS tipo TEXT NOT NULL DEFAULT 'evento';
ALTER TABLE eventos ADD COLUMN IF NOT EXISTS inicia_en TIMESTAMPTZ;
ALTER TABLE eventos ADD COLUMN IF NOT EXISTS termina_en TIMESTAMPTZ;
ALTER TABLE eventos ADD COLUMN IF NOT EXISTS organizador_id UUID REFERENCES usuarios(id);
ALTER TABLE eventos ADD COLUMN IF NOT EXISTS lugar TEXT;
ALTER TABLE eventos ADD COLUMN IF NOT EXISTS enlace TEXT;
ALTER TABLE eventos ADD COLUMN IF NOT EXISTS imagen_url TEXT;
ALTER TABLE eventos ADD COLUMN IF NOT EXISTS enlace_inscripcion TEXT;
ALTER TABLE eventos ADD COLUMN IF NOT EXISTS estado TEXT NOT NULL DEFAULT 'borrador';
ALTER TABLE eventos ADD COLUMN IF NOT EXISTS creado_en TIMESTAMPTZ NOT NULL DEFAULT now();
ALTER TABLE eventos ADD COLUMN IF NOT EXISTS actualizado_en TIMESTAMPTZ NOT NULL DEFAULT now();
ALTER TABLE eventos ALTER COLUMN fecha DROP NOT NULL;
ALTER TABLE eventos ALTER COLUMN semillero_id DROP NOT NULL;
UPDATE eventos SET inicia_en=fecha WHERE inicia_en IS NULL;
CREATE INDEX IF NOT EXISTS eventos_agenda_idx ON eventos(estado, tipo, inicia_en);

CREATE TABLE cronograma_reuniones (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    titulo TEXT NOT NULL,
    fecha DATE NOT NULL,
    hora TIME NOT NULL,
    semillero_id UUID NOT NULL REFERENCES semilleros(id),
    organizador_id UUID NOT NULL REFERENCES usuarios(id),
    notificacion_enviada BOOLEAN NOT NULL DEFAULT false
);

CREATE TABLE colaboradores_externos (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    nombre TEXT NOT NULL,
    email TEXT,
    institucion TEXT,
    intereses TEXT,
    fecha_registro TIMESTAMPTZ NOT NULL DEFAULT now(),
    semillero_id UUID NOT NULL REFERENCES semilleros(id)
);

CREATE INDEX usuarios_email_idx ON usuarios(email);
CREATE INDEX solicitudes_usuario_idx ON solicitudes_registro(usuario_id);
CREATE INDEX solicitudes_estado_idx ON solicitudes_registro(estado);
CREATE INDEX solicitudes_fecha_idx ON solicitudes_registro(fecha_radicacion DESC);
CREATE INDEX noticias_fecha_idx ON noticias(fecha_publicacion DESC);

CREATE TABLE IF NOT EXISTS enlaces_oficiales (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(), nombre TEXT NOT NULL, descripcion TEXT NOT NULL,
    url TEXT NOT NULL, categoria TEXT NOT NULL, visible BOOLEAN NOT NULL DEFAULT TRUE,
    orden INTEGER NOT NULL DEFAULT 0 CHECK (orden >= 0), estado TEXT NOT NULL DEFAULT 'activo' CHECK (estado IN ('activo','inactivo','oculto')),
    actualizado_por UUID NOT NULL REFERENCES usuarios(id), creado_en TIMESTAMPTZ NOT NULL DEFAULT now(), actualizado_en TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS enlaces_oficiales_historial (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(), enlace_id UUID NOT NULL REFERENCES enlaces_oficiales(id),
    nombre TEXT NOT NULL, descripcion TEXT NOT NULL, url TEXT NOT NULL, categoria TEXT NOT NULL,
    visible BOOLEAN NOT NULL, orden INTEGER NOT NULL, estado TEXT NOT NULL, cambiado_por UUID NOT NULL REFERENCES usuarios(id), cambiado_en TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE OR REPLACE FUNCTION registrar_historial_enlace() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN INSERT INTO enlaces_oficiales_historial(enlace_id,nombre,descripcion,url,categoria,visible,orden,estado,cambiado_por)
VALUES(NEW.id,NEW.nombre,NEW.descripcion,NEW.url,NEW.categoria,NEW.visible,NEW.orden,NEW.estado,NEW.actualizado_por); RETURN NEW; END $$;
DROP TRIGGER IF EXISTS enlaces_oficiales_historial_trigger ON enlaces_oficiales;
CREATE TRIGGER enlaces_oficiales_historial_trigger AFTER INSERT OR UPDATE ON enlaces_oficiales FOR EACH ROW EXECUTE FUNCTION registrar_historial_enlace();

-- M12: bitácora de auditoría append-only.
CREATE TABLE IF NOT EXISTS audit_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(), actor_id UUID REFERENCES usuarios(id),
    action TEXT NOT NULL, entity TEXT NOT NULL, entity_id UUID, result TEXT NOT NULL,
    origin TEXT, created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS audit_logs_actor_idx ON audit_logs(actor_id, created_at DESC);
CREATE INDEX IF NOT EXISTS audit_logs_action_idx ON audit_logs(action, created_at DESC);
CREATE INDEX IF NOT EXISTS audit_logs_entity_idx ON audit_logs(entity, created_at DESC);
CREATE INDEX IF NOT EXISTS audit_logs_date_idx ON audit_logs(created_at DESC);
CREATE OR REPLACE FUNCTION prevent_audit_log_mutation() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN RAISE EXCEPTION 'audit_logs es inmutable'; END $$;
DROP TRIGGER IF EXISTS audit_logs_immutable_trigger ON audit_logs;
CREATE TRIGGER audit_logs_immutable_trigger BEFORE UPDATE OR DELETE ON audit_logs
    FOR EACH ROW EXECUTE FUNCTION prevent_audit_log_mutation();

-- Catalog and date-order CHECKs (D034, D038). Same block as migrations/019_state_checks.sql.
DO $$
DECLARE
  rules text[][] := ARRAY[
    ['usuarios', 'usuarios_rol_check', 'rol IN (''visitante'',''estudiante'',''profesor'',''docente'',''admin'')'],
    ['usuarios', 'usuarios_estado_check', 'estado IN (''activo'',''inactivo'')'],
    ['solicitudes_registro', 'solicitudes_registro_estado_check', 'estado IN (''Radicada'',''En revisión'',''Aprobada'',''Rechazada'',''Pendiente de información'')'],
    ['seguimiento_solicitud', 'seguimiento_solicitud_estado_check', 'estado IN (''Radicada'',''En revisión'',''Aprobada'',''Rechazada'',''Pendiente de información'')'],
    ['semilleros', 'semilleros_estado_check', 'estado IN (''Borrador'',''Publicado'',''Oculto'',''Inactivo'')'],
    ['semilleros', 'semilleros_visibilidad_check', 'visibilidad IN (''Borrador'',''Publicado'',''Oculto'',''Inactivo'')'],
    ['eventos', 'eventos_estado_check', 'estado IN (''borrador'',''publicado'',''cancelado'',''oculto'')'],
    ['comunicados', 'comunicados_estado_check', 'estado IN (''borrador'',''publicado'')'],
    ['contenido_paginas', 'contenido_paginas_estado_check', 'estado IN (''borrador'',''publicado'')'],
    ['semillero_resenas', 'semillero_resenas_estado_check', 'estado IN (''pendiente'',''publicada'',''oculta'',''rechazada'')'],
    ['actividades', 'actividades_estado_check', 'estado IN (''pendiente'',''próxima'',''en curso'',''finalizada'')'],
    ['enlaces_oficiales_historial', 'enlaces_oficiales_historial_estado_check', 'estado IN (''activo'',''inactivo'',''oculto'')'],
    ['proyectos', 'proyectos_fechas_check', 'fecha_fin IS NULL OR fecha_inicio IS NULL OR fecha_fin >= fecha_inicio'],
    ['eventos', 'eventos_fechas_check', 'termina_en IS NULL OR inicia_en IS NULL OR termina_en >= inicia_en'],
    ['cronograma_interno', 'cronograma_interno_fechas_check', 'termina_en > inicia_en'],
    ['semillero_miembros', 'semillero_miembros_fechas_check', 'retirado_en IS NULL OR ingreso_en IS NULL OR retirado_en >= ingreso_en']
  ];
  r text[];
  bad bigint;
  report text := '';
BEGIN
  FOREACH r SLICE 1 IN ARRAY rules LOOP
    EXECUTE format('SELECT count(*) FROM %I WHERE NOT (%s)', r[1], r[3]) INTO bad;
    IF bad > 0 THEN
      report := report || format(E'\n  %s: %s fila(s) incumplen %s', r[1], bad, r[3]);
    END IF;
  END LOOP;
  IF report <> '' THEN
    RAISE EXCEPTION 'Datos fuera de catálogo; corrígelos antes de aplicar 019:%', report;
  END IF;
  FOREACH r SLICE 1 IN ARRAY rules LOOP
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = r[2]) THEN
      EXECUTE format('ALTER TABLE %I ADD CONSTRAINT %I CHECK (%s)', r[1], r[2], r[3]);
    END IF;
  END LOOP;
END $$;

-- Unique e-mail per account (D033). Same block as migrations/020_unique_email.sql.
DO $$
DECLARE
  dupes text;
BEGIN
  SELECT string_agg(format('%s cuentas', n), ', ') INTO dupes
  FROM (SELECT count(*) AS n FROM usuarios GROUP BY lower(email) HAVING count(*) > 1) d;
  IF dupes IS NOT NULL THEN
    RAISE EXCEPTION 'Hay correos repetidos (sin distinguir mayúsculas): %. Consulta: SELECT lower(email), count(*) FROM usuarios GROUP BY 1 HAVING count(*) > 1;', dupes;
  END IF;
  CREATE UNIQUE INDEX IF NOT EXISTS usuarios_email_lower_key ON usuarios (lower(email));
END $$;

-- Optional institutional UPTC e-mail associated with an account. Same as migrations/021_institutional_email.sql.
ALTER TABLE usuarios ADD COLUMN IF NOT EXISTS correo_institucional TEXT;
CREATE UNIQUE INDEX IF NOT EXISTS usuarios_correo_institucional_lower_key
  ON usuarios (lower(correo_institucional))
  WHERE correo_institucional IS NOT NULL;
