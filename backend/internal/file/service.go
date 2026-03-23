package file

import (
	"context"
	"time"

	apperrors "github.com/codeweave/backend/pkg/errors"
	"github.com/google/uuid"
)

// SessionChecker validates that a session exists.
type SessionChecker interface {
	EnsureExists(ctx context.Context, id string) error
}

// Service defines file business operations.
type Service interface {
	CreateFile(ctx context.Context, sessionID, name, language string) (*File, error)
	GetFile(ctx context.Context, fileID string) (*File, error)
	ListFiles(ctx context.Context, sessionID string) ([]*File, error)
	UpdateFile(ctx context.Context, file *File) error
	DeleteFile(ctx context.Context, fileID string) error
	SaveVersion(ctx context.Context, fileID, content, createdBy string) error
	GetVersions(ctx context.Context, fileID string) ([]*Version, error)
}

type service struct {
	fileRepo       Repository
	sessionChecker SessionChecker
}

// NewService creates a new file service.
func NewService(fileRepo Repository, sessionChecker SessionChecker) Service {
	return &service{
		fileRepo:       fileRepo,
		sessionChecker: sessionChecker,
	}
}

// CreateFile creates a new file.
func (s *service) CreateFile(ctx context.Context, sessionID, name, language string) (*File, error) {
	if name == "" {
		return nil, apperrors.NewValidationError("file name is required")
	}

	if language != "cpp" && language != "python" {
		return nil, apperrors.NewValidationError("language must be 'cpp' or 'python'")
	}

	if err := s.sessionChecker.EnsureExists(ctx, sessionID); err != nil {
		return nil, err
	}

	file := &File{
		ID:        uuid.New().String(),
		SessionID: sessionID,
		Name:      name,
		Content:   "",
		Language:  language,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := s.fileRepo.Create(ctx, file); err != nil {
		return nil, err
	}

	return file, nil
}

// GetFile gets a file by ID.
func (s *service) GetFile(ctx context.Context, fileID string) (*File, error) {
	return s.fileRepo.GetByID(ctx, fileID)
}

// ListFiles lists files in a session.
func (s *service) ListFiles(ctx context.Context, sessionID string) ([]*File, error) {
	return s.fileRepo.ListBySession(ctx, sessionID)
}

// UpdateFile updates a file.
func (s *service) UpdateFile(ctx context.Context, file *File) error {
	file.UpdatedAt = time.Now()
	return s.fileRepo.Update(ctx, file)
}

// DeleteFile deletes a file.
func (s *service) DeleteFile(ctx context.Context, fileID string) error {
	return s.fileRepo.Delete(ctx, fileID)
}

// SaveVersion saves a file version.
func (s *service) SaveVersion(ctx context.Context, fileID, content, createdBy string) error {
	version := &Version{
		ID:        uuid.New().String(),
		FileID:    fileID,
		Content:   content,
		CreatedBy: createdBy,
		CreatedAt: time.Now(),
	}

	return s.fileRepo.SaveVersion(ctx, version)
}

// GetVersions gets versions for a file.
func (s *service) GetVersions(ctx context.Context, fileID string) ([]*Version, error) {
	return s.fileRepo.GetVersions(ctx, fileID)
}
