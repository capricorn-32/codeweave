package domain

import (
	"context"
	"time"
)

type User struct {
	ID           string    `json:"id" db:"id"`
	Email        string    `json:"email" db:"email"`
	Username     string    `json:"username" db:"username"`
	PasswordHash string    `json:"-" db:"password_hash"`
	AvatarURL    string    `json:"avatar_url" db:"avatar_url"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

type Session struct {
	ID          string    `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	Description string    `json:"description" db:"description"`
	OwnerID     string    `json:"owner_id" db:"owner_id"`
	IsPublic    bool      `json:"is_public" db:"is_public"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

type File struct {
	ID        string    `json:"id" db:"id"`
	SessionID string    `json:"session_id" db:"session_id"`
	Name      string    `json:"name" db:"name"`
	Content   string    `json:"content" db:"content"`
	Language  string    `json:"language" db:"language"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

type Version struct {
	ID        string    `json:"id" db:"id"`
	FileID    string    `json:"file_id" db:"file_id"`
	Content   string    `json:"content" db:"content"`
	CreatedBy string    `json:"created_by" db:"created_by"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type Collaborator struct {
	ID        string    `json:"id" db:"id"`
	SessionID string    `json:"session_id" db:"session_id"`
	UserID    string    `json:"user_id" db:"user_id"`
	Role      string    `json:"role" db:"role"`
	JoinedAt  time.Time `json:"joined_at" db:"joined_at"`
}

type CompileRequest struct {
	Language string `json:"language"`
	Code     string `json:"code"`
	Input    string `json:"input,omitempty"`
}

type CompileResponse struct {
	Success bool   `json:"success"`
	Output  string `json:"output"`
	Error   string `json:"error,omitempty"`
	Time    int64  `json:"time"`
}

type WSMessage struct {
	Type      string      `json:"type"`
	SessionID string      `json:"session_id"`
	FileID    string      `json:"file_id,omitempty"`
	ClientID  string      `json:"client_id,omitempty"`
	UserID    string      `json:"user_id"`
	Username  string      `json:"username"`
	Data      interface{} `json:"data"`
	Timestamp time.Time   `json:"timestamp"`
}

type UserRepository interface {
	Create(ctx context.Context, user *User) error
	GetByID(ctx context.Context, id string) (*User, error)
	GetByEmail(ctx context.Context, email string) (*User, error)
	Update(ctx context.Context, user *User) error
	Delete(ctx context.Context, id string) error
}

type SessionRepository interface {
	Create(ctx context.Context, session *Session) error
	GetByID(ctx context.Context, id string) (*Session, error)
	List(ctx context.Context, ownerID string, limit, offset int) ([]*Session, error)
	Update(ctx context.Context, session *Session) error
	Delete(ctx context.Context, id string) error
}

type FileRepository interface {
	Create(ctx context.Context, file *File) error
	GetByID(ctx context.Context, id string) (*File, error)
	ListBySession(ctx context.Context, sessionID string) ([]*File, error)
	Update(ctx context.Context, file *File) error
	Delete(ctx context.Context, id string) error
	SaveVersion(ctx context.Context, version *Version) error
	GetVersions(ctx context.Context, fileID string) ([]*Version, error)
}

type CollaboratorRepository interface {
	Add(ctx context.Context, collab *Collaborator) error
	Remove(ctx context.Context, sessionID, userID string) error
	GetBySession(ctx context.Context, sessionID string) ([]*Collaborator, error)
	GetBySessionAndUser(ctx context.Context, sessionID, userID string) (*Collaborator, error)
}

type UserService interface {
	Register(ctx context.Context, email, username, password string) (*User, error)
	Authenticate(ctx context.Context, email, password string) (*User, error)
	GetUser(ctx context.Context, id string) (*User, error)
	UpdateUser(ctx context.Context, user *User) error
}

type SessionService interface {
	CreateSession(ctx context.Context, userID, name, description string, isPublic bool) (*Session, error)
	GetSession(ctx context.Context, sessionID string) (*Session, error)
	ListSessions(ctx context.Context, userID string, limit, offset int) ([]*Session, error)
	UpdateSession(ctx context.Context, session *Session) error
	DeleteSession(ctx context.Context, sessionID string) error
	AddCollaborator(ctx context.Context, sessionID, userID, role string) error
	GetCollaborators(ctx context.Context, sessionID string) ([]*Collaborator, error)
	GetUserByID(ctx context.Context, userID string) (*User, error)
}

type FileService interface {
	CreateFile(ctx context.Context, sessionID, name, language string) (*File, error)
	GetFile(ctx context.Context, fileID string) (*File, error)
	ListFiles(ctx context.Context, sessionID string) ([]*File, error)
	UpdateFile(ctx context.Context, file *File) error
	DeleteFile(ctx context.Context, fileID string) error
	SaveVersion(ctx context.Context, fileID, content, createdBy string) error
	GetVersions(ctx context.Context, fileID string) ([]*Version, error)
}

type CompileService interface {
	CompileCpp(ctx context.Context, req *CompileRequest) (*CompileResponse, error)
	CompilePython(ctx context.Context, req *CompileRequest) (*CompileResponse, error)

	// TODO: Implement support for other languages
	// CompileJava(ctx context.Context, req *CompileRequest) (*CompileRequest, error)
}

type TokenManager interface {
	GenerateToken(userID string, expiresIn time.Duration) (string, error)
	ValidateToken(token string) (string, error)
}
