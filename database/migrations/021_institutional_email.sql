-- Optional institutional UPTC e-mail associated with a user account (separate from Google login email).
-- Safe to re-run. The same column and partial unique index live in database/init.sql for new databases.
ALTER TABLE usuarios ADD COLUMN IF NOT EXISTS correo_institucional TEXT;

UPDATE usuarios
SET correo_institucional = lower(trim(email))
WHERE correo_institucional IS NULL
  AND lower(trim(email)) LIKE '%@uptc.edu.co'
  AND firebase_uid NOT LIKE 'sgi-uptc:%'
  AND NOT EXISTS (
    SELECT 1 FROM usuarios u2
    WHERE u2.id <> usuarios.id
      AND lower(u2.correo_institucional) = lower(trim(usuarios.email))
  );

CREATE UNIQUE INDEX IF NOT EXISTS usuarios_correo_institucional_lower_key
  ON usuarios (lower(correo_institucional))
  WHERE correo_institucional IS NOT NULL;
