package auth_test

import (
	"context"
	"errors"
	"testing"

	application "github.com/galash-uptc/backend/internal/application/auth"
	"github.com/galash-uptc/backend/internal/domain"
)

type linkRepository struct {
	*importedRepository
	createdUserID     string
	createdImportedID string
	createdEmail      string
	createErr         error
	listedStatus      string
	listResult        []domain.LinkRequest
	resolvedID        string
	resolvedStatus    string
	resolvedObs       string
	resolvedBy        string
	resolveErr        error
}

func (r *linkRepository) CreateLinkRequest(_ context.Context, userID, importedID, institutionalEmail string) error {
	if r.createErr != nil {
		return r.createErr
	}
	r.createdUserID, r.createdImportedID, r.createdEmail = userID, importedID, institutionalEmail
	return nil
}

func (r *linkRepository) ListLinkRequests(_ context.Context, status string) ([]domain.LinkRequest, error) {
	r.listedStatus = status
	return r.listResult, nil
}

func (r *linkRepository) ResolveLinkRequest(_ context.Context, id, status, observation, resolverID string) (domain.LinkRequest, error) {
	if r.resolveErr != nil {
		return domain.LinkRequest{}, r.resolveErr
	}
	r.resolvedID, r.resolvedStatus, r.resolvedObs, r.resolvedBy = id, status, observation, resolverID
	return domain.LinkRequest{ID: id, Status: status, Observation: observation}, nil
}

func linkRegistration(linkID string) application.RegisterCommand {
	command := validRegistration()
	command.Email = "ana.personal@gmail.com"
	command.InstitutionalEmail = "ana.rojas05@uptc.edu.co"
	command.LinkID = linkID
	return command
}

func TestMatchImportedFallsBackToDeclaredInstitutionalEmail(t *testing.T) {
	repo := &importedRepository{repository: &repository{}, imported: sgiImported()}
	service := application.NewService(identityVerifier{identity: uptcIdentity("ana.personal@gmail.com", true)}, repo)

	got, err := service.MatchImported(context.Background(), "firebase-token", "ana.rojas05@uptc.edu.co")
	if err != nil || len(got) != 1 || got[0].ID != "u-ana" {
		t.Fatalf("MatchImported() matches=%+v error=%v, want u-ana", got, err)
	}
	for _, email := range []string{"", "no-es-correo", "ana.perez@uptc.edu.co", "ana.rojas05@gmail.com"} {
		got, err := service.MatchImported(context.Background(), "firebase-token", email)
		if err != nil || len(got) != 0 {
			t.Fatalf("MatchImported(%q) matches=%+v error=%v, want empty", email, got, err)
		}
	}
}

func TestRegisterFilesLinkRequestForDeclaredEmailMatch(t *testing.T) {
	repo := &linkRepository{importedRepository: &importedRepository{repository: &repository{user: domain.User{ID: "new-id"}}, imported: sgiImported()}}
	service := application.NewService(identityVerifier{identity: uptcIdentity("ana.personal@gmail.com", true)}, repo)

	result, err := service.Register(context.Background(), "firebase-token", linkRegistration("u-ana"))
	if err != nil || result.ID != "new-id" {
		t.Fatalf("Register() result=%+v error=%v", result, err)
	}
	if repo.createdUserID != "new-id" || repo.createdImportedID != "u-ana" || repo.createdEmail != "ana.rojas05@uptc.edu.co" {
		t.Fatalf("CreateLinkRequest() got (%q,%q,%q)", repo.createdUserID, repo.createdImportedID, repo.createdEmail)
	}
	if repo.claimedID != "" {
		t.Fatalf("ClaimImported() must not run for link_id, got %q", repo.claimedID)
	}
}

func TestRegisterRejectsLinkIdThatDoesNotMatchDeclaredEmail(t *testing.T) {
	for _, command := range []application.RegisterCommand{
		linkRegistration("u-lucia"),
		func() application.RegisterCommand { c := linkRegistration("u-ana"); c.InstitutionalEmail = ""; return c }(),
	} {
		repo := &linkRepository{importedRepository: &importedRepository{repository: &repository{user: domain.User{ID: "new-id"}}, imported: sgiImported()}}
		service := application.NewService(identityVerifier{identity: uptcIdentity("ana.personal@gmail.com", true)}, repo)
		if _, err := service.Register(context.Background(), "firebase-token", command); !errors.Is(err, domain.ErrClaimNotAllowed) {
			t.Fatalf("Register(link %q, inst %q) error=%v, want ErrClaimNotAllowed", command.LinkID, command.InstitutionalEmail, err)
		}
		if repo.createdImportedID != "" {
			t.Fatalf("CreateLinkRequest() must not run for an unoffered account, got %q", repo.createdImportedID)
		}
	}
}

func TestRegisterRejectsClaimAndLinkTogether(t *testing.T) {
	repo := &linkRepository{importedRepository: &importedRepository{repository: &repository{user: domain.User{ID: "new-id"}}, imported: sgiImported()}}
	service := application.NewService(identityVerifier{identity: uptcIdentity("ana.rojas05@uptc.edu.co", true)}, repo)
	command := claimRegistration("u-ana")
	command.LinkID = "u-ana"
	if _, err := service.Register(context.Background(), "firebase-token", command); !errors.Is(err, domain.ErrInvalidSignup) {
		t.Fatalf("Register() error=%v, want ErrInvalidSignup", err)
	}
}

func TestListLinkRequestsRequiresAdmin(t *testing.T) {
	repo := &linkRepository{importedRepository: &importedRepository{repository: &repository{
		user: domain.User{ID: "admin-id", Role: "admin", Status: "activo"}}, imported: sgiImported()}}
	service := application.NewService(identityVerifier{}, repo)
	repo.createdHash = sessionHash("session-token")
	repo.sessionID = "admin-id"
	repo.listResult = []domain.LinkRequest{{ID: "req-1", Status: "Radicada"}}

	list, err := service.ListLinkRequests(context.Background(), "session-token", "Radicada")
	if err != nil || repo.listedStatus != "Radicada" || list == nil {
		t.Fatalf("ListLinkRequests() list=%+v error=%v", list, err)
	}

	repo.user.Role = "estudiante"
	if _, err = service.ListLinkRequests(context.Background(), "session-token", ""); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("ListLinkRequests() as estudiante error=%v, want ErrForbidden", err)
	}
}

func TestResolveLinkRequestValidatesInputAndCallsRepo(t *testing.T) {
	repo := &linkRepository{importedRepository: &importedRepository{repository: &repository{
		user: domain.User{ID: "admin-id", Role: "admin", Status: "activo"}}, imported: sgiImported()}}
	service := application.NewService(identityVerifier{}, repo)
	repo.createdHash = sessionHash("session-token")
	repo.sessionID = "admin-id"

	for _, args := range [][2]string{{"En revisión", "ok"}, {"Aprobada", ""}, {"Aprobada", "  "}} {
		if _, err := service.ResolveLinkRequest(context.Background(), "session-token", "req-1", args[0], args[1]); !errors.Is(err, domain.ErrInvalidLinkStatus) {
			t.Fatalf("ResolveLinkRequest(%q,%q) error=%v, want ErrInvalidLinkStatus", args[0], args[1], err)
		}
	}

	resolved, err := service.ResolveLinkRequest(context.Background(), "session-token", "req-1", "Aprobada", "identidad confirmada")
	if err != nil || resolved.Status != "Aprobada" {
		t.Fatalf("ResolveLinkRequest() resolved=%+v error=%v", resolved, err)
	}
	if repo.resolvedID != "req-1" || repo.resolvedBy != "admin-id" || repo.resolvedObs != "identidad confirmada" {
		t.Fatalf("ResolveLinkRequest() repo got id=%q by=%q obs=%q", repo.resolvedID, repo.resolvedBy, repo.resolvedObs)
	}
}
