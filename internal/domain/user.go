package domain

import (
	"regexp"
	"strings"
)

var institutionalEmailPattern = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9._%+\-]*[a-z0-9])?@uptc\.edu\.co$`)

// NormalizeInstitutionalEmail validates and normalizes an optional @uptc.edu.co address.
// Blank input is valid and returns ("", true).
func NormalizeInstitutionalEmail(raw string) (string, bool) {
	value := strings.ToLower(strings.TrimSpace(raw))
	if value == "" {
		return "", true
	}
	if len(value) > 254 || strings.Contains(value, "..") || !institutionalEmailPattern.MatchString(value) {
		return "", false
	}
	return value, true
}

// User contiene únicamente los datos del usuario que el caso de uso necesita.
// Los detalles de Firebase y PostgreSQL permanecen fuera del dominio.
type User struct {
	ID                 string `json:"id"`
	FirebaseUID        string `json:"-"`
	Name               string `json:"name"`
	LastName           string `json:"last_name"`
	Email              string `json:"email"`
	InstitutionalEmail string `json:"institutional_email"`
	DocumentType       string `json:"document_type"`
	DocumentNumber     string `json:"document_number"`
	StudentCode        string `json:"student_code"`
	BirthDate          string `json:"birth_date"`
	Phone              string `json:"phone"`
	PhotoURL           string `json:"photo_url"`
	Role               string `json:"role"`
	Status             string `json:"status"`
}

// PublicProfile is the subset safe to expose in the public directory.
type PublicProfile struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	LastName string `json:"last_name"`
	Role     string `json:"role"`
}

type AdminProfile struct {
	ID                 string `json:"id"`
	FirebaseUID        string `json:"firebase_uid"`
	Name               string `json:"name"`
	LastName           string `json:"last_name"`
	Email              string `json:"email"`
	InstitutionalEmail string `json:"institutional_email"`
	DocumentType       string `json:"document_type"`
	DocumentNumber     string `json:"document_number"`
	Role               string `json:"role"`
	Status             string `json:"status"`
}

type Identity struct {
	UID           string
	Name          string
	Email         string
	EmailVerified bool
}
