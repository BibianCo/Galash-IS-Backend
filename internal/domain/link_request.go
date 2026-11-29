package domain

// LinkRequest is a user's nomination of an unclaimed imported SGI account,
// pending Admin approval (vinculación mediada).
type LinkRequest struct {
	ID                 string `json:"id"`
	UserID             string `json:"user_id"`
	UserName           string `json:"user_name"`
	UserEmail          string `json:"user_email"`
	ImportedID         string `json:"imported_id"`
	ImportedName       string `json:"imported_name"`
	ImportedRole       string `json:"imported_role"`
	InstitutionalEmail string `json:"institutional_email"`
	Status             string `json:"status"`
	Observation        string `json:"observation"`
	CreatedAt          string `json:"created_at"`
}

const (
	LinkRequestFiled    = "Radicada"
	LinkRequestApproved = "Aprobada"
	LinkRequestRejected = "Rechazada"
)
