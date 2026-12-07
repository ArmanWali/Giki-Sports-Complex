package user

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	"giki-sports-backend/internal/database"
)

// ErrEmailTaken is returned when an account with the same normalized email already exists.
var ErrEmailTaken = errors.New("user: email already registered")

// CreateWithRole inserts a new active user, a single role assignment, and an empty personal
// wallet in one transaction.
//
// The caller supplies an already-computed Argon2id password hash; this method never sees
// plaintext passwords. Duplicate emails (case-insensitive, enforced by uq_users_email_lower)
// are reported as ErrEmailTaken. A failed role insert rolls back the user insert.
func (r *PostgresRepository) CreateWithRole(ctx context.Context, email, displayName, passwordHash string, role Role) (*User, error) {
	normalized := NormalizeEmail(email)
	if normalized == "" {
		return nil, errors.New("user: email cannot be empty")
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("user: failed to begin transaction: %w", err)
	}
	defer database.RollbackUnlessCommitted(ctx, tx, "user.CreateWithRole")

	u := &User{
		ID:          uuid.New(),
		Email:       normalized,
		DisplayName: displayName,
		Status:      StatusActive,
		Roles:       []Role{role},
		Permissions: []Permission{},
	}

	err = tx.QueryRow(ctx, `
		INSERT INTO giki_sports.users (id, email, display_name, password_hash, status)
		VALUES ($1, $2, $3, $4, 'active')
		RETURNING created_at, updated_at;
	`, u.ID, normalized, displayName, passwordHash).Scan(&u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrEmailTaken
		}
		return nil, fmt.Errorf("user: failed to insert user: %w", err)
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO giki_sports.user_roles (user_id, role)
		VALUES ($1, $2);
	`, u.ID, string(role)); err != nil {
		return nil, fmt.Errorf("user: failed to insert user role: %w", err)
	}

	// Every new account gets an empty personal wallet in the same transaction, so a
	// first-time user can top up and pay straight away. Without it the wallet page has
	// nothing to show and online top-up is refused. Mirrors wallet.findOrCreatePersonalWalletTx.
	if _, err := tx.Exec(ctx, `
		INSERT INTO giki_sports.wallets (user_id, name, type, status, currency)
		VALUES ($1, $2, 'PERSONAL', 'ACTIVE', 'PKR')
		ON CONFLICT (user_id) WHERE type = 'PERSONAL' DO NOTHING;
	`, u.ID, displayName+" Personal Wallet"); err != nil {
		return nil, fmt.Errorf("user: failed to create personal wallet: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("user: failed to commit transaction: %w", err)
	}

	return u, nil
}
