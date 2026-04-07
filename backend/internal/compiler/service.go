package compiler

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	apperrors "github.com/codeweave/backend/pkg/errors"
)

// Service defines compile operations.
type Service interface {
	CompileCpp(ctx context.Context, req *CompileRequest) (*CompileResponse, error)
	CompilePython(ctx context.Context, req *CompileRequest) (*CompileResponse, error)
	GetMetrics() MetricsSnapshot
	Shutdown(ctx context.Context) error
}

type service struct {
	executor   *DockerExecutor
	workerPool *WorkerPool
	logger     *slog.Logger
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

// NewService creates a new compile service with Docker executor and worker pool.
func NewService(
	cppTimeout, pythonTimeout int,
	containerMemory string,
	containerCPUs float64,
	containerPidsMax, containerFsizeMax int64,
	numWorkers, queueSize int,
) Service {
	executor := NewDockerExecutor(
		"golang:1.21", // Container image with g++, python3, gcc
		containerMemory,
		containerCPUs,
		containerPidsMax,
		containerFsizeMax,
		cppTimeout,
		pythonTimeout,
	)

	// Start cleanup worker for orphaned containers
	executor.StartCleanupWorker()

	workerPool := NewWorkerPool(numWorkers, queueSize, executor)

	return &service{
		executor:   executor,
		workerPool: workerPool,
		logger:     slog.Default(),
	}
}

// CompileCpp compiles and executes C++ code in a Docker container.
func (s *service) CompileCpp(ctx context.Context, req *CompileRequest) (*CompileResponse, error) {
	if req.Code == "" {
		return nil, apperrors.NewValidationError("code is required")
	}

	startTime := time.Now()

	// Queue the submission
	resultChan := make(chan *ExecutionResult, 1)
	submission := &Submission{
		ID:       fmt.Sprintf("cpp-%d", time.Now().UnixNano()),
		Language: "cpp",
		Code:     req.Code,
		Input:    req.Input,
		Result:   resultChan,
	}

	if err := s.workerPool.Submit(submission); err != nil {
		return nil, apperrors.NewInternalError("failed to queue submission", err)
	}

	// Return 202 Accepted immediately
	return &CompileResponse{
		Success:      true,
		Output:       "Submission queued for processing",
		Time:         time.Since(startTime).Milliseconds(),
		SubmissionID: submission.ID,
		Status:       "QUEUED",
	}, nil
}

// CompilePython compiles and executes Python code in a Docker container.
func (s *service) CompilePython(ctx context.Context, req *CompileRequest) (*CompileResponse, error) {
	if req.Code == "" {
		return nil, apperrors.NewValidationError("code is required")
	}

	startTime := time.Now()

	// Queue the submission
	resultChan := make(chan *ExecutionResult, 1)
	submission := &Submission{
		ID:       fmt.Sprintf("py-%d", time.Now().UnixNano()),
		Language: "python",
		Code:     req.Code,
		Input:    req.Input,
		Result:   resultChan,
	}

	if err := s.workerPool.Submit(submission); err != nil {
		return nil, apperrors.NewInternalError("failed to queue submission", err)
	}

	// Return 202 Accepted immediately
	return &CompileResponse{
		Success:      true,
		Output:       "Submission queued for processing",
		Time:         time.Since(startTime).Milliseconds(),
		SubmissionID: submission.ID,
		Status:       "QUEUED",
	}, nil
}

// GetMetrics returns current system metrics
func (s *service) GetMetrics() MetricsSnapshot {
	return s.workerPool.GetMetrics()
}

// Shutdown gracefully shuts down the service
func (s *service) Shutdown(ctx context.Context) error {
	return s.workerPool.Shutdown(ctx)
}
