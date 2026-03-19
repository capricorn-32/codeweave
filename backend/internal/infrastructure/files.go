package infrastructure

import (
	"context"
	"database/sql"

	"github.com/codeweave/backend/internal/domain"
	apperrors "github.com/codeweave/backend/pkg/errors"
)

// FileRepository implements domain.FileRepository
type FileRepository struct {
	db *Database
}

// NewFileRepository creates a new file repository
func NewFileRepository(db *Database) *FileRepository {
	return &FileRepository{db: db}
}

// Create creates a new file
func (r *FileRepository) Create(ctx context.Context, file *domain.File) error {
	query := `
		INSERT INTO files (id, session_id, name, content, language)
		VALUES ($1, $2, $3, $4, $5)
	`

	_, err := r.db.ExecContext(ctx, query, file.ID, file.SessionID, file.Name, file.Content, file.Language)
	if err != nil {
		return apperrors.NewInternalError("failed to create file", err)
	}

	return nil
}

// GetByID retrieves a file by ID
func (r *FileRepository) GetByID(ctx context.Context, id string) (*domain.File, error) {
	file := &domain.File{}
	query := `
		SELECT id, session_id, name, content, language, created_at, updated_at
		FROM files WHERE id = $1
	`

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&file.ID, &file.SessionID, &file.Name, &file.Content, &file.Language,
		&file.CreatedAt, &file.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, apperrors.NewNotFoundError("file")
	}
	if err != nil {
		return nil, apperrors.NewInternalError("failed to get file", err)
	}

	return file, nil
}

// ListBySession lists files in a session
func (r *FileRepository) ListBySession(ctx context.Context, sessionID string) ([]*domain.File, error) {
	query := `
		SELECT id, session_id, name, content, language, created_at, updated_at
		FROM files WHERE session_id = $1
		ORDER BY created_at ASC
	`

	rows, err := r.db.QueryContext(ctx, query, sessionID)
	if err != nil {
		return nil, apperrors.NewInternalError("failed to list files", err)
	}
	defer rows.Close()

	var files []*domain.File
	for rows.Next() {
		file := &domain.File{}
		if err := rows.Scan(
			&file.ID, &file.SessionID, &file.Name, &file.Content, &file.Language,
			&file.CreatedAt, &file.UpdatedAt,
		); err != nil {
			return nil, apperrors.NewInternalError("failed to scan file", err)
		}
		files = append(files, file)
	}

	return files, rows.Err()
}

// Update updates a file
func (r *FileRepository) Update(ctx context.Context, file *domain.File) error {
	query := `
		UPDATE files
		SET name = $1, content = $2, language = $3, updated_at = CURRENT_TIMESTAMP
		WHERE id = $4
	`

	result, err := r.db.ExecContext(ctx, query, file.Name, file.Content, file.Language, file.ID)
	if err != nil {
		return apperrors.NewInternalError("failed to update file", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return apperrors.NewInternalError("failed to get affected rows", err)
	}

	if rows == 0 {
		return apperrors.NewNotFoundError("file")
	}

	return nil
}

// Delete deletes a file
func (r *FileRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM files WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return apperrors.NewInternalError("failed to delete file", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return apperrors.NewInternalError("failed to get affected rows", err)
	}

	if rows == 0 {
		return apperrors.NewNotFoundError("file")
	}

	return nil
}

// SaveVersion saves a file version
func (r *FileRepository) SaveVersion(ctx context.Context, version *domain.Version) error {
	query := `
		INSERT INTO versions (id, file_id, content, created_by)
		VALUES ($1, $2, $3, $4)
	`

	_, err := r.db.ExecContext(ctx, query, version.ID, version.FileID, version.Content, version.CreatedBy)
	if err != nil {
		return apperrors.NewInternalError("failed to save version", err)
	}

	return nil
}

// GetVersions gets versions for a file
func (r *FileRepository) GetVersions(ctx context.Context, fileID string) ([]*domain.Version, error) {
	query := `
		SELECT id, file_id, content, created_by, created_at
		FROM versions WHERE file_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query, fileID)
	if err != nil {
		return nil, apperrors.NewInternalError("failed to get versions", err)
	}
	defer rows.Close()

	var versions []*domain.Version
	for rows.Next() {
		version := &domain.Version{}
		if err := rows.Scan(
			&version.ID, &version.FileID, &version.Content, &version.CreatedBy, &version.CreatedAt,
		); err != nil {
			return nil, apperrors.NewInternalError("failed to scan version", err)
		}
		versions = append(versions, version)
	}

	return versions, rows.Err()
}

// CollaboratorRepository implements domain.CollaboratorRepository
type CollaboratorRepository struct {
	db *Database
}

// NewCollaboratorRepository creates a new collaborator repository
func NewCollaboratorRepository(db *Database) *CollaboratorRepository {
	return &CollaboratorRepository{db: db}
}

// Add adds a collaborator to a session
func (r *CollaboratorRepository) Add(ctx context.Context, collab *domain.Collaborator) error {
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

// Remove removes a collaborator from a session
func (r *CollaboratorRepository) Remove(ctx context.Context, sessionID, userID string) error {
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

// GetBySession gets collaborators in a session
func (r *CollaboratorRepository) GetBySession(ctx context.Context, sessionID string) ([]*domain.Collaborator, error) {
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

	var collabs []*domain.Collaborator
	for rows.Next() {
		collab := &domain.Collaborator{}
		if err := rows.Scan(
			&collab.ID, &collab.SessionID, &collab.UserID, &collab.Role, &collab.JoinedAt,
		); err != nil {
			return nil, apperrors.NewInternalError("failed to scan collaborator", err)
		}
		collabs = append(collabs, collab)
	}

	return collabs, rows.Err()
}

// GetBySessionAndUser gets a specific collaborator
func (r *CollaboratorRepository) GetBySessionAndUser(ctx context.Context, sessionID, userID string) (*domain.Collaborator, error) {
	collab := &domain.Collaborator{}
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
