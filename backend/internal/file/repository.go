package file

import (
	"context"
	"database/sql"

	"github.com/codeweave/backend/internal/db"
	apperrors "github.com/codeweave/backend/pkg/errors"
)

// Repository defines file data access operations.
type Repository interface {
	Create(ctx context.Context, file *File) error
	GetByID(ctx context.Context, id string) (*File, error)
	ListBySession(ctx context.Context, sessionID string) ([]*File, error)
	Update(ctx context.Context, file *File) error
	Delete(ctx context.Context, id string) error
	SaveVersion(ctx context.Context, version *Version) error
	GetVersions(ctx context.Context, fileID string) ([]*Version, error)
}

// DBRepository is a postgres-backed file repository.
type DBRepository struct {
	db *db.Database
}

// NewRepository creates a new file repository.
func NewRepository(database *db.Database) *DBRepository {
	return &DBRepository{db: database}
}

// Create creates a new file.
func (r *DBRepository) Create(ctx context.Context, file *File) error {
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

// GetByID retrieves a file by ID.
func (r *DBRepository) GetByID(ctx context.Context, id string) (*File, error) {
	file := &File{}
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

// ListBySession lists files in a session.
func (r *DBRepository) ListBySession(ctx context.Context, sessionID string) ([]*File, error) {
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

	var files []*File
	for rows.Next() {
		file := &File{}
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

// Update updates a file.
func (r *DBRepository) Update(ctx context.Context, file *File) error {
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

// Delete deletes a file.
func (r *DBRepository) Delete(ctx context.Context, id string) error {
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

// SaveVersion saves a file version.
func (r *DBRepository) SaveVersion(ctx context.Context, version *Version) error {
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

// GetVersions gets versions for a file.
func (r *DBRepository) GetVersions(ctx context.Context, fileID string) ([]*Version, error) {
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

	var versions []*Version
	for rows.Next() {
		version := &Version{}
		if err := rows.Scan(
			&version.ID, &version.FileID, &version.Content, &version.CreatedBy, &version.CreatedAt,
		); err != nil {
			return nil, apperrors.NewInternalError("failed to scan version", err)
		}
		versions = append(versions, version)
	}

	return versions, rows.Err()
}
