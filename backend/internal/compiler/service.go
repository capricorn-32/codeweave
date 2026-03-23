package compiler

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	apperrors "github.com/codeweave/backend/pkg/errors"
)

// Service defines compile operations.
type Service interface {
	CompileCpp(ctx context.Context, req *CompileRequest) (*CompileResponse, error)
	CompilePython(ctx context.Context, req *CompileRequest) (*CompileResponse, error)
}

type service struct {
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

// NewService creates a new compile service.
func NewService(cppTimeout, pythonTimeout int) Service {
	return &service{
		cpptimeout:    cppTimeout,
		pythontimeout: pythonTimeout,
	}
}

// CompileCpp compiles and executes C++ code.
func (s *service) CompileCpp(ctx context.Context, req *CompileRequest) (*CompileResponse, error) {
	if req.Code == "" {
		return nil, apperrors.NewValidationError("code is required")
	}

	startTime := time.Now()

	tempDir, err := os.MkdirTemp("", "codeweave-cpp-*")
	if err != nil {
		return nil, apperrors.NewInternalError("failed to create temp directory", err)
	}
	defer os.RemoveAll(tempDir)

	srcFile := filepath.Join(tempDir, "code.cpp")
	cppCode := normalizeCppCode(req.Code)
	if err := os.WriteFile(srcFile, []byte(cppCode), 0644); err != nil {
		return nil, apperrors.NewInternalError("failed to write source file", err)
	}

	exePath := filepath.Join(tempDir, "code")
	compileCmd := exec.CommandContext(ctx, "g++", "-o", exePath, srcFile, "-std=c++17", "-Wall")

	var compileStderr bytes.Buffer
	compileCmd.Stderr = &compileStderr

	if err := compileCmd.Run(); err != nil {
		elapsedTime := time.Since(startTime).Milliseconds()
		return &CompileResponse{
			Success: false,
			Error:   fmt.Sprintf("Compilation error: %s", compileStderr.String()),
			Time:    elapsedTime,
		}, nil
	}

	execCtx, cancel := context.WithTimeout(ctx, time.Duration(s.cpptimeout)*time.Second)
	defer cancel()

	execCmd := exec.CommandContext(execCtx, exePath)

	var stdout, stderr bytes.Buffer
	execCmd.Stdout = &stdout
	execCmd.Stderr = &stderr

	if req.Input != "" {
		execCmd.Stdin = bytes.NewBufferString(req.Input)
	}

	if err := execCmd.Run(); err != nil {
		if execCtx.Err() == context.DeadlineExceeded {
			elapsedTime := time.Since(startTime).Milliseconds()
			return &CompileResponse{
				Success: false,
				Error:   fmt.Sprintf("Execution timeout (limit: %d seconds)", s.cpptimeout),
				Time:    elapsedTime,
			}, nil
		}
	}

	elapsedTime := time.Since(startTime).Milliseconds()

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

	return &CompileResponse{
		Success: true,
		Output:  output,
		Time:    elapsedTime,
	}, nil
}

// CompilePython compiles and executes Python code.
func (s *service) CompilePython(ctx context.Context, req *CompileRequest) (*CompileResponse, error) {
	if req.Code == "" {
		return nil, apperrors.NewValidationError("code is required")
	}

	startTime := time.Now()

	tempDir, err := os.MkdirTemp("", "codeweave-python-*")
	if err != nil {
		return nil, apperrors.NewInternalError("failed to create temp directory", err)
	}
	defer os.RemoveAll(tempDir)

	scriptFile := filepath.Join(tempDir, "script.py")
	if err := os.WriteFile(scriptFile, []byte(req.Code), 0644); err != nil {
		return nil, apperrors.NewInternalError("failed to write script file", err)
	}

	execCtx, cancel := context.WithTimeout(ctx, time.Duration(s.pythontimeout)*time.Second)
	defer cancel()

	cmd := exec.CommandContext(execCtx, "python3", scriptFile)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if req.Input != "" {
		cmd.Stdin = bytes.NewBufferString(req.Input)
	}

	if err := cmd.Run(); err != nil {
		if execCtx.Err() == context.DeadlineExceeded {
			elapsedTime := time.Since(startTime).Milliseconds()
			return &CompileResponse{
				Success: false,
				Error:   fmt.Sprintf("Execution timeout (limit: %d seconds)", s.pythontimeout),
				Time:    elapsedTime,
			}, nil
		}
	}

	elapsedTime := time.Since(startTime).Milliseconds()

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

	return &CompileResponse{
		Success: true,
		Output:  output,
		Time:    elapsedTime,
	}, nil
}
