package ports

import (
	"context"
	"time"

	"github.com/galash-uptc/backend/internal/domain"
)

type IdentityVerifier interface {
	Verify(ctx context.Context, token string) (domain.Identity, error)
}

type UserRepository interface {
	Upsert(ctx context.Context, user domain.User) (string, error)
}

type UserReader interface {
	FindByID(ctx context.Context, id string) (domain.User, error)
	FindByEmail(ctx context.Context, email string) (domain.User, error)
	FindByFirebaseUID(ctx context.Context, uid string) (domain.User, error)
	SetPassword(ctx context.Context, id string, passwordHash string) error
	Search(ctx context.Context, query string, limit int, includeInactive bool) ([]domain.User, error)
	UpdateRole(ctx context.Context, firebaseUID string, role string) error
}

// ProfilePhotoWriter is separate from UserReader so existing readers need not implement it.
// ImportedUserRepository manages accounts imported from SGI UPTC that nobody has claimed yet.
type ImportedUserRepository interface {
	ListImported(ctx context.Context) ([]domain.User, error)
	ClaimImported(ctx context.Context, id string, user domain.User) (string, error)
}

// LinkRequestRepository stores account-link nominations and resolves them; approving
// merges the applicant's identity into the imported account inside one transaction.
type LinkRequestRepository interface {
	CreateLinkRequest(ctx context.Context, userID, importedID, institutionalEmail string) error
	ListLinkRequests(ctx context.Context, status string) ([]domain.LinkRequest, error)
	ResolveLinkRequest(ctx context.Context, id, status, observation, resolverID string) (domain.LinkRequest, error)
}

type ProfilePhotoWriter interface {
	SetPhotoURL(ctx context.Context, userID, photoURL string) error
}

type SessionRepository interface {
	Create(ctx context.Context, userID string, tokenHash string) error
	FindUserID(ctx context.Context, tokenHash string) (string, error)
	Revoke(ctx context.Context, tokenHash string) error
	RevokeAllForUser(ctx context.Context, userID string) error
	DeleteExpiredSessions(ctx context.Context) error
}

type RecoveryTokenRepository interface {
	CreateRecovery(ctx context.Context, userID string, tokenHash string) error
	Consume(ctx context.Context, tokenHash string) (string, error)
	DeleteExpiredRecoveries(ctx context.Context) error
}

type HealthChecker interface {
	Ping(ctx context.Context) error
}

type SeedbedRepository interface {
	Create(ctx context.Context, seedbed domain.Seedbed) (domain.Seedbed, error)
	List(ctx context.Context, query, researchLine string, page, pageSize int, includePrivate bool) ([]domain.Seedbed, error)
	Find(ctx context.Context, id string) (domain.Seedbed, error)
	Space(ctx context.Context, id string) (domain.SeedbedSpace, error)
	Update(ctx context.Context, id string, seedbed domain.Seedbed) (domain.Seedbed, error)
	SetVisibility(ctx context.Context, id, status string) (domain.Seedbed, error)
	ListMembers(ctx context.Context, id string, includeHistory bool) ([]domain.SeedbedMember, error)
	AddMember(ctx context.Context, seedbedID, userID string) error
	RemoveMember(ctx context.Context, seedbedID, userID string) error
	ManagedSeedbeds(ctx context.Context, userID string) ([]string, error)
	SetDelegates(ctx context.Context, seedbedID string, userIDs []string) error
}

type EventRepository interface {
	List(ctx context.Context, eventType, status string, from, to *time.Time) ([]domain.Event, error)
	Create(ctx context.Context, event domain.Event) (domain.Event, error)
	Find(ctx context.Context, id string) (domain.Event, error)
	Update(ctx context.Context, id string, event domain.Event) (domain.Event, error)
	SetStatus(ctx context.Context, id, status string) (domain.Event, error)
	HasConflict(ctx context.Context, event domain.Event, excludeID string) (bool, error)
}

type InternalCalendarRepository interface {
	List(ctx context.Context, actorID, role, seedbedID string, from, to *time.Time) ([]domain.InternalCalendarEvent, error)
	Find(ctx context.Context, actorID, role, id string) (domain.InternalCalendarEvent, error)
	Create(ctx context.Context, event domain.InternalCalendarEvent) (domain.InternalCalendarEvent, error)
	Update(ctx context.Context, event domain.InternalCalendarEvent) (domain.InternalCalendarEvent, error)
	Cancel(ctx context.Context, id, actorID string) (domain.InternalCalendarEvent, error)
	CanManage(ctx context.Context, event domain.InternalCalendarEvent, actorID, role string) (bool, error)
	HasConflict(ctx context.Context, event domain.InternalCalendarEvent, excludeID string) (bool, error)
}

type ContentPageRepository interface {
	List(ctx context.Context, includeDrafts bool) ([]domain.ContentPage, error)
	FindBySlug(ctx context.Context, slug string) (domain.ContentPage, error)
	Find(ctx context.Context, id string) (domain.ContentPage, error)
	Create(ctx context.Context, page domain.ContentPage) (domain.ContentPage, error)
	Update(ctx context.Context, id string, title, content, slug string) (domain.ContentPage, error)
	Publish(ctx context.Context, id string) (domain.ContentPage, error)
}
