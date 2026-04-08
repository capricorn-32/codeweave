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

	return s.submitAndWait(ctx, "cpp", req)
}

// CompilePython compiles and executes Python code in a Docker container.
func (s *service) CompilePython(ctx context.Context, req *CompileRequest) (*CompileResponse, error) {
	if req.Code == "" {
		return nil, apperrors.NewValidationError("code is required")
	}

	return s.submitAndWait(ctx, "python", req)
}

func (s *service) submitAndWait(ctx context.Context, language string, req *CompileRequest) (*CompileResponse, error) {
	startTime := time.Now()

	resultChan := make(chan *ExecutionResult, 1)
	prefix := "py"
	if language == "cpp" {
		prefix = "cpp"
	}

	submission := &Submission{
		ID:       fmt.Sprintf("%s-%d", prefix, time.Now().UnixNano()),
		Language: language,
		Code:     req.Code,
		Input:    req.Input,
		Result:   resultChan,
	}

	if err := s.workerPool.Submit(submission); err != nil {
		return nil, apperrors.NewInternalError("failed to queue submission", err)
	}

	select {
	case <-ctx.Done():
		return nil, apperrors.NewInternalError("compile request cancelled", ctx.Err())
	case result := <-resultChan:
		response := &CompileResponse{
			Success:       result.Success,
			Output:        result.Output,
			Error:         result.Error,
			Time:          time.Since(startTime).Milliseconds(),
			SubmissionID:  submission.ID,
			Status:        "COMPLETED",
			ExecutionTime: result.ExecutionTime,
			Verdict:       result.Verdict,
		}

		if !result.Success && response.Output == "" {
			response.Output = result.Error
		}

		return response, nil
	}
}

// GetMetrics returns current system metrics
func (s *service) GetMetrics() MetricsSnapshot {
	return s.workerPool.GetMetrics()
}

// Shutdown gracefully shuts down the service
func (s *service) Shutdown(ctx context.Context) error {
	return s.workerPool.Shutdown(ctx)
}
