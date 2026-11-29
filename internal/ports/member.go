package ports

import (
	"context"
	"github.com/galash-uptc/backend/internal/domain"
)

type MemberFilter struct {
	Query, Role, SeedbedID, Area string
	Limit                        int
}
type CreateMemberCommand struct {
	FirebaseUID, Name, LastName, Email, InstitutionalEmail, DocumentType, DocumentNumber, Role string
	Area, Formation, ORCID, CvLAC, GoogleScholar                                               string
	VisiblePublicly                                                                            bool
	SeedbedIDs                                                                                 []string
}
type UpdateMemberCommand struct {
	Name, LastName, Email, DocumentType, DocumentNumber, Role string
	InstitutionalEmail                                        *string // nil keeps, "" clears
	Area, Formation, ORCID                                    string
	CvLAC, GoogleScholar                                      *string // nil keeps the link, "" removes it
	VisiblePublicly                                           *bool
	SeedbedIDs                                                []string
}
type UpdateSelfCommand struct {
	Phone, BirthDate, InstitutionalEmail *string // nil keeps, "" clears
	Area, Formation, ORCID               *string
	CvLAC, GoogleScholar                 *string // nil keeps the link, "" removes it
	VisiblePublicly                      *bool
}

type MemberRepository interface {
	List(context.Context, MemberFilter) ([]domain.MemberProfile, error)
	Find(context.Context, string) (domain.MemberProfile, error)
	CreateMember(context.Context, CreateMemberCommand) (domain.MemberProfile, error)
	Update(context.Context, string, UpdateMemberCommand) (domain.MemberProfile, error)
	UpdateSelf(context.Context, string, UpdateSelfCommand) (domain.MemberProfile, error)
	SetStatus(context.Context, string, string) (domain.MemberProfile, error)
	Publications(context.Context, string) ([]domain.Publication, error)
}
