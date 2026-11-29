package member_test

import (
	"context"
	"errors"
	"testing"

	memberapp "github.com/galash-uptc/backend/internal/application/member"
	"github.com/galash-uptc/backend/internal/domain"
	"github.com/galash-uptc/backend/internal/ports"
)

type fakeRepository struct {
	profile domain.MemberProfile
}

func (f *fakeRepository) List(context.Context, ports.MemberFilter) ([]domain.MemberProfile, error) {
	return []domain.MemberProfile{f.profile}, nil
}
func (f *fakeRepository) Find(context.Context, string) (domain.MemberProfile, error) {
	return f.profile, nil
}
func (f *fakeRepository) CreateMember(context.Context, ports.CreateMemberCommand) (domain.MemberProfile, error) {
	return f.profile, nil
}
func (f *fakeRepository) Update(context.Context, string, ports.UpdateMemberCommand) (domain.MemberProfile, error) {
	return f.profile, nil
}
func (f *fakeRepository) UpdateSelf(context.Context, string, ports.UpdateSelfCommand) (domain.MemberProfile, error) {
	return f.profile, nil
}
func (f *fakeRepository) SetStatus(context.Context, string, string) (domain.MemberProfile, error) {
	return f.profile, nil
}
func (f *fakeRepository) Publications(context.Context, string) ([]domain.Publication, error) {
	return nil, nil
}

func TestGetHidesPrivateProfileFromVisitors(t *testing.T) {
	s := memberapp.NewService(&fakeRepository{profile: domain.MemberProfile{
		ID:              "896ac946-b4d3-4527-887d-be37a655a748",
		Status:          "activo",
		VisiblePublicly: false,
	}})

	_, err := s.Get(context.Background(), "896ac946-b4d3-4527-887d-be37a655a748", false)
	if !errors.Is(err, domain.ErrMemberNotFound) {
		t.Fatalf("Get() error = %v, want ErrMemberNotFound", err)
	}
}

func TestMemberOperationsRejectMalformedIDsAsNotFound(t *testing.T) {
	s := memberapp.NewService(&fakeRepository{})
	ctx := context.Background()
	if _, err := s.Get(ctx, "not-a-uuid", false); !errors.Is(err, domain.ErrMemberNotFound) {
		t.Fatalf("Get() error = %v, want ErrMemberNotFound", err)
	}
	if _, err := s.Update(ctx, "not-a-uuid", memberapp.UpdateCommand{}); !errors.Is(err, domain.ErrInvalidMember) && !errors.Is(err, domain.ErrMemberNotFound) {
		t.Fatalf("Update() error = %v, want a controlled not-found validation error", err)
	}
	if _, err := s.SetStatus(ctx, "not-a-uuid", "activo"); !errors.Is(err, domain.ErrMemberNotFound) {
		t.Fatalf("SetStatus() error = %v, want ErrMemberNotFound", err)
	}
	if _, err := s.Publications(ctx, "not-a-uuid"); !errors.Is(err, domain.ErrMemberNotFound) {
		t.Fatalf("Publications() error = %v, want ErrMemberNotFound", err)
	}
}

func TestUpdateSelfValidatesProvidedFields(t *testing.T) {
	s := memberapp.NewService(&fakeRepository{})
	ctx := context.Background()
	bad := "not-a-date"
	if _, err := s.UpdateSelf(ctx, "896ac946-b4d3-4527-887d-be37a655a748", memberapp.UpdateSelfCommand{BirthDate: &bad}); !errors.Is(err, domain.ErrInvalidMember) {
		t.Fatalf("UpdateSelf() bad date error = %v, want ErrInvalidMember", err)
	}
	if _, err := s.UpdateSelf(ctx, "896ac946-b4d3-4527-887d-be37a655a748", memberapp.UpdateSelfCommand{CvLAC: &bad}); !errors.Is(err, domain.ErrInvalidMember) {
		t.Fatalf("UpdateSelf() bad cvlac error = %v, want ErrInvalidMember", err)
	}
	if _, err := s.UpdateSelf(ctx, "896ac946-b4d3-4527-887d-be37a655a748", memberapp.UpdateSelfCommand{GoogleScholar: &bad}); !errors.Is(err, domain.ErrInvalidMember) {
		t.Fatalf("UpdateSelf() bad scholar error = %v, want ErrInvalidMember", err)
	}
	if _, err := s.UpdateSelf(ctx, "not-a-uuid", memberapp.UpdateSelfCommand{}); !errors.Is(err, domain.ErrMemberNotFound) {
		t.Fatalf("UpdateSelf() error = %v, want ErrMemberNotFound", err)
	}
	ok := "https://orcid.org/0000-0002-1825-0097"
	date := "2001-05-20"
	uptc := " Ana.Perez@UPTC.EDU.CO "
	if _, err := s.UpdateSelf(ctx, "896ac946-b4d3-4527-887d-be37a655a748", memberapp.UpdateSelfCommand{ORCID: &ok, BirthDate: &date, InstitutionalEmail: &uptc}); err != nil {
		t.Fatalf("UpdateSelf() valid fields error = %v, want nil", err)
	}
	badEmail := "ana@gmail.com"
	if _, err := s.UpdateSelf(ctx, "896ac946-b4d3-4527-887d-be37a655a748", memberapp.UpdateSelfCommand{InstitutionalEmail: &badEmail}); !errors.Is(err, domain.ErrInvalidMember) {
		t.Fatalf("UpdateSelf() non-UPTC institutional email error = %v, want ErrInvalidMember", err)
	}
	empty := ""
	if _, err := s.UpdateSelf(ctx, "896ac946-b4d3-4527-887d-be37a655a748", memberapp.UpdateSelfCommand{InstitutionalEmail: &empty}); err != nil {
		t.Fatalf("UpdateSelf() clear institutional email error = %v, want nil", err)
	}
}

func TestGetHidesInstitutionalEmailFromPublicVisitors(t *testing.T) {
	s := memberapp.NewService(&fakeRepository{profile: domain.MemberProfile{
		ID:                 "896ac946-b4d3-4527-887d-be37a655a748",
		Status:             "activo",
		VisiblePublicly:    true,
		Email:              "ana@gmail.com",
		InstitutionalEmail: "ana.perez@uptc.edu.co",
	}})

	public, err := s.Get(context.Background(), "896ac946-b4d3-4527-887d-be37a655a748", false)
	if err != nil {
		t.Fatalf("Get(public) error = %v", err)
	}
	if public.Email != "" || public.InstitutionalEmail != "" {
		t.Fatalf("public profile leaked emails: email=%q institutional=%q", public.Email, public.InstitutionalEmail)
	}
	private, err := s.Get(context.Background(), "896ac946-b4d3-4527-887d-be37a655a748", true)
	if err != nil || private.InstitutionalEmail != "ana.perez@uptc.edu.co" {
		t.Fatalf("Get(private) error = %v institutional = %q", err, private.InstitutionalEmail)
	}
}
