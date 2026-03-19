package infrastructure

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/codeweave/backend/internal/domain"
	apperrors "github.com/codeweave/backend/pkg/errors"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// UserService implements domain.UserService
type UserService struct {
	userRepo domain.UserRepository
	tokenMgr domain.TokenManager
}

// NewUserService creates a new user service
func NewUserService(userRepo domain.UserRepository, tokenMgr domain.TokenManager) *UserService {
	return &UserService{
		userRepo: userRepo,
		tokenMgr: tokenMgr,
	}
}

// Register registers a new user
func (s *UserService) Register(ctx context.Context, email, username, password string) (*domain.User, error) {
	// Validate inputs
	if email == "" || username == "" || password == "" {
		return nil, apperrors.NewValidationError("email, username, and password are required")
	}

	if len(password) < 8 {
		return nil, apperrors.NewValidationError("password must be at least 8 characters")
	}

	// Hash password
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, apperrors.NewInternalError("failed to hash password", err)
	}

	// Create user
	user := &domain.User{
		ID:           uuid.New().String(),
		Email:        email,
		Username:     username,
		PasswordHash: string(hash),
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	// Clear password hash before returning
	user.PasswordHash = ""

	return user, nil
}

// Authenticate authenticates a user with email and password
func (s *UserService) Authenticate(ctx context.Context, email, password string) (*domain.User, error) {
	if email == "" || password == "" {
		return nil, apperrors.NewValidationError("email and password are required")
	}

	// Get user
	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return nil, apperrors.NewUnauthorizedError("invalid email or password")
	}

	// Compare passwords
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if err != nil {
		return nil, apperrors.NewUnauthorizedError("invalid email or password")
	}

	// Clear password hash before returning
	user.PasswordHash = ""

	return user, nil
}

// GetUser gets a user by ID
func (s *UserService) GetUser(ctx context.Context, id string) (*domain.User, error) {
	return s.userRepo.GetByID(ctx, id)
}

// UpdateUser updates a user
func (s *UserService) UpdateUser(ctx context.Context, user *domain.User) error {
	user.UpdatedAt = time.Now()
	return s.userRepo.Update(ctx, user)
}

// SessionService implements domain.SessionService
type SessionService struct {
	sessionRepo domain.SessionRepository
	collabRepo  domain.CollaboratorRepository
	userRepo    domain.UserRepository
}

// NewSessionService creates a new session service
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

// CreateSession creates a new session
func (s *SessionService) CreateSession(ctx context.Context, userID, name, description string) (*domain.Session, error) {
	// Validate inputs
	if name == "" {
		return nil, apperrors.NewValidationError("session name is required")
	}

	// Verify user exists
	if _, err := s.userRepo.GetByID(ctx, userID); err != nil {
		return nil, err
	}

	// Create session
	session := &domain.Session{
		ID:          uuid.New().String(),
		Name:        name,
		Description: description,
		OwnerID:     userID,
		IsPublic:    false,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.sessionRepo.Create(ctx, session); err != nil {
		return nil, err
	}

	// Add owner as collaborator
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

// GetSession gets a session by ID
func (s *SessionService) GetSession(ctx context.Context, sessionID string) (*domain.Session, error) {
	return s.sessionRepo.GetByID(ctx, sessionID)
}

// ListSessions lists sessions for a user
func (s *SessionService) ListSessions(ctx context.Context, userID string, limit, offset int) ([]*domain.Session, error) {
	if limit <= 0 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}

	return s.sessionRepo.List(ctx, userID, limit, offset)
}

// UpdateSession updates a session
func (s *SessionService) UpdateSession(ctx context.Context, session *domain.Session) error {
	session.UpdatedAt = time.Now()
	return s.sessionRepo.Update(ctx, session)
}

// DeleteSession deletes a session
func (s *SessionService) DeleteSession(ctx context.Context, sessionID string) error {
	return s.sessionRepo.Delete(ctx, sessionID)
}

// AddCollaborator adds a collaborator to a session
func (s *SessionService) AddCollaborator(ctx context.Context, sessionID, userID, role string) error {
	// Validate inputs
	if role == "" {
		role = "editor"
	}

	if role != "owner" && role != "editor" && role != "viewer" {
		return apperrors.NewValidationError("invalid role")
	}

	// Verify session exists
	if _, err := s.sessionRepo.GetByID(ctx, sessionID); err != nil {
		return err
	}

	// Verify user exists
	if _, err := s.userRepo.GetByID(ctx, userID); err != nil {
		return err
	}

	// Add collaborator
	collab := &domain.Collaborator{
		ID:        uuid.New().String(),
		SessionID: sessionID,
		UserID:    userID,
		Role:      role,
		JoinedAt:  time.Now(),
	}

	return s.collabRepo.Add(ctx, collab)
}

// FileService implements domain.FileService
type FileService struct {
	fileRepo    domain.FileRepository
	collabRepo  domain.CollaboratorRepository
	sessionRepo domain.SessionRepository
}

// NewFileService creates a new file service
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

// CreateFile creates a new file
func (s *FileService) CreateFile(ctx context.Context, sessionID, name, language string) (*domain.File, error) {
	// Validate inputs
	if name == "" {
		return nil, apperrors.NewValidationError("file name is required")
	}

	if language != "cpp" && language != "python" {
		return nil, apperrors.NewValidationError("language must be 'cpp' or 'python'")
	}

	// Verify session exists
	if _, err := s.sessionRepo.GetByID(ctx, sessionID); err != nil {
		return nil, err
	}

	// Create file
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

// GetFile gets a file by ID
func (s *FileService) GetFile(ctx context.Context, fileID string) (*domain.File, error) {
	return s.fileRepo.GetByID(ctx, fileID)
}

// ListFiles lists files in a session
func (s *FileService) ListFiles(ctx context.Context, sessionID string) ([]*domain.File, error) {
	return s.fileRepo.ListBySession(ctx, sessionID)
}

// UpdateFile updates a file
func (s *FileService) UpdateFile(ctx context.Context, file *domain.File) error {
	file.UpdatedAt = time.Now()
	return s.fileRepo.Update(ctx, file)
}

// DeleteFile deletes a file
func (s *FileService) DeleteFile(ctx context.Context, fileID string) error {
	return s.fileRepo.Delete(ctx, fileID)
}

// SaveVersion saves a file version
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

// GetVersions gets versions for a file
func (s *FileService) GetVersions(ctx context.Context, fileID string) ([]*domain.Version, error) {
	return s.fileRepo.GetVersions(ctx, fileID)
}

// CompileService implements domain.CompileService
type CompileService struct {
	cpptimeout    int
	pythontimeout int
}

const portableCppHeaders = `#include <algorithm>
#include <array>
#include <bitset>
#include <cmath>
#include <deque>
#include <functional>
#include <iomanip>
#include <iostream>
#include <limits>
#include <map>
#include <numeric>
#include <queue>
#include <set>
#include <sstream>
#include <stack>
#include <string>
#include <unordered_map>
#include <unordered_set>
#include <utility>
#include <vector>`

func normalizeCppCode(code string) string {
	if strings.Contains(code, "#include <bits/stdc++.h>") {
		return strings.ReplaceAll(code, "#include <bits/stdc++.h>", portableCppHeaders)
	}

	return code
}

// NewCompileService creates a new compile service
func NewCompileService(cppTimeout, pythonTimeout int) *CompileService {
	return &CompileService{
		cpptimeout:    cppTimeout,
		pythontimeout: pythonTimeout,
	}
}

// CompileCpp compiles and executes C++ code
func (s *CompileService) CompileCpp(ctx context.Context, req *domain.CompileRequest) (*domain.CompileResponse, error) {
	if req.Code == "" {
		return nil, apperrors.NewValidationError("code is required")
	}

	startTime := time.Now()

	// Create temporary directory
	tempDir, err := os.MkdirTemp("", "codeweave-cpp-*")
	if err != nil {
		return nil, apperrors.NewInternalError("failed to create temp directory", err)
	}
	defer os.RemoveAll(tempDir)

	// Write source file
	srcFile := filepath.Join(tempDir, "code.cpp")
	cppCode := normalizeCppCode(req.Code)
	if err := os.WriteFile(srcFile, []byte(cppCode), 0644); err != nil {
		return nil, apperrors.NewInternalError("failed to write source file", err)
	}

	// Compile C++ code
	exePath := filepath.Join(tempDir, "code")
	compileCmd := exec.CommandContext(ctx, "g++", "-o", exePath, srcFile, "-std=c++17", "-Wall")

	var compileStderr bytes.Buffer
	compileCmd.Stderr = &compileStderr

	if err := compileCmd.Run(); err != nil {
		elapsedTime := time.Since(startTime).Milliseconds()
		return &domain.CompileResponse{
			Success: false,
			Error:   fmt.Sprintf("Compilation error: %s", compileStderr.String()),
			Time:    elapsedTime,
		}, nil
	}

	// Execute compiled program with timeout
	execCtx, cancel := context.WithTimeout(ctx, time.Duration(s.cpptimeout)*time.Second)
	defer cancel()

	execCmd := exec.CommandContext(execCtx, exePath)

	var stdout, stderr bytes.Buffer
	execCmd.Stdout = &stdout
	execCmd.Stderr = &stderr

	// Set stdin if provided
	if req.Input != "" {
		execCmd.Stdin = bytes.NewBufferString(req.Input)
	}

	if err := execCmd.Run(); err != nil {
		// If context was cancelled due to timeout
		if execCtx.Err() == context.DeadlineExceeded {
			elapsedTime := time.Since(startTime).Milliseconds()
			return &domain.CompileResponse{
				Success: false,
				Error:   fmt.Sprintf("Execution timeout (limit: %d seconds)", s.cpptimeout),
				Time:    elapsedTime,
			}, nil
		}
		// Program exited with non-zero status, but may have produced output
	}

	elapsedTime := time.Since(startTime).Milliseconds()

	// Prepare output
	output := stdout.String()
	if stderr.Len() > 0 {
		if output != "" {
			output += "\n"
		}
		output += "[stderr]\n" + stderr.String()
	}

	if output == "" {
		output = "Program executed successfully with no output"
	}

	return &domain.CompileResponse{
		Success: true,
		Output:  output,
		Time:    elapsedTime,
	}, nil
}

// CompilePython compiles and executes Python code
func (s *CompileService) CompilePython(ctx context.Context, req *domain.CompileRequest) (*domain.CompileResponse, error) {
	if req.Code == "" {
		return nil, apperrors.NewValidationError("code is required")
	}

	startTime := time.Now()

	// Create temporary directory
	tempDir, err := os.MkdirTemp("", "codeweave-python-*")
	if err != nil {
		return nil, apperrors.NewInternalError("failed to create temp directory", err)
	}
	defer os.RemoveAll(tempDir)

	// Write Python script
	scriptFile := filepath.Join(tempDir, "script.py")
	if err := os.WriteFile(scriptFile, []byte(req.Code), 0644); err != nil {
		return nil, apperrors.NewInternalError("failed to write script file", err)
	}

	// Execute Python script with timeout
	execCtx, cancel := context.WithTimeout(ctx, time.Duration(s.pythontimeout)*time.Second)
	defer cancel()

	cmd := exec.CommandContext(execCtx, "python3", scriptFile)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	// Set stdin if provided
	if req.Input != "" {
		cmd.Stdin = bytes.NewBufferString(req.Input)
	}

	if err := cmd.Run(); err != nil {
		// If context was cancelled due to timeout
		if execCtx.Err() == context.DeadlineExceeded {
			elapsedTime := time.Since(startTime).Milliseconds()
			return &domain.CompileResponse{
				Success: false,
				Error:   fmt.Sprintf("Execution timeout (limit: %d seconds)", s.pythontimeout),
				Time:    elapsedTime,
			}, nil
		}
		// Script failed, include error output
	}

	elapsedTime := time.Since(startTime).Milliseconds()

	// Prepare output
	output := stdout.String()
	if stderr.Len() > 0 {
		if output != "" {
			output += "\n"
		}
		output += "[stderr]\n" + stderr.String()
	}

	if output == "" {
		output = "Script executed successfully with no output"
	}

	return &domain.CompileResponse{
		Success: true,
		Output:  output,
		Time:    elapsedTime,
	}, nil
}
