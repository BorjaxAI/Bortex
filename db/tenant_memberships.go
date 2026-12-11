package db

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

// Membership roles are deliberately small and ordered by authority.
const (
	TenantRoleViewer = "viewer"
	TenantRoleMember = "member"
	TenantRoleAdmin  = "admin"
	TenantRoleOwner  = "owner"
)

var (
	ErrMembershipTaken   = errors.New("the user is already a member of this tenant")
	ErrMembershipInvalid = errors.New("invalid tenant membership")
)

type TenantMembership struct {
	UserID    int64     `json:"user_id"`
	TenantID  int64     `json:"tenant_id"`
	Role      string    `json:"role"`
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func validMembershipRole(role string) bool {
	switch role {
	case TenantRoleViewer, TenantRoleMember, TenantRoleAdmin, TenantRoleOwner:
		return true
	}
	return false
}

// Allows is a pure authorization check. It does not consult authentication,
// tenant state, or the database; callers must establish those separately.
func (m TenantMembership) Allows(tenantID int64, requiredRole string) bool {
	if !m.Active || m.TenantID != tenantID || !validMembershipRole(requiredRole) {
		return false
	}
	level := map[string]int{TenantRoleViewer: 1, TenantRoleMember: 2, TenantRoleAdmin: 3, TenantRoleOwner: 4}
	return level[m.Role] >= level[requiredRole]
}

// AuthorizeTenant returns true when any active membership grants the action.
// It is intentionally pure so route handlers can use it without embedding DB
// lookups or accidentally treating a tenant claim as an authorization grant.
func AuthorizeTenant(memberships []TenantMembership, tenantID int64, requiredRole string) bool {
	for _, m := range memberships {
		if m.Allows(tenantID, requiredRole) {
			return true
		}
	}
	return false
}

// TenantMembershipAllows is the function form of TenantMembership.Allows for
// callers that prefer not to depend on a method value.
func TenantMembershipAllows(m TenantMembership, tenantID int64, requiredRole string) bool {
	return m.Allows(tenantID, requiredRole)
}

const tenantMembershipCols = `user_id, tenant_id, role, active, created_at, updated_at`

func scanTenantMembership(row interface{ Scan(...any) error }) (*TenantMembership, error) {
	var m TenantMembership
	if err := row.Scan(&m.UserID, &m.TenantID, &m.Role, &m.Active, &m.CreatedAt, &m.UpdatedAt); err != nil {
		return nil, err
	}
	return &m, nil
}

// UpsertTenantMembership is the provisioning boundary. It requires explicit
// user and tenant IDs; no identity-provider attributes are interpreted here.
func (d *DB) UpsertTenantMembership(userID, tenantID int64, role string) (*TenantMembership, error) {
	role = strings.TrimSpace(role)
	if userID <= 0 || tenantID <= 0 || !validMembershipRole(role) {
		return nil, fmt.Errorf("%w: user, tenant and role are required", ErrMembershipInvalid)
	}
	m, err := scanTenantMembership(d.QueryRow(`INSERT INTO tenant_memberships (user_id, tenant_id, role, active)
VALUES ($1, $2, $3, TRUE)
ON CONFLICT (user_id, tenant_id) DO UPDATE SET role=EXCLUDED.role, active=TRUE, updated_at=now()
RETURNING `+tenantMembershipCols, userID, tenantID, role))
	return m, err
}

// GrantTenantMembership is the provisioning-oriented name for the upsert.
func (d *DB) GrantTenantMembership(userID, tenantID int64, role string) (*TenantMembership, error) {
	return d.UpsertTenantMembership(userID, tenantID, role)
}

func (d *DB) GetTenantMembership(userID, tenantID int64) (*TenantMembership, error) {
	m, err := scanTenantMembership(d.QueryRow(`SELECT `+tenantMembershipCols+` FROM tenant_memberships WHERE user_id=$1 AND tenant_id=$2`, userID, tenantID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return m, err
}

func (d *DB) ListUserTenantMemberships(userID int64) ([]TenantMembership, error) {
	rows, err := d.Query(`SELECT `+tenantMembershipCols+` FROM tenant_memberships WHERE user_id=$1 AND active ORDER BY tenant_id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []TenantMembership
	for rows.Next() {
		m, e := scanTenantMembership(rows)
		if e != nil {
			return nil, e
		}
		out = append(out, *m)
	}
	return out, rows.Err()
}

func (d *DB) SetTenantMembershipActive(userID, tenantID int64, active bool) (bool, error) {
	r, err := d.Exec(`UPDATE tenant_memberships SET active=$3, updated_at=now() WHERE user_id=$1 AND tenant_id=$2`, userID, tenantID, active)
	if err != nil {
		return false, err
	}
	n, err := r.RowsAffected()
	return n > 0, err
}

func (d *DB) RevokeTenantMembership(userID, tenantID int64) (bool, error) {
	return d.SetTenantMembershipActive(userID, tenantID, false)
}
