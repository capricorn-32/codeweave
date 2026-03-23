package session

import (
	"context"
	"time"

	"github.com/codeweave/backend/internal/user"
	apperrors "github.com/codeweave/backend/pkg/errors"
	"github.com/google/uuid"
)

// Service defines session business operations.
type Service interface {
	CreateSession(ctx context.Context, userID, name, description string, isPublic bool) (*Session, error)
	GetSession(ctx context.Context, sessionID string) (*Session, error)
	ListSessions(ctx context.Context, userID string, limit, offset int) ([]*Session, error)
	UpdateSession(ctx context.Context, session *Session) error
	DeleteSession(ctx context.Context, sessionID string) error
	AddCollaborator(ctx context.Context, sessionID, userID, role string) error
	GetCollaborator(ctx context.Context, sessionID, userID string) (*Collaborator, error)
	GetCollaborators(ctx context.Context, sessionID string) ([]*Collaborator, error)
	GetUserByID(ctx context.Context, userID string) (*user.User, error)
}

type service struct {
	sessionRepo Repository
	collabRepo  CollaboratorRepository
	userRepo    user.Repository
}

// NewService creates a new session service.
func NewService(
	sessionRepo Repository,
	collabRepo CollaboratorRepository,
	userRepo user.Repository,
) Service {
	return &service{
		sessionRepo: sessionRepo,
		collabRepo:  collabRepo,
		userRepo:    userRepo,
	}
}

// CreateSession creates a new session.
func (s *service) CreateSession(ctx context.Context, userID, name, description string, isPublic bool) (*Session, error) {
	if name == "" {
		return nil, apperrors.NewValidationError("session name is required")
	}

	if _, err := s.userRepo.GetByID(ctx, userID); err != nil {
		return nil, err
	}

	session := &Session{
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

	collab := &Collaborator{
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
func (s *service) GetSession(ctx context.Context, sessionID string) (*Session, error) {
	return s.sessionRepo.GetByID(ctx, sessionID)
}

// ListSessions lists sessions for a user.
func (s *service) ListSessions(ctx context.Context, userID string, limit, offset int) ([]*Session, error) {
	if limit <= 0 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}

	return s.sessionRepo.List(ctx, userID, limit, offset)
}

// UpdateSession updates a session.
func (s *service) UpdateSession(ctx context.Context, session *Session) error {
	session.UpdatedAt = time.Now()
	return s.sessionRepo.Update(ctx, session)
}

// DeleteSession deletes a session.
func (s *service) DeleteSession(ctx context.Context, sessionID string) error {
	return s.sessionRepo.Delete(ctx, sessionID)
}

// AddCollaborator adds a collaborator to a session.
func (s *service) AddCollaborator(ctx context.Context, sessionID, userID, role string) error {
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

	collab := &Collaborator{
		ID:        uuid.New().String(),
		SessionID: sessionID,
		UserID:    userID,
		Role:      role,
		JoinedAt:  time.Now(),
	}

	return s.collabRepo.Add(ctx, collab)
}

func (s *service) GetCollaborator(ctx context.Context, sessionID, userID string) (*Collaborator, error) {
	return s.collabRepo.GetBySessionAndUser(ctx, sessionID, userID)
}

func (s *service) GetCollaborators(ctx context.Context, sessionID string) ([]*Collaborator, error) {
	return s.collabRepo.GetBySession(ctx, sessionID)
}

func (s *service) GetUserByID(ctx context.Context, userID string) (*user.User, error) {
	return s.userRepo.GetByID(ctx, userID)
}
