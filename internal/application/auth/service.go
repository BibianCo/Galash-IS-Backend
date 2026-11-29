package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/galash-uptc/backend/internal/domain"
	"github.com/galash-uptc/backend/internal/ports"
	"golang.org/x/crypto/bcrypt"
)

type RegisterCommand struct {
	Name               string
	LastName           string
	DocumentType       string
	DocumentNumber     string
	Email              string
	InstitutionalEmail string
	StudentCode        string
	BirthDate          string
	Phone              string
	// ClaimID is the id of an imported SGI account returned by MatchImported; empty means a normal sign-up.
	ClaimID string
	// LinkID nominates a match found with the declared InstitutionalEmail; it files a
	// pending link request for Admin approval and never merges directly. Mutually
	// exclusive with ClaimID.
	LinkID string
}

type RegisterResult struct {
	ID          string `json:"id"`
	FirebaseUID string `json:"firebase_uid"`
}

type Service struct {
	identities ports.IdentityVerifier
	users      ports.UserRepository
	userReader ports.UserReader
	sessions   ports.SessionRepository
	recovery   ports.RecoveryTokenRepository
	photos     ports.ProfilePhotoWriter
	imported   ports.ImportedUserRepository
	links      ports.LinkRequestRepository
}

// Roles are persisted in their canonical lowercase form.
// "docente" is the contract name; "profesor" stays for existing rows and callers.
var allowedRoles = map[string]bool{"visitante": true, "estudiante": true, "docente": true, "profesor": true, "admin": true}

func NewService(identities ports.IdentityVerifier, users ports.UserRepository) *Service {
	s := &Service{identities: identities, users: users}
	if reader, ok := users.(ports.UserReader); ok {
		s.userReader = reader
	}
	if repository, ok := users.(ports.SessionRepository); ok {
		s.sessions = repository
	}
	if repository, ok := users.(ports.RecoveryTokenRepository); ok {
		s.recovery = repository
	}
	if repository, ok := users.(ports.ProfilePhotoWriter); ok {
		s.photos = repository
	}
	if repository, ok := users.(ports.ImportedUserRepository); ok {
		s.imported = repository
	}
	if repository, ok := users.(ports.LinkRequestRepository); ok {
		s.links = repository
	}
	return s
}

// Self-registration never chooses a role: every new account starts as visitante.
// Other roles are assigned later through UpdateUserRole by an admin.
func (s *Service) Register(ctx context.Context, token string, command RegisterCommand) (RegisterResult, error) {
	identity, err := s.identities.Verify(ctx, token)
	if err != nil {
		return RegisterResult{}, errors.Join(domain.ErrInvalidIdentity, err)
	}

	if identity.Email == "" {
		return RegisterResult{}, domain.ErrIncompleteIdentity
	}
	if command.Name == "" || command.LastName == "" || command.DocumentType == "" || command.DocumentNumber == "" || command.Email == "" || strings.TrimSpace(command.Phone) == "" {
		return RegisterResult{}, domain.ErrInvalidSignup
	}
	if _, err := time.Parse("2006-01-02", strings.TrimSpace(command.BirthDate)); err != nil {
		return RegisterResult{}, domain.ErrInvalidSignup
	}
	if !strings.EqualFold(strings.TrimSpace(command.Email), identity.Email) {
		return RegisterResult{}, domain.ErrInvalidSignup
	}
	instEmail, ok := domain.NormalizeInstitutionalEmail(command.InstitutionalEmail)
	if !ok {
		return RegisterResult{}, domain.ErrInvalidSignup
	}
	if instEmail == "" {
		if normalizedIdentity, isUPTC := domain.NormalizeInstitutionalEmail(identity.Email); isUPTC {
			instEmail = normalizedIdentity
		}
	}

	user := domain.User{
		FirebaseUID:        identity.UID,
		Name:               command.Name,
		LastName:           command.LastName,
		Email:              strings.TrimSpace(command.Email),
		InstitutionalEmail: instEmail,
		DocumentType:       command.DocumentType,
		DocumentNumber:     command.DocumentNumber,
		StudentCode:        strings.TrimSpace(command.StudentCode),
		BirthDate:          strings.TrimSpace(command.BirthDate),
		Phone:              strings.TrimSpace(command.Phone),
		Status:             "activo",
	}
	claimID, linkID := strings.TrimSpace(command.ClaimID), strings.TrimSpace(command.LinkID)
	if claimID != "" && linkID != "" {
		return RegisterResult{}, domain.ErrInvalidSignup
	}
	var id string
	if claimID != "" {
		id, err = s.claim(ctx, identity, claimID, user)
	} else {
		id, err = s.users.Upsert(ctx, user)
	}
	if err != nil {
		return RegisterResult{}, err
	}
	if linkID != "" {
		if err := s.nominateLink(ctx, instEmail, linkID, id); err != nil {
			return RegisterResult{}, err
		}
	}
	return RegisterResult{ID: id, FirebaseUID: identity.UID}, nil
}

// nominateLink files an Admin-pending link request; the match is recomputed from the
// declared institutional e-mail, so the client never picks an unoffered account.
func (s *Service) nominateLink(ctx context.Context, instEmail, linkID, userID string) error {
	if s.links == nil {
		return domain.ErrClaimNotAllowed
	}
	first, last, ok := InstitutionalNamePartsFromEmail(instEmail)
	if !ok {
		return domain.ErrClaimNotAllowed
	}
	matches, err := s.matchImportedByName(ctx, first, last)
	if err != nil {
		return err
	}
	for _, m := range matches {
		if m.ID == linkID {
			return s.links.CreateLinkRequest(ctx, userID, linkID, instEmail)
		}
	}
	return domain.ErrClaimNotAllowed
}

// MatchImported lists the unclaimed SGI accounts matching the token's verified
// institutional email. When the token is not a verified @uptc.edu.co identity, the
// optional declared institutionalEmail derives the name match instead — same rule,
// but the nomination still needs Admin approval (it only feeds register's link_id).
func (s *Service) MatchImported(ctx context.Context, token, institutionalEmail string) ([]domain.User, error) {
	identity, err := s.identities.Verify(ctx, strings.TrimSpace(token))
	if err != nil {
		return nil, errors.Join(domain.ErrInvalidIdentity, err)
	}
	first, last, ok := InstitutionalNameParts(identity)
	if !ok {
		normalized, valid := domain.NormalizeInstitutionalEmail(institutionalEmail)
		if !valid || normalized == "" {
			return []domain.User{}, nil
		}
		first, last, ok = InstitutionalNamePartsFromEmail(normalized)
		if !ok {
			return []domain.User{}, nil
		}
	}
	return s.matchImportedByName(ctx, first, last)
}

func (s *Service) matchImportedByName(ctx context.Context, first, last string) ([]domain.User, error) {
	if s.imported == nil {
		return []domain.User{}, nil
	}
	users, err := s.imported.ListImported(ctx)
	if err != nil {
		return nil, err
	}
	matches := []domain.User{}
	for _, u := range users {
		tokens := strings.Fields(normalizeName(u.Name + " " + u.LastName))
		if containsJoinedTokens(tokens, first) && containsToken(tokens, last) {
			matches = append(matches, u)
		}
	}
	return matches, nil
}

// claim recomputes the match server-side: the client never decides which imported account it gets.
func (s *Service) claim(ctx context.Context, identity domain.Identity, claimID string, user domain.User) (string, error) {
	first, last, ok := InstitutionalNameParts(identity)
	if !ok {
		return "", domain.ErrClaimNotAllowed
	}
	matches, err := s.matchImportedByName(ctx, first, last)
	if err != nil {
		return "", err
	}
	for _, m := range matches {
		if m.ID == claimID {
			return s.imported.ClaimImported(ctx, claimID, user)
		}
	}
	return "", domain.ErrClaimNotAllowed
}

var institutionalLocalPart = regexp.MustCompile(`^([a-z]+)\.([a-z]+)(?:[0-9]{2})?$`)

// InstitutionalNameParts extracts first name and last name from a verified primernombre.apellidoNN@uptc.edu.co email.
func InstitutionalNameParts(identity domain.Identity) (first, last string, ok bool) {
	if !identity.EmailVerified {
		return "", "", false
	}
	return InstitutionalNamePartsFromEmail(identity.Email)
}

// InstitutionalNamePartsFromEmail derives the name parts from any primernombre.apellidoNN@uptc.edu.co address.
func InstitutionalNamePartsFromEmail(email string) (first, last string, ok bool) {
	local, domainPart, found := strings.Cut(strings.ToLower(strings.TrimSpace(email)), "@")
	if !found || domainPart != "uptc.edu.co" {
		return "", "", false
	}
	parts := institutionalLocalPart.FindStringSubmatch(local)
	if parts == nil {
		return "", "", false
	}
	return parts[1], parts[2], true
}

var nameAccents = strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u", "ñ", "n")

func normalizeName(name string) string {
	return nameAccents.Replace(strings.ToLower(name))
}

func containsToken(tokens []string, want string) bool {
	for _, t := range tokens {
		if t == want {
			return true
		}
	}
	return false
}

// containsJoinedTokens also accepts consecutive name tokens written together, as in "anamaria" for "Ana María".
func containsJoinedTokens(tokens []string, want string) bool {
	for i := range tokens {
		joined := ""
		for _, t := range tokens[i:] {
			if joined += t; joined == want {
				return true
			}
			if len(joined) >= len(want) {
				break
			}
		}
	}
	return false
}

type LoginResult struct {
	Token string
	User  domain.User
}

// Login accepts the Firebase ID token produced by the client, verifies it, and
// creates an opaque server-side session. The Firebase token is never stored.
func (s *Service) Login(ctx context.Context, token string) (LoginResult, error) {
	if s.sessions == nil {
		return LoginResult{}, errors.New("sesiones no configuradas")
	}
	identity, err := s.identities.Verify(ctx, strings.TrimSpace(token))
	if err != nil || identity.UID == "" || identity.Email == "" {
		return LoginResult{}, domain.ErrInvalidCredentials
	}
	if s.userReader == nil {
		return LoginResult{}, domain.ErrUserNotRegistered
	}
	user, err := s.userReader.FindByFirebaseUID(ctx, identity.UID)
	if err != nil {
		return LoginResult{}, domain.ErrUserNotRegistered
	}
	if user.Status != "" && user.Status != "activo" {
		return LoginResult{}, domain.ErrInactiveUser
	}
	plain, err := randomToken()
	if err != nil {
		return LoginResult{}, err
	}
	if err := s.sessions.Create(ctx, user.ID, hashToken(plain)); err != nil {
		return LoginResult{}, err
	}
	return LoginResult{Token: plain, User: user}, nil
}

func (s *Service) CurrentUser(ctx context.Context, token string) (domain.User, error) {
	if s.sessions == nil || s.userReader == nil {
		return domain.User{}, domain.ErrInvalidSession
	}
	id, err := s.sessions.FindUserID(ctx, hashToken(token))
	if err != nil || id == "" {
		return domain.User{}, domain.ErrInvalidSession
	}
	user, err := s.userReader.FindByID(ctx, id)
	if err != nil || (user.Status != "" && user.Status != "activo") {
		return domain.User{}, domain.ErrInvalidSession
	}
	return user, nil
}

// SetProfilePhoto stores the image link on the session's own user; the client never picks the user.
func (s *Service) SetProfilePhoto(ctx context.Context, token, photoURL string) (string, error) {
	user, err := s.CurrentUser(ctx, token)
	if err != nil {
		return "", err
	}
	photoURL = strings.TrimSpace(photoURL)
	if !validPhotoURL(photoURL) {
		return "", domain.ErrInvalidPhotoURL
	}
	if s.photos == nil {
		return "", errors.New("repositorio de fotos no configurado")
	}
	if err := s.photos.SetPhotoURL(ctx, user.ID, photoURL); err != nil {
		return "", err
	}
	return photoURL, nil
}

// SetUserPhoto lets an Admin replace (or clear with "") another account's image link; only the link is stored.
func (s *Service) SetUserPhoto(ctx context.Context, token, userID, photoURL string) (string, error) {
	actor, err := s.CurrentUser(ctx, token)
	if err != nil {
		return "", err
	}
	if !strings.EqualFold(strings.TrimSpace(actor.Role), "admin") {
		return "", domain.ErrForbidden
	}
	photoURL = strings.TrimSpace(photoURL)
	if photoURL != "" && !validPhotoURL(photoURL) {
		return "", domain.ErrInvalidPhotoURL
	}
	if s.photos == nil || s.userReader == nil {
		return "", errors.New("repositorio de fotos no configurado")
	}
	if _, err := s.userReader.FindByID(ctx, strings.TrimSpace(userID)); err != nil {
		return "", domain.ErrMemberNotFound
	}
	if err := s.photos.SetPhotoURL(ctx, strings.TrimSpace(userID), photoURL); err != nil {
		return "", err
	}
	return photoURL, nil
}

func validPhotoURL(photoURL string) bool {
	u, err := url.ParseRequestURI(photoURL)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != "" && len(photoURL) <= 2048
}

func (s *Service) SearchUsers(ctx context.Context, query string, limit int) ([]domain.User, error) {
	return s.searchUsers(ctx, query, limit, false)
}

func (s *Service) searchUsers(ctx context.Context, query string, limit int, includeInactive bool) ([]domain.User, error) {
	if s.userReader == nil || (!includeInactive && strings.TrimSpace(query) == "") {
		return nil, domain.ErrIncompleteIdentity
	}
	// An unfiltered admin request returns the complete account list (M11).
	if includeInactive && strings.TrimSpace(query) == "" {
		return s.userReader.Search(ctx, "", 0, true)
	}
	if limit < 5 {
		limit = 5
	}
	if limit > 50 {
		limit = 50
	}
	return s.userReader.Search(ctx, strings.TrimSpace(query), limit, includeInactive)
}

func (s *Service) SearchAdminUsers(ctx context.Context, token, query string, limit int) ([]domain.User, error) {
	actor, err := s.CurrentUser(ctx, token)
	if err != nil {
		return nil, domain.ErrInvalidSession
	}
	if !strings.EqualFold(strings.TrimSpace(actor.Role), "admin") {
		return nil, domain.ErrForbidden
	}
	// Admins must see inactive accounts to reactivate them (contract M11).
	return s.searchUsers(ctx, query, limit, true)
}

func (s *Service) UpdateUserRole(ctx context.Context, token, targetUID, role string) error {
	if s.userReader == nil {
		return domain.ErrInvalidSession
	}
	actor, err := s.CurrentUser(ctx, token)
	if err != nil {
		return domain.ErrInvalidSession
	}
	if !strings.EqualFold(strings.TrimSpace(actor.Role), "admin") {
		return domain.ErrForbidden
	}
	targetUID = strings.TrimSpace(targetUID)
	role = strings.ToLower(strings.TrimSpace(role))
	if targetUID == "" || !allowedRoles[role] {
		if targetUID == "" {
			return domain.ErrIncompleteIdentity
		}
		return domain.ErrInvalidRole
	}
	if actor.FirebaseUID != "" && actor.FirebaseUID == targetUID {
		return domain.ErrSelfRoleChange
	}
	return s.userReader.UpdateRole(ctx, targetUID, role)
}

func (s *Service) Logout(ctx context.Context, token string) error {
	if s.sessions == nil {
		return domain.ErrInvalidSession
	}
	return s.sessions.Revoke(ctx, hashToken(token))
}

func (s *Service) RequestPasswordRecovery(ctx context.Context, email string) error {
	if s.recovery == nil || s.userReader == nil {
		return nil
	}
	user, err := s.userReader.FindByEmail(ctx, strings.TrimSpace(strings.ToLower(email)))
	if err != nil {
		return nil
	} // Deliberately indistinguishable to callers.
	plain, err := randomToken()
	if err != nil {
		return err
	}
	return s.recovery.CreateRecovery(ctx, user.ID, hashToken(plain))
}

func (s *Service) ResetPassword(ctx context.Context, token, password string) error {
	if s.recovery == nil || s.userReader == nil || len(password) < 8 {
		return domain.ErrInvalidRecoveryToken
	}
	id, err := s.recovery.Consume(ctx, hashToken(token))
	if err != nil {
		return domain.ErrInvalidRecoveryToken
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	// A password reset ends every session that was opened with the old credentials.
	// Revoke first: if this fails, the password is unchanged and nothing is half-applied.
	if s.sessions != nil {
		if err := s.sessions.RevokeAllForUser(ctx, id); err != nil {
			return err
		}
	}
	return s.userReader.SetPassword(ctx, id, string(hash))
}

// ListLinkRequests is Admin-only: pending and resolved account-link nominations.
func (s *Service) ListLinkRequests(ctx context.Context, token, status string) ([]domain.LinkRequest, error) {
	if _, err := s.requireAdmin(ctx, token); err != nil {
		return nil, err
	}
	if s.links == nil {
		return nil, errors.New("solicitudes de vinculación no configuradas")
	}
	return s.links.ListLinkRequests(ctx, status)
}

// ResolveLinkRequest is Admin-only: approving merges the applicant's identity into
// the imported account; rejecting just closes the request.
func (s *Service) ResolveLinkRequest(ctx context.Context, token, id, status, observation string) (domain.LinkRequest, error) {
	actor, err := s.requireAdmin(ctx, token)
	if err != nil {
		return domain.LinkRequest{}, err
	}
	status, observation, id = strings.TrimSpace(status), strings.TrimSpace(observation), strings.TrimSpace(id)
	if (status != domain.LinkRequestApproved && status != domain.LinkRequestRejected) || observation == "" {
		return domain.LinkRequest{}, domain.ErrInvalidLinkStatus
	}
	if s.links == nil {
		return domain.LinkRequest{}, errors.New("solicitudes de vinculación no configuradas")
	}
	return s.links.ResolveLinkRequest(ctx, id, status, observation, actor.ID)
}

func (s *Service) requireAdmin(ctx context.Context, token string) (domain.User, error) {
	actor, err := s.CurrentUser(ctx, token)
	if err != nil {
		return domain.User{}, err
	}
	if !strings.EqualFold(strings.TrimSpace(actor.Role), "admin") {
		return domain.User{}, domain.ErrForbidden
	}
	return actor, nil
}

// PurgeExpiredCredentials deletes sessions and recovery tokens that can no longer be used.
func (s *Service) PurgeExpiredCredentials(ctx context.Context) error {
	if s.sessions != nil {
		if err := s.sessions.DeleteExpiredSessions(ctx); err != nil {
			return err
		}
	}
	if s.recovery != nil {
		return s.recovery.DeleteExpiredRecoveries(ctx)
	}
	return nil
}

func randomToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}
