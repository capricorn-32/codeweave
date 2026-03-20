package infrastructure

import (
	"context"
	"time"

	"github.com/codeweave/backend/internal/domain"
	apperrors "github.com/codeweave/backend/pkg/errors"
	"github.com/google/uuid"
)

// SessionService implements domain.SessionService.
type SessionService struct {
	sessionRepo domain.SessionRepository
	collabRepo  domain.CollaboratorRepository
	userRepo    domain.UserRepository
}

// NewSessionService creates a new session service.
func NewSessionService(
	sessionRepo domain.SessionRepository,
	collabRepo domain.CollaboratorRepository,
	userRepo domain.UserRepository,
) *SessionService {
	return &SessionService{
		sessionRepo: sessionRepo,
		collabRepo:  collabRepo,
		userRepo:    userRepo,
	}
}

// CreateSession creates a new session.
func (s *SessionService) CreateSession(ctx context.Context, userID, name, description string, isPublic bool) (*domain.Session, error) {
	if name == "" {
		return nil, apperrors.NewValidationError("session name is required")
	}

	if _, err := s.userRepo.GetByID(ctx, userID); err != nil {
		return nil, err
	}

	session := &domain.Session{
		ID:          uuid.New().String(),
		Name:        name,
		Description: description,
		OwnerID:     userID,
		IsPublic:    isPublic,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.sessionRepo.Create(ctx, session); err != nil {
		return nil, err
	}

	collab := &domain.Collaborator{
		ID:        uuid.New().String(),
		SessionID: session.ID,
		UserID:    userID,
		Role:      "owner",
		JoinedAt:  time.Now(),
	}

	if err := s.collabRepo.Add(ctx, collab); err != nil {
		return nil, err
	}

	return session, nil
}

// GetSession gets a session by ID.
func (s *SessionService) GetSession(ctx context.Context, sessionID string) (*domain.Session, error) {
	return s.sessionRepo.GetByID(ctx, sessionID)
}

// ListSessions lists sessions for a user.
func (s *SessionService) ListSessions(ctx context.Context, userID string, limit, offset int) ([]*domain.Session, error) {
	if limit <= 0 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}

	return s.sessionRepo.List(ctx, userID, limit, offset)
}

// UpdateSession updates a session.
func (s *SessionService) UpdateSession(ctx context.Context, session *domain.Session) error {
	session.UpdatedAt = time.Now()
	return s.sessionRepo.Update(ctx, session)
}

// DeleteSession deletes a session.
func (s *SessionService) DeleteSession(ctx context.Context, sessionID string) error {
	return s.sessionRepo.Delete(ctx, sessionID)
}

// AddCollaborator adds a collaborator to a session.
func (s *SessionService) AddCollaborator(ctx context.Context, sessionID, userID, role string) error {
	if role == "" {
		role = "editor"
	}

	if role != "owner" && role != "editor" && role != "viewer" {
		return apperrors.NewValidationError("invalid role")
	}

	if _, err := s.sessionRepo.GetByID(ctx, sessionID); err != nil {
		return err
	}

	if _, err := s.userRepo.GetByID(ctx, userID); err != nil {
		return err
	}

	collab := &domain.Collaborator{
		ID:        uuid.New().String(),
		SessionID: sessionID,
		UserID:    userID,
		Role:      role,
		JoinedAt:  time.Now(),
	}

	return s.collabRepo.Add(ctx, collab)
}

func (s *SessionService) GetCollaborator(ctx context.Context, sessionID, userID string) (*domain.Collaborator, error) {
	return s.collabRepo.GetBySessionAndUser(ctx, sessionID, userID)
}

func (s *SessionService) GetCollaborators(ctx context.Context, sessionID string) ([]*domain.Collaborator, error) {
	return s.collabRepo.GetBySession(ctx, sessionID)
}

func (s *SessionService) GetUserByID(ctx context.Context, userID string) (*domain.User, error) {
	return s.userRepo.GetByID(ctx, userID)
}
