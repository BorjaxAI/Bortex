package db

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

var (
	ErrTenantInvalid = errors.New("invalid tenant")
	ErrTenantTaken   = errors.New("a tenant with this key already exists")
)

const TenantKeyMaxChars = 128

// Tenant is a registry entry. It is deliberately not tied to a user yet:
// authentication remains the legacy single-operator flow until provisioning
// and external identity ownership are defined.
type Tenant struct {
	ID        int64     `json:"id"`
	Key       string    `json:"key"`
	Name      string    `json:"name"`
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func validTenantKey(key string) error {
	if key == "" {
		return fmt.Errorf("%w: key is required", ErrTenantInvalid)
	}
	if !utf8.ValidString(key) || utf8.RuneCountInString(key) > TenantKeyMaxChars || strings.IndexFunc(key, unicode.IsControl) >= 0 {
		return fmt.Errorf("%w: key must be at most %d characters and contain no control characters", ErrTenantInvalid, TenantKeyMaxChars)
	}
	return nil
}

const tenantCols = `id, tenant_key, name, active, created_at, updated_at`

func scanTenant(row interface{ Scan(...any) error }) (*Tenant, error) {
	var t Tenant
	if err := row.Scan(&t.ID, &t.Key, &t.Name, &t.Active, &t.CreatedAt, &t.UpdatedAt); err != nil {
		return nil, err
	}
	return &t, nil
}

// CreateTenant creates a registry entry. Keys are exact, opaque tenant
// principals and are never inferred from usernames or provider email.
func (d *DB) CreateTenant(key, name string) (*Tenant, error) {
	key = strings.TrimSpace(key)
	if err := validTenantKey(key); err != nil {
		return nil, err
	}
	t, err := scanTenant(d.QueryRow(`INSERT INTO tenants (tenant_key, name) VALUES ($1, $2) RETURNING `+tenantCols, key, name))
	if userUniqueViolation(err, "tenants_key_unique") {
		return nil, ErrTenantTaken
	}
	return t, err
}

// GetTenantByKey returns nil when no tenant has key.
func (d *DB) GetTenantByKey(key string) (*Tenant, error) {
	t, err := scanTenant(d.QueryRow(`SELECT `+tenantCols+` FROM tenants WHERE tenant_key=$1`, strings.TrimSpace(key)))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return t, err
}
