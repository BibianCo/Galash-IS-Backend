package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/galash-uptc/backend/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const linkRequestFields = `v.id,v.usuario_id::text,trim(u.nombre||' '||COALESCE(u.apellido,'')),u.email,v.cuenta_importada_id::text,trim(i.nombre||' '||COALESCE(i.apellido,'')),i.rol,v.correo_institucional,v.estado,COALESCE(v.observacion,''),v.creado_en::text`
const linkRequestSelect = `SELECT ` + linkRequestFields + ` FROM solicitudes_vinculacion v JOIN usuarios u ON u.id = v.usuario_id JOIN usuarios i ON i.id = v.cuenta_importada_id`

func scanLinkRequest(row pgx.Row) (domain.LinkRequest, error) {
	var result domain.LinkRequest
	err := row.Scan(&result.ID, &result.UserID, &result.UserName, &result.UserEmail, &result.ImportedID, &result.ImportedName, &result.ImportedRole, &result.InstitutionalEmail, &result.Status, &result.Observation, &result.CreatedAt)
	return result, err
}

// CreateLinkRequest records the applicant's nomination of an unclaimed imported account.
// A second nomination by the same applicant is idempotent; a nomination of an imported
// account already pending for someone else is rejected.
func (r *UserRepository) CreateLinkRequest(ctx context.Context, userID, importedID, institutionalEmail string) error {
	_, err := r.db.Exec(ctx, `INSERT INTO solicitudes_vinculacion (usuario_id, cuenta_importada_id, correo_institucional) VALUES ($1, $2, $3)`, userID, importedID, institutionalEmail)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		if pgErr.ConstraintName == "solicitudes_vinculacion_usuario_pend" {
			return nil
		}
		return domain.ErrClaimNotAllowed
	}
	return err
}

func (r *UserRepository) ListLinkRequests(ctx context.Context, status string) ([]domain.LinkRequest, error) {
	where, args := "TRUE", []any{}
	if strings.TrimSpace(status) != "" {
		args = append(args, strings.TrimSpace(status))
		where = "v.estado = $1"
	}
	rows, err := r.db.Query(ctx, linkRequestSelect+` WHERE `+where+` ORDER BY v.creado_en DESC`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []domain.LinkRequest{}
	for rows.Next() {
		item, err := scanLinkRequest(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

// mergeRepointColumns: FK columns to usuarios.id that follow the person when a link is
// approved — the applicant's current possessions move to the imported account.
var mergeRepointColumns = []struct{ table, column string }{
	{"sesiones", "usuario_id"},
	{"notificaciones", "usuario_id"},
	{"solicitudes_registro", "usuario_id"},
	{"archivos_adjuntos", "subido_por"},
	{"comunicados", "autor_id"},
	{"noticias", "autor_id"},
	{"contenido_paginas", "autor_id"},
	{"eventos", "organizador_id"},
	{"cronograma_interno", "organizador_id"},
	{"cronograma_reuniones", "organizador_id"},
	{"propuestas_investigacion", "autor_id"},
	{"proyectos", "creado_por"},
	{"publicaciones", "usuario_id"},
	{"semillero_resenas", "autor_id"},
	{"semilleros", "lider_id"},
	{"enlaces_oficiales", "actualizado_por"},
	{"recuperaciones_password", "usuario_id"},
}

// mergeRepointPairKeys: usuario_id columns with a unique (other_key, usuario_id) pair;
// rows that would collide with an existing imported-account row stay on the tombstone.
var mergeRepointPairKeys = []struct{ table, otherKey string }{
	{"semillero_miembros", "semillero_id"},
	{"comunicados_lecturas", "comunicado_id"},
	{"cronograma_interno_participantes", "evento_id"},
}

// ResolveLinkRequest closes a Radicada request. Approving transfers the applicant's
// sign-in identity and profile data to the imported account (same field set as
// ClaimImported), repoints the applicant's possessions to it and tombstones the
// applicant's row — all inside one transaction.
func (r *UserRepository) ResolveLinkRequest(ctx context.Context, id, status, observation, resolverID string) (domain.LinkRequest, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return domain.LinkRequest{}, err
	}
	defer tx.Rollback(ctx)

	var userID, importedID, current, instEmail string
	err = tx.QueryRow(ctx, `SELECT usuario_id::text, cuenta_importada_id::text, estado, correo_institucional FROM solicitudes_vinculacion WHERE id = $1 FOR UPDATE`, id).
		Scan(&userID, &importedID, &current, &instEmail)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.LinkRequest{}, domain.ErrLinkRequestNotFound
	}
	if err != nil {
		return domain.LinkRequest{}, err
	}
	if current != domain.LinkRequestFiled {
		return domain.LinkRequest{}, domain.ErrInvalidRegistrationTransition
	}

	if status == domain.LinkRequestApproved {
		if err = r.mergeApplicant(ctx, tx, userID, importedID); err != nil {
			return domain.LinkRequest{}, err
		}
	}
	if _, err = tx.Exec(ctx, `UPDATE solicitudes_vinculacion SET estado = $2, observacion = $3, resuelto_por = NULLIF($4, '')::uuid, resuelto_en = now() WHERE id = $1`, id, status, observation, resolverID); err != nil {
		return domain.LinkRequest{}, err
	}
	// The notification goes to the account that keeps the access: the imported one on
	// approval (the applicant's row becomes a tombstone), the applicant's on rejection.
	notifyID := userID
	message := "Tu solicitud de vinculación con la cuenta importada fue rechazada."
	if status == domain.LinkRequestApproved {
		notifyID = importedID
		message = "Tu solicitud de vinculación con la cuenta importada fue aprobada."
	}
	if _, err = tx.Exec(ctx, `INSERT INTO notificaciones (usuario_id, tipo, mensaje) VALUES ($1, 'link-request', $2)`, notifyID, message+" "+observation); err != nil {
		return domain.LinkRequest{}, err
	}
	resolved, err := scanLinkRequest(tx.QueryRow(ctx, linkRequestSelect+` WHERE v.id = $1`, id))
	if err != nil {
		return domain.LinkRequest{}, err
	}
	return resolved, tx.Commit(ctx)
}

func (r *UserRepository) mergeApplicant(ctx context.Context, tx pgx.Tx, applicantID, importedID string) error {
	var still string
	err := tx.QueryRow(ctx, `SELECT id::text FROM usuarios WHERE id = $1 AND firebase_uid LIKE $2 AND estado = 'activo' FOR UPDATE`, importedID, importedUIDPattern).
		Scan(&still)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrClaimNotAllowed
	}
	if err != nil {
		return err
	}

	var uid, email, name, lastName, docType, dni, instEmail, studentCode, birthDate, phone, photo string
	err = tx.QueryRow(ctx, `SELECT firebase_uid, email, nombre, COALESCE(apellido,''), COALESCE(tipo_dni,''), COALESCE(dni,''), COALESCE(correo_institucional,''), COALESCE(codigo_estudiantil,''), COALESCE(fecha_nacimiento::text,''), COALESCE(telefono,''), COALESCE(foto_url,'') FROM usuarios WHERE id = $1 FOR UPDATE`, applicantID).
		Scan(&uid, &email, &name, &lastName, &docType, &dni, &instEmail, &studentCode, &birthDate, &phone, &photo)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrUserNotRegistered
	}
	if err != nil {
		return err
	}

	// Tombstone first: releasing the unique fields lets the imported row take them.
	marker := "merged-" + applicantID[:8]
	if _, err = tx.Exec(ctx, `UPDATE usuarios SET firebase_uid = $2, email = $3, correo_institucional = NULL, dni = NULL, codigo_estudiantil = NULL, estado = 'inactivo', rol = 'visitante' WHERE id = $1`, applicantID, marker, marker+"@sin-correo.invalid"); err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, `UPDATE usuarios SET firebase_uid = $2, nombre = $3, apellido = NULLIF($4, ''), tipo_dni = NULLIF($5, ''), dni = NULLIF($6, ''), email = $7, correo_institucional = NULLIF($8, ''), codigo_estudiantil = NULLIF($9, ''), fecha_nacimiento = NULLIF($10, '')::date, telefono = NULLIF($11, ''), foto_url = COALESCE(foto_url, NULLIF($12, '')) WHERE id = $1`, importedID, uid, name, lastName, docType, dni, email, instEmail, studentCode, birthDate, phone, photo); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return domain.ErrDuplicateIdentity
		}
		return err
	}
	for _, ref := range mergeRepointColumns {
		if _, err = tx.Exec(ctx, fmt.Sprintf(`UPDATE %s SET %s = $2 WHERE %s = $1`, ref.table, ref.column, ref.column), applicantID, importedID); err != nil {
			return err
		}
	}
	for _, ref := range mergeRepointPairKeys {
		if _, err = tx.Exec(ctx, fmt.Sprintf(`UPDATE %s t SET usuario_id = $2 WHERE t.usuario_id = $1 AND NOT EXISTS (SELECT 1 FROM %s x WHERE x.%s = t.%s AND x.usuario_id = $2)`, ref.table, ref.table, ref.otherKey, ref.otherKey), applicantID, importedID); err != nil {
			return err
		}
	}
	if _, err = tx.Exec(ctx, `UPDATE perfil_investigador SET usuario_id = $2 WHERE usuario_id = $1 AND NOT EXISTS (SELECT 1 FROM perfil_investigador x WHERE x.usuario_id = $2)`, applicantID, importedID); err != nil {
		return err
	}
	return nil
}
