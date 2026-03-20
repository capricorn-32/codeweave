package infrastructure

import (
	"context"
	"time"

	"github.com/codeweave/backend/internal/domain"
	apperrors "github.com/codeweave/backend/pkg/errors"
	"github.com/google/uuid"
)

// FileService implements domain.FileService.
type FileService struct {
	fileRepo    domain.FileRepository
	collabRepo  domain.CollaboratorRepository
	sessionRepo domain.SessionRepository
}

// NewFileService creates a new file service.
func NewFileService(
	fileRepo domain.FileRepository,
	collabRepo domain.CollaboratorRepository,
	sessionRepo domain.SessionRepository,
) *FileService {
	return &FileService{
		fileRepo:    fileRepo,
		collabRepo:  collabRepo,
		sessionRepo: sessionRepo,
	}
}

// CreateFile creates a new file.
func (s *FileService) CreateFile(ctx context.Context, sessionID, name, language string) (*domain.File, error) {
	if name == "" {
		return nil, apperrors.NewValidationError("file name is required")
	}

	if language != "cpp" && language != "python" {
		return nil, apperrors.NewValidationError("language must be 'cpp' or 'python'")
	}

	if _, err := s.sessionRepo.GetByID(ctx, sessionID); err != nil {
		return nil, err
	}

	file := &domain.File{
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
func (s *FileService) GetFile(ctx context.Context, fileID string) (*domain.File, error) {
	return s.fileRepo.GetByID(ctx, fileID)
}

// ListFiles lists files in a session.
func (s *FileService) ListFiles(ctx context.Context, sessionID string) ([]*domain.File, error) {
	return s.fileRepo.ListBySession(ctx, sessionID)
}

// UpdateFile updates a file.
func (s *FileService) UpdateFile(ctx context.Context, file *domain.File) error {
	file.UpdatedAt = time.Now()
	return s.fileRepo.Update(ctx, file)
}

// DeleteFile deletes a file.
func (s *FileService) DeleteFile(ctx context.Context, fileID string) error {
	return s.fileRepo.Delete(ctx, fileID)
}

// SaveVersion saves a file version.
func (s *FileService) SaveVersion(ctx context.Context, fileID, content, createdBy string) error {
	version := &domain.Version{
		ID:        uuid.New().String(),
		FileID:    fileID,
		Content:   content,
		CreatedBy: createdBy,
		CreatedAt: time.Now(),
	}

	return s.fileRepo.SaveVersion(ctx, version)
}

// GetVersions gets versions for a file.
func (s *FileService) GetVersions(ctx context.Context, fileID string) ([]*domain.Version, error) {
	return s.fileRepo.GetVersions(ctx, fileID)
}
