package session

import (
	"context"
	"database/sql"

	"github.com/codeweave/backend/internal/db"
	apperrors "github.com/codeweave/backend/pkg/errors"
)

// Repository defines data access for sessions.
type Repository interface {
	Create(ctx context.Context, session *Session) error
	GetByID(ctx context.Context, id string) (*Session, error)
	List(ctx context.Context, ownerID string, limit, offset int) ([]*Session, error)
	Update(ctx context.Context, session *Session) error
	Delete(ctx context.Context, id string) error
	EnsureExists(ctx context.Context, id string) error
}

// CollaboratorRepository defines collaborator storage operations.
type CollaboratorRepository interface {
	Add(ctx context.Context, collab *Collaborator) error
	Remove(ctx context.Context, sessionID, userID string) error
	GetBySession(ctx context.Context, sessionID string) ([]*Collaborator, error)
	GetBySessionAndUser(ctx context.Context, sessionID, userID string) (*Collaborator, error)
}

// DBRepository is a postgres-backed session repository.
type DBRepository struct {
	db *db.Database
}

// NewRepository creates a new session repository.
func NewRepository(database *db.Database) *DBRepository {
	return &DBRepository{db: database}
}

// Create creates a new session.
func (r *DBRepository) Create(ctx context.Context, session *Session) error {
	query := `
		INSERT INTO sessions (id, name, description, owner_id, is_public)
		VALUES ($1, $2, $3, $4, $5)
	`

	_, err := r.db.ExecContext(ctx, query, session.ID, session.Name, session.Description, session.OwnerID, session.IsPublic)
	if err != nil {
		return apperrors.NewInternalError("failed to create session", err)
	}

	return nil
}

// GetByID retrieves a session by ID.
func (r *DBRepository) GetByID(ctx context.Context, id string) (*Session, error) {
	session := &Session{}
	query := `
		SELECT id, name, description, owner_id, is_public, created_at, updated_at
		FROM sessions WHERE id = $1
	`

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&session.ID, &session.Name, &session.Description, &session.OwnerID,
		&session.IsPublic, &session.CreatedAt, &session.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, apperrors.NewNotFoundError("session")
	}
	if err != nil {
		return nil, apperrors.NewInternalError("failed to get session", err)
	}

	return session, nil
}

// List lists sessions for a user.
func (r *DBRepository) List(ctx context.Context, ownerID string, limit, offset int) ([]*Session, error) {
	query := `
		SELECT id, name, description, owner_id, is_public, created_at, updated_at
		FROM sessions WHERE owner_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.QueryContext(ctx, query, ownerID, limit, offset)
	if err != nil {
		return nil, apperrors.NewInternalError("failed to list sessions", err)
	}
	defer rows.Close()

	var sessions []*Session
	for rows.Next() {
		session := &Session{}
		if err := rows.Scan(
			&session.ID, &session.Name, &session.Description, &session.OwnerID,
			&session.IsPublic, &session.CreatedAt, &session.UpdatedAt,
		); err != nil {
			return nil, apperrors.NewInternalError("failed to scan session", err)
		}
		sessions = append(sessions, session)
	}

	return sessions, rows.Err()
}

// Update updates a session.
func (r *DBRepository) Update(ctx context.Context, session *Session) error {
	query := `
		UPDATE sessions
		SET name = $1, description = $2, is_public = $3, updated_at = CURRENT_TIMESTAMP
		WHERE id = $4
	`

	result, err := r.db.ExecContext(ctx, query, session.Name, session.Description, session.IsPublic, session.ID)
	if err != nil {
		return apperrors.NewInternalError("failed to update session", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return apperrors.NewInternalError("failed to get affected rows", err)
	}

	if rows == 0 {
		return apperrors.NewNotFoundError("session")
	}

	return nil
}

// Delete deletes a session.
func (r *DBRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM sessions WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return apperrors.NewInternalError("failed to delete session", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return apperrors.NewInternalError("failed to get affected rows", err)
	}

	if rows == 0 {
		return apperrors.NewNotFoundError("session")
	}

	return nil
}

// EnsureExists checks that a session exists.
func (r *DBRepository) EnsureExists(ctx context.Context, id string) error {
	_, err := r.GetByID(ctx, id)
	return err
}

// DBCollaboratorRepository is a postgres-backed collaborator repository.
type DBCollaboratorRepository struct {
	db *db.Database
}

// NewCollaboratorRepository creates a new collaborator repository.
func NewCollaboratorRepository(database *db.Database) *DBCollaboratorRepository {
	return &DBCollaboratorRepository{db: database}
}

// Add adds a collaborator to a session.
func (r *DBCollaboratorRepository) Add(ctx context.Context, collab *Collaborator) error {
	query := `
		INSERT INTO collaborators (id, session_id, user_id, role)
		VALUES ($1, $2, $3, $4)
	`

	_, err := r.db.ExecContext(ctx, query, collab.ID, collab.SessionID, collab.UserID, collab.Role)
	if err != nil {
		if err.Error() == "pq: duplicate key value violates unique constraint \"collaborators_session_id_user_id_key\"" {
			return apperrors.NewConflictError("user already a collaborator in this session")
		}
		return apperrors.NewInternalError("failed to add collaborator", err)
	}

	return nil
}

// Remove removes a collaborator from a session.
func (r *DBCollaboratorRepository) Remove(ctx context.Context, sessionID, userID string) error {
	query := `DELETE FROM collaborators WHERE session_id = $1 AND user_id = $2`

	result, err := r.db.ExecContext(ctx, query, sessionID, userID)
	if err != nil {
		return apperrors.NewInternalError("failed to remove collaborator", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return apperrors.NewInternalError("failed to get affected rows", err)
	}

	if rows == 0 {
		return apperrors.NewNotFoundError("collaborator")
	}

	return nil
}

// GetBySession gets collaborators in a session.
func (r *DBCollaboratorRepository) GetBySession(ctx context.Context, sessionID string) ([]*Collaborator, error) {
	query := `
		SELECT id, session_id, user_id, role, joined_at
		FROM collaborators WHERE session_id = $1
		ORDER BY joined_at ASC
	`

	rows, err := r.db.QueryContext(ctx, query, sessionID)
	if err != nil {
		return nil, apperrors.NewInternalError("failed to get collaborators", err)
	}
	defer rows.Close()

	var collabs []*Collaborator
	for rows.Next() {
		collab := &Collaborator{}
		if err := rows.Scan(
			&collab.ID, &collab.SessionID, &collab.UserID, &collab.Role, &collab.JoinedAt,
		); err != nil {
			return nil, apperrors.NewInternalError("failed to scan collaborator", err)
		}
		collabs = append(collabs, collab)
	}

	return collabs, rows.Err()
}

// GetBySessionAndUser gets a specific collaborator.
func (r *DBCollaboratorRepository) GetBySessionAndUser(ctx context.Context, sessionID, userID string) (*Collaborator, error) {
	collab := &Collaborator{}
	query := `
		SELECT id, session_id, user_id, role, joined_at
		FROM collaborators WHERE session_id = $1 AND user_id = $2
	`

	err := r.db.QueryRowContext(ctx, query, sessionID, userID).Scan(
		&collab.ID, &collab.SessionID, &collab.UserID, &collab.Role, &collab.JoinedAt,
	)

	if err == sql.ErrNoRows {
		return nil, apperrors.NewNotFoundError("collaborator")
	}
	if err != nil {
		return nil, apperrors.NewInternalError("failed to get collaborator", err)
	}

	return collab, nil
}
