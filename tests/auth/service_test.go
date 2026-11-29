package auth_test

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"testing"

	application "github.com/galash-uptc/backend/internal/application/auth"
	"github.com/galash-uptc/backend/internal/domain"
	"golang.org/x/crypto/bcrypt"
)

type identityVerifier struct {
	identity domain.Identity
	err      error
}

func (v identityVerifier) Verify(context.Context, string) (domain.Identity, error) {
	return v.identity, v.err
}

type repository struct {
	user                 domain.User
	upsertedUser         domain.User
	createdHash          string
	revokedHash          string
	revoked              map[string]bool
	revokedAllUserID     string
	sessionsPurged       bool
	recoveriesPurged     bool
	sessionID            string
	findErr              error
	findUIDErr           error
	findEmailErr         error
	recoveryHash         string
	recoveryUserID       string
	consumedRecoveryHash string
	recoveryConsumed     bool
	recoveryConsumeErr   error
	passwordHash         string
	updatedUID           string
	updatedRole          string
	updateRoleErr        error
	searchQuery          string
	searchLimit          int
	searchInactive       bool
	searchUsers          []domain.User
	searchErr            error
	photoUserID          string
}

func (r *repository) SetPhotoURL(_ context.Context, userID, photoURL string) error {
	r.photoUserID, r.user.PhotoURL = userID, photoURL
	return nil
}

func (r *repository) Upsert(_ context.Context, user domain.User) (string, error) {
	r.upsertedUser = user
	return r.user.ID, nil
}
func (r *repository) FindByID(context.Context, string) (domain.User, error) {
	if r.findErr != nil {
		return domain.User{}, r.findErr
	}
	return r.user, nil
}

func (r *repository) FindByEmail(context.Context, string) (domain.User, error) {
	if r.findEmailErr != nil {
		return domain.User{}, r.findEmailErr
	}
	return r.user, nil
}

func (r *repository) FindByFirebaseUID(context.Context, string) (domain.User, error) {
	if r.findUIDErr != nil {
		return domain.User{}, r.findUIDErr
	}
	return r.user, nil
}

func (r *repository) SetPassword(_ context.Context, _ string, hash string) error {
	r.passwordHash = hash
	return nil
}
func (r *repository) Search(_ context.Context, query string, limit int, includeInactive bool) ([]domain.User, error) {
	r.searchQuery, r.searchLimit, r.searchInactive = query, limit, includeInactive
	if r.searchErr != nil {
		return nil, r.searchErr
	}
	if r.searchUsers != nil {
		return r.searchUsers, nil
	}
	return []domain.User{r.user}, nil
}
func (r *repository) UpdateRole(_ context.Context, uid, role string) error {
	r.updatedUID, r.updatedRole = uid, role
	return r.updateRoleErr
}

func (r *repository) Create(_ context.Context, userID, tokenHash string) error {
	if userID != r.user.ID {
		return errors.New("unexpected user")
	}
	r.createdHash = tokenHash
	r.sessionID = userID
	return nil
}
func (r *repository) FindUserID(_ context.Context, tokenHash string) (string, error) {
	if r.findErr != nil || tokenHash == "" || tokenHash != r.createdHash || tokenHash == r.revokedHash || r.revoked[tokenHash] {
		return "", errors.New("session not found")
	}
	return r.sessionID, nil
}
func (r *repository) Revoke(_ context.Context, tokenHash string) error {
	r.revokedHash = tokenHash
	r.markRevoked(tokenHash)
	return nil
}

func (r *repository) RevokeAllForUser(_ context.Context, userID string) error {
	r.revokedAllUserID = userID
	r.markRevoked(r.createdHash)
	return nil
}

func (r *repository) DeleteExpiredSessions(context.Context) error {
	r.sessionsPurged = true
	return nil
}

func (r *repository) DeleteExpiredRecoveries(context.Context) error {
	r.recoveriesPurged = true
	return nil
}

func (r *repository) markRevoked(tokenHash string) {
	if r.revoked == nil {
		r.revoked = map[string]bool{}
	}
	r.revoked[tokenHash] = true
}

// sessionHash mirrors the server-side hashing so tests can assert on stored hashes.
func sessionHash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func (r *repository) CreateRecovery(_ context.Context, userID, tokenHash string) error {
	r.recoveryUserID = userID
	r.recoveryHash = tokenHash
	return nil
}

func (r *repository) Consume(_ context.Context, tokenHash string) (string, error) {
	if r.recoveryConsumeErr != nil || tokenHash == "" || r.recoveryConsumed || (r.recoveryHash != "" && tokenHash != r.recoveryHash) {
		return "", errors.New("recovery token not found, expired, or already used")
	}
	r.recoveryHash = tokenHash
	r.consumedRecoveryHash = tokenHash
	r.recoveryConsumed = true
	return r.recoveryUserID, nil
}

func validRegistration() application.RegisterCommand {
	return application.RegisterCommand{
		Name: "Ana", LastName: "Pérez", DocumentType: "CC", DocumentNumber: "123",
		Email: "ana@example.com", BirthDate: "2001-05-20", Phone: "3001234567",
	}
}

func TestRegisterPersistsIdentityFields(t *testing.T) {
	repository := &repository{user: domain.User{ID: "user-id"}}
	service := application.NewService(identityVerifier{identity: domain.Identity{UID: "firebase-id", Email: "ana@example.com"}}, repository)

	result, err := service.Register(context.Background(), "firebase-token", validRegistration())
	if err != nil || result.ID != "user-id" {
		t.Fatalf("Register() result=%+v error=%v", result, err)
	}
	want := domain.User{
		FirebaseUID: "firebase-id", Name: "Ana", LastName: "Pérez", Email: "ana@example.com",
		DocumentType: "CC", DocumentNumber: "123", BirthDate: "2001-05-20", Phone: "3001234567", Status: "activo",
	}
	if repository.upsertedUser != want {
		t.Fatalf("Upsert() user=%+v, want %+v", repository.upsertedUser, want)
	}
}

func TestRegisterRejectsInvalidInput(t *testing.T) {
	identity := identityVerifier{identity: domain.Identity{UID: "firebase-id", Email: "ana@example.com"}}
	inputs := []struct {
		name   string
		change func(*application.RegisterCommand)
	}{
		{"missing name", func(c *application.RegisterCommand) { c.Name = "" }},
		{"missing last name", func(c *application.RegisterCommand) { c.LastName = "" }},
		{"email mismatch", func(c *application.RegisterCommand) { c.Email = "other@example.com" }},
	}
	for _, input := range inputs {
		t.Run(input.name, func(t *testing.T) {
			command := validRegistration()
			input.change(&command)
			_, err := application.NewService(identity, &repository{user: domain.User{ID: "user-id"}}).Register(context.Background(), "token", command)
			if !errors.Is(err, domain.ErrInvalidSignup) {
				t.Fatalf("Register() error=%v, want ErrInvalidSignup", err)
			}
		})
	}
}

func TestRegisterRejectsMissingProfileFields(t *testing.T) {
	identity := identityVerifier{identity: domain.Identity{UID: "firebase-id", Email: "ana@example.com"}}
	inputs := []struct {
		name   string
		change func(*application.RegisterCommand)
	}{
		{"missing document type", func(c *application.RegisterCommand) { c.DocumentType = "" }},
		{"missing document number", func(c *application.RegisterCommand) { c.DocumentNumber = "" }},
		{"missing email", func(c *application.RegisterCommand) { c.Email = "" }},
		{"missing phone", func(c *application.RegisterCommand) { c.Phone = " " }},
		{"missing birth date", func(c *application.RegisterCommand) { c.BirthDate = "" }},
		{"invalid birth date", func(c *application.RegisterCommand) { c.BirthDate = "20/05/2001" }},
	}
	for _, input := range inputs {
		t.Run(input.name, func(t *testing.T) {
			repository := &repository{user: domain.User{ID: "user-id"}}
			command := validRegistration()
			input.change(&command)

			_, err := application.NewService(identity, repository).Register(context.Background(), "token", command)
			if !errors.Is(err, domain.ErrInvalidSignup) {
				t.Fatalf("Register() error=%v, want ErrInvalidSignup", err)
			}
			if repository.upsertedUser != (domain.User{}) {
				t.Fatalf("invalid registration was persisted: %+v", repository.upsertedUser)
			}
		})
	}
}

func TestRegisterRejectsInvalidFirebaseToken(t *testing.T) {
	_, err := application.NewService(identityVerifier{err: errors.New("invalid token")}, &repository{}).
		Register(context.Background(), "bad-token", validRegistration())
	if !errors.Is(err, domain.ErrInvalidIdentity) {
		t.Fatalf("Register() error=%v, want ErrInvalidIdentity", err)
	}
}

func TestLoginCreatesHashedOpaqueSession(t *testing.T) {
	repository := &repository{user: domain.User{ID: "user-id", Email: "ana@example.com", Status: "activo"}}
	service := application.NewService(identityVerifier{identity: domain.Identity{UID: "firebase-id", Email: "ana@example.com"}}, repository)

	result, err := service.Login(context.Background(), "firebase-token")
	if err != nil || result.Token == "" {
		t.Fatalf("Login() result=%+v error=%v", result, err)
	}
	if repository.createdHash == "" || repository.createdHash == result.Token {
		t.Fatalf("session token was not stored as a hash: %q", repository.createdHash)
	}
}

func TestLoginRejectsInvalidAndInactiveUsers(t *testing.T) {
	tests := []struct {
		name     string
		verifier identityVerifier
		user     domain.User
		want     error
	}{
		{"invalid token", identityVerifier{err: errors.New("invalid")}, domain.User{}, domain.ErrInvalidCredentials},
		{"inactive user", identityVerifier{identity: domain.Identity{UID: "uid", Email: "ana@example.com"}}, domain.User{ID: "id", Status: "inactivo"}, domain.ErrInactiveUser},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repository := &repository{user: test.user}
			_, err := application.NewService(test.verifier, repository).Login(context.Background(), "token")
			if !errors.Is(err, test.want) {
				t.Fatalf("Login() error=%v, want %v", err, test.want)
			}
		})
	}
}

func TestLoginRejectsUnregisteredFirebaseUserWithoutUpsert(t *testing.T) {
	repository := &repository{findUIDErr: errors.New("user not found")}
	service := application.NewService(identityVerifier{identity: domain.Identity{UID: "firebase-id", Email: "ana@example.com"}}, repository)

	_, err := service.Login(context.Background(), "firebase-token")
	if !errors.Is(err, domain.ErrUserNotRegistered) {
		t.Fatalf("Login() error=%v, want ErrUserNotRegistered", err)
	}
	if repository.upsertedUser != (domain.User{}) {
		t.Fatalf("unregistered identity was upserted: %+v", repository.upsertedUser)
	}
	if repository.createdHash != "" {
		t.Fatal("session was created for an unregistered identity")
	}
}

func TestCurrentUserAndLogoutUseSessionHash(t *testing.T) {
	sessionRepo := &repository{user: domain.User{ID: "user-id", Name: "Ana", Status: "activo"}, sessionID: "user-id", createdHash: "session-hash"}
	service := application.NewService(identityVerifier{}, sessionRepo)

	// Use a token whose hash is accepted by the fake repository through a login-created session.
	loginRepository := &repository{user: sessionRepo.user}
	loginService := application.NewService(identityVerifier{identity: domain.Identity{UID: "uid", Email: "ana@example.com"}}, loginRepository)
	login, err := loginService.Login(context.Background(), "firebase-token")
	if err != nil {
		t.Fatal(err)
	}
	sessionRepo.createdHash = loginRepository.createdHash

	user, err := service.CurrentUser(context.Background(), login.Token)
	if err != nil || user.ID != "user-id" {
		t.Fatalf("CurrentUser() user=%+v error=%v", user, err)
	}
	if err := service.Logout(context.Background(), login.Token); err != nil {
		t.Fatal(err)
	}
	if sessionRepo.revokedHash == "" {
		t.Fatal("Logout() did not revoke session")
	}
}

func TestLogoutInvalidatesCurrentUserSession(t *testing.T) {
	repository := &repository{user: domain.User{ID: "user-id", Name: "Ana", Status: "activo"}}
	service := application.NewService(identityVerifier{identity: domain.Identity{UID: "uid", Email: "ana@example.com"}}, repository)

	login, err := service.Login(context.Background(), "firebase-token")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.CurrentUser(context.Background(), login.Token); err != nil {
		t.Fatalf("CurrentUser() before logout error=%v", err)
	}
	if err := service.Logout(context.Background(), login.Token); err != nil {
		t.Fatal(err)
	}
	if _, err := service.CurrentUser(context.Background(), login.Token); !errors.Is(err, domain.ErrInvalidSession) {
		t.Fatalf("CurrentUser() after logout error=%v, want ErrInvalidSession", err)
	}
}

func TestRequestPasswordRecoveryDoesNotRevealUnknownEmail(t *testing.T) {
	known := &repository{user: domain.User{ID: "user-id", Email: "ana@example.com"}}
	unknown := &repository{findEmailErr: errors.New("user not found")}

	knownErr := application.NewService(identityVerifier{}, known).RequestPasswordRecovery(context.Background(), "ana@example.com")
	unknownErr := application.NewService(identityVerifier{}, unknown).RequestPasswordRecovery(context.Background(), "missing@example.com")
	if knownErr != nil || unknownErr != nil {
		t.Fatalf("public recovery errors differ: known=%v unknown=%v", knownErr, unknownErr)
	}
	if known.recoveryUserID != "user-id" || known.recoveryHash == "" || known.recoveryHash == "ana@example.com" {
		t.Fatalf("recovery token was not stored as a hash for the matching user: %+v", known)
	}
	if unknown.recoveryHash != "" {
		t.Fatal("unknown email unexpectedly created a recovery token")
	}
}

func TestResetPasswordHashesPasswordAndConsumesTokenOnce(t *testing.T) {
	repository := &repository{recoveryUserID: "user-id"}
	service := application.NewService(identityVerifier{}, repository)

	if err := service.ResetPassword(context.Background(), "recovery-token", "new-password-123"); err != nil {
		t.Fatalf("ResetPassword() error=%v", err)
	}
	if repository.consumedRecoveryHash == "" || repository.consumedRecoveryHash == "recovery-token" {
		t.Fatal("recovery token was not passed to the repository as a hash")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(repository.passwordHash), []byte("new-password-123")); err != nil {
		t.Fatalf("stored password is not a bcrypt hash: %v", err)
	}
	if err := service.ResetPassword(context.Background(), "recovery-token", "new-password-123"); !errors.Is(err, domain.ErrInvalidRecoveryToken) {
		t.Fatalf("second ResetPassword() error=%v, want ErrInvalidRecoveryToken", err)
	}
}

func TestResetPasswordRevokesAllUserSessions(t *testing.T) {
	repository := &repository{recoveryUserID: "user-id"}
	service := application.NewService(identityVerifier{}, repository)

	if err := service.ResetPassword(context.Background(), "recovery-token", "new-password-123"); err != nil {
		t.Fatalf("ResetPassword() error=%v", err)
	}
	if repository.revokedAllUserID != "user-id" {
		t.Fatalf("sessions revoked for %q, want user-id", repository.revokedAllUserID)
	}
}

func TestPurgeExpiredCredentialsRemovesSessionsAndRecoveryTokens(t *testing.T) {
	repository := &repository{}
	if err := application.NewService(identityVerifier{}, repository).PurgeExpiredCredentials(context.Background()); err != nil {
		t.Fatalf("PurgeExpiredCredentials() error=%v", err)
	}
	if !repository.sessionsPurged || !repository.recoveriesPurged {
		t.Fatalf("purge flags sessions=%v recoveries=%v, want both true", repository.sessionsPurged, repository.recoveriesPurged)
	}
}

func TestResetPasswordRejectsShortPasswordAndInvalidToken(t *testing.T) {
	t.Run("short password", func(t *testing.T) {
		repository := &repository{recoveryUserID: "user-id"}
		err := application.NewService(identityVerifier{}, repository).ResetPassword(context.Background(), "recovery-token", "short")
		if !errors.Is(err, domain.ErrInvalidRecoveryToken) {
			t.Fatalf("ResetPassword() error=%v, want ErrInvalidRecoveryToken", err)
		}
		if repository.recoveryConsumed {
			t.Fatal("short password consumed the recovery token")
		}
	})

	t.Run("repository rejects token", func(t *testing.T) {
		repository := &repository{recoveryConsumeErr: errors.New("token unavailable")}
		err := application.NewService(identityVerifier{}, repository).ResetPassword(context.Background(), "expired-token", "new-password-123")
		if !errors.Is(err, domain.ErrInvalidRecoveryToken) {
			t.Fatalf("ResetPassword() error=%v, want ErrInvalidRecoveryToken", err)
		}
	})
}

func TestUpdateUserRoleRequiresAdminAndUsesTargetUID(t *testing.T) {
	repository := &repository{user: domain.User{ID: "admin-id", FirebaseUID: "admin-uid", Role: "Admin", Status: "activo"}}
	service := application.NewService(identityVerifier{identity: domain.Identity{UID: "admin-uid", Email: "admin@example.com"}}, repository)
	login, err := service.Login(context.Background(), "firebase-token")
	if err != nil {
		t.Fatal(err)
	}
	if err := service.UpdateUserRole(context.Background(), login.Token, "target-uid", "profesor"); err != nil {
		t.Fatalf("UpdateUserRole() error=%v", err)
	}
	if repository.updatedUID != "target-uid" || repository.updatedRole != "profesor" {
		t.Fatalf("updated target=%q role=%q", repository.updatedUID, repository.updatedRole)
	}
	if err := service.UpdateUserRole(context.Background(), login.Token, "target-uid", "Docente"); err != nil || repository.updatedRole != "docente" {
		t.Fatalf("contract role docente: error=%v role=%q", err, repository.updatedRole)
	}
	if err := service.UpdateUserRole(context.Background(), login.Token, "admin-uid", "profesor"); !errors.Is(err, domain.ErrSelfRoleChange) {
		t.Fatalf("self role change error=%v", err)
	}
}

func TestUpdateUserRoleRejectsNonAdminAndInvalidRequests(t *testing.T) {
	tests := []struct {
		name    string
		actor   domain.User
		target  string
		role    string
		wantErr error
	}{
		{
			name:    "non-admin actor",
			actor:   domain.User{ID: "user-id", FirebaseUID: "user-uid", Role: "estudiante", Status: "activo"},
			target:  "target-uid",
			role:    "profesor",
			wantErr: domain.ErrForbidden,
		},
		{
			name:    "missing target uid",
			actor:   domain.User{ID: "admin-id", FirebaseUID: "admin-uid", Role: "admin", Status: "activo"},
			role:    "profesor",
			wantErr: domain.ErrIncompleteIdentity,
		},
		{
			name:    "unsupported role",
			actor:   domain.User{ID: "admin-id", FirebaseUID: "admin-uid", Role: "admin", Status: "activo"},
			target:  "target-uid",
			role:    "coordinador",
			wantErr: domain.ErrInvalidRole,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repository := &repository{user: test.actor}
			service := application.NewService(identityVerifier{identity: domain.Identity{UID: test.actor.FirebaseUID, Email: "user@example.com"}}, repository)
			login, err := service.Login(context.Background(), "firebase-token")
			if err != nil {
				t.Fatal(err)
			}
			if err := service.UpdateUserRole(context.Background(), login.Token, test.target, test.role); !errors.Is(err, test.wantErr) {
				t.Fatalf("UpdateUserRole() error=%v, want %v", err, test.wantErr)
			}
			if repository.updatedUID != "" {
				t.Fatalf("invalid role update reached repository for UID %q", repository.updatedUID)
			}
		})
	}
}

func TestSearchUsersRequiresQueryAndBoundsLimit(t *testing.T) {
	repository := &repository{user: domain.User{ID: "user-id"}}
	service := application.NewService(identityVerifier{}, repository)

	if _, err := service.SearchUsers(context.Background(), "  ", 10); !errors.Is(err, domain.ErrIncompleteIdentity) {
		t.Fatalf("SearchUsers() with blank query error=%v, want ErrIncompleteIdentity", err)
	}
	if _, err := service.SearchUsers(context.Background(), " ana ", 1); err != nil {
		t.Fatalf("SearchUsers() error=%v", err)
	}
	if repository.searchQuery != "ana" || repository.searchLimit != 5 {
		t.Fatalf("Search() query=%q limit=%d, want query ana and minimum limit 5", repository.searchQuery, repository.searchLimit)
	}
	if _, err := service.SearchUsers(context.Background(), "ana", 100); err != nil {
		t.Fatalf("SearchUsers() with large limit error=%v", err)
	}
	if repository.searchLimit != 50 {
		t.Fatalf("Search() limit=%d, want maximum limit 50", repository.searchLimit)
	}
}

func TestRegisterStoresOptionalStudentCode(t *testing.T) {
	repository := &repository{user: domain.User{ID: "user-id"}}
	command := validRegistration()
	command.StudentCode = " 202312345 "
	_, err := application.NewService(identityVerifier{identity: domain.Identity{UID: "firebase-id", Email: "ana@example.com"}}, repository).
		Register(context.Background(), "token", command)
	if err != nil || repository.upsertedUser.StudentCode != "202312345" {
		t.Fatalf("Register() error=%v student code=%q", err, repository.upsertedUser.StudentCode)
	}
}

func TestRegisterValidatesAndNormalizesOptionalInstitutionalEmail(t *testing.T) {
	t.Run("accepts and lowercases @uptc.edu.co with external Google account", func(t *testing.T) {
		repo := &repository{user: domain.User{ID: "user-id"}}
		command := validRegistration()
		command.Email = "ana.personal@gmail.com"
		command.InstitutionalEmail = " Ana.Perez05@UPTC.EDU.CO "
		_, err := application.NewService(identityVerifier{identity: domain.Identity{UID: "firebase-id", Email: "ana.personal@gmail.com"}}, repo).
			Register(context.Background(), "token", command)
		if err != nil {
			t.Fatalf("Register() error=%v", err)
		}
		if repo.upsertedUser.Email != "ana.personal@gmail.com" || repo.upsertedUser.InstitutionalEmail != "ana.perez05@uptc.edu.co" {
			t.Fatalf("saved emails email=%q institutional=%q", repo.upsertedUser.Email, repo.upsertedUser.InstitutionalEmail)
		}
	})

	t.Run("rejects non-UPTC institutional email", func(t *testing.T) {
		for _, bad := range []string{"ana@gmail.com", "ana@mail.uptc.edu.co", "ana..perez@uptc.edu.co", "@uptc.edu.co", "not-an-email"} {
			repo := &repository{user: domain.User{ID: "user-id"}}
			command := validRegistration()
			command.InstitutionalEmail = bad
			_, err := application.NewService(identityVerifier{identity: domain.Identity{UID: "firebase-id", Email: "ana@example.com"}}, repo).
				Register(context.Background(), "token", command)
			if !errors.Is(err, domain.ErrInvalidSignup) {
				t.Fatalf("institutional email %q: error=%v, want ErrInvalidSignup", bad, err)
			}
			if repo.upsertedUser != (domain.User{}) {
				t.Fatalf("invalid institutional email %q was persisted", bad)
			}
		}
	})

	t.Run("auto-fills institutional email when Google token already uses @uptc.edu.co", func(t *testing.T) {
		repo := &repository{user: domain.User{ID: "user-id"}}
		command := validRegistration()
		command.Email = "Ana.Perez@UPTC.EDU.CO"
		_, err := application.NewService(identityVerifier{identity: domain.Identity{UID: "firebase-id", Email: "ana.perez@uptc.edu.co"}}, repo).
			Register(context.Background(), "token", command)
		if err != nil || repo.upsertedUser.InstitutionalEmail != "ana.perez@uptc.edu.co" {
			t.Fatalf("Register() error=%v institutional=%q", err, repo.upsertedUser.InstitutionalEmail)
		}
	})
}
