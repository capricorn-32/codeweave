package compiler

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// DockerExecutor handles secure code execution inside Docker containers
type DockerExecutor struct {
	containerImage        string
	containerMemory       string // e.g., "256m"
	containerCPUs         float64
	containerPidsMax      int64
	containerFsizeMax     int64
	cppTimeout            int
	pythonTimeout         int
	logger                *slog.Logger
	cleanupTickerInterval time.Duration
}

// ExecutionResult contains execution metadata
type ExecutionResult struct {
	Success       bool
	Output        string
	Error         string
	ExecutionTime int64 // milliseconds
	MemoryUsedKB  int64
	ContainerID   string
	Verdict       string // AC, WA, TLE, MLE, RE
}

// NewDockerExecutor creates a new Docker executor
func NewDockerExecutor(
	containerImage string,
	containerMemory string,
	containerCPUs float64,
	containerPidsMax int64,
	containerFsizeMax int64,
	cppTimeout, pythonTimeout int,
) *DockerExecutor {
	return &DockerExecutor{
		containerImage:        containerImage,
		containerMemory:       containerMemory,
		containerCPUs:         containerCPUs,
		containerPidsMax:      containerPidsMax,
		containerFsizeMax:     containerFsizeMax,
		cppTimeout:            cppTimeout,
		pythonTimeout:         pythonTimeout,
		logger:                slog.Default(),
		cleanupTickerInterval: 30 * time.Second,
	}
}

// ExecuteCpp compiles and runs C++ code in a Docker container
func (de *DockerExecutor) ExecuteCpp(ctx context.Context, code, input string) *ExecutionResult {
	startTime := time.Now()

	// Normalize code to use portable headers
	code = normalizeCppCode(code)

	// Create temp directory for source
	tempDir, err := os.MkdirTemp("", "codeweave-cpp-*")
	if err != nil {
		return &ExecutionResult{
			Success:       false,
			Error:         "Failed to create temp directory",
			ExecutionTime: 0,
			Verdict:       "RE",
		}
	}
	defer os.RemoveAll(tempDir)

	// Write source file
	srcFile := filepath.Join(tempDir, "code.cpp")
	if err := os.WriteFile(srcFile, []byte(code), 0644); err != nil {
		return &ExecutionResult{
			Success:       false,
			Error:         "Failed to write source file",
			ExecutionTime: 0,
			Verdict:       "RE",
		}
	}

	// Create input file if provided
	inputFile := ""
	if input != "" {
		inputFile = filepath.Join(tempDir, "input.txt")
		if err := os.WriteFile(inputFile, []byte(input), 0644); err != nil {
			return &ExecutionResult{
				Success:       false,
				Error:         "Failed to write input file",
				ExecutionTime: 0,
				Verdict:       "RE",
			}
		}
	}

	// Build Docker run command with security hardening
	containerID := fmt.Sprintf("codeweave-cpp-%d", time.Now().UnixNano())
	compileDockerArgs := []string{
		"run",
		"--rm",
		"--name", containerID,
		"--label", "codeweave.executor=true",
		"--memory", de.containerMemory,
		"--cpus", fmt.Sprintf("%.1f", de.containerCPUs),
		"--pids-limit", fmt.Sprintf("%d", de.containerPidsMax),
		"--network", "none",
		"--read-only",
		fmt.Sprintf("--tmpfs=/tmp:exec,size=64m"),
		"--ulimit", fmt.Sprintf("nproc=%d", de.containerPidsMax),
		"--ulimit", fmt.Sprintf("fsize=%d", de.containerFsizeMax),
		"--security-opt=no-new-privileges",
		"--user", "1000:1000",
		"-v", fmt.Sprintf("%s:/code", tempDir),
	}

	// Compile in container
	compileCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	compileCmdArgs := append(compileDockerArgs, de.containerImage,
		"sh", "-c", "g++ -o /code/code /code/code.cpp -std=c++17 -Wall")

	compileCmd := exec.CommandContext(compileCtx, "docker", compileCmdArgs...)
	var compileStderr bytes.Buffer
	compileCmd.Stderr = &compileStderr

	if err := compileCmd.Run(); err != nil {
		elapsedTime := time.Since(startTime).Milliseconds()
		return &ExecutionResult{
			Success:       false,
			Error:         fmt.Sprintf("Compilation failed: %s", compileStderr.String()),
			ExecutionTime: elapsedTime,
			ContainerID:   containerID,
			Verdict:       "RE",
		}
	}

	// Execute compiled binary with timeout
	execCtx, execCancel := context.WithTimeout(context.Background(), time.Duration(de.cppTimeout)*time.Second)
	defer execCancel()

	// Build execution command
	execShCmd := "/code/code"
	if inputFile != "" {
		execShCmd = fmt.Sprintf("/code/code < /code/input.txt")
	}

	execDockerArgs := []string{
		"run",
		"--rm",
		"--name", containerID,
		"--label", "codeweave.executor=true",
		"--memory", de.containerMemory,
		"--cpus", fmt.Sprintf("%.1f", de.containerCPUs),
		"--pids-limit", fmt.Sprintf("%d", de.containerPidsMax),
		"--network", "none",
		"--read-only",
		fmt.Sprintf("--tmpfs=/tmp:exec,size=64m"),
		"--ulimit", fmt.Sprintf("nproc=%d", de.containerPidsMax),
		"--ulimit", fmt.Sprintf("fsize=%d", de.containerFsizeMax),
		"--security-opt=no-new-privileges",
		"--user", "1000:1000",
		"-v", fmt.Sprintf("%s:/code:ro", tempDir),
		de.containerImage,
		"sh", "-c", execShCmd,
	}
	execCmd := exec.CommandContext(execCtx, "docker", execDockerArgs...)

	var stdout, stderr bytes.Buffer
	execCmd.Stdout = &stdout
	execCmd.Stderr = &stderr

	err = execCmd.Run()
	totalTime := time.Since(startTime).Milliseconds()

	// Handle timeout
	if execCtx.Err() == context.DeadlineExceeded {
		de.logger.Warn("Execution timeout", slog.String("container", containerID), slog.Duration("timeout", time.Duration(de.cppTimeout)*time.Second))
		de.cleanupContainer(containerID)
		return &ExecutionResult{
			Success:       false,
			Error:         fmt.Sprintf("Time Limit Exceeded (%d seconds)", de.cppTimeout),
			ExecutionTime: totalTime,
			ContainerID:   containerID,
			Verdict:       "TLE",
		}
	}

	stderrStr := stderr.String()
	stdoutStr := stdout.String()

	// Check for runtime errors
	if err != nil {
		runtimeErr := strings.TrimSpace(stderrStr)
		if runtimeErr == "" {
			runtimeErr = strings.TrimSpace(stdoutStr)
		}
		if runtimeErr == "" {
			runtimeErr = "Runtime execution failed"
		}

		return &ExecutionResult{
			Success:       false,
			Error:         runtimeErr,
			ExecutionTime: totalTime,
			ContainerID:   containerID,
			Verdict:       "RE",
		}
	}

	// Check for memory limit exceeded
	if strings.Contains(stderrStr, "Cannot allocate memory") || strings.Contains(stdoutStr, "std::bad_alloc") {
		return &ExecutionResult{
			Success:       false,
			Error:         "Memory Limit Exceeded",
			ExecutionTime: totalTime,
			ContainerID:   containerID,
			Verdict:       "MLE",
		}
	}

	output := strings.TrimSpace(stdoutStr)
	if strings.TrimSpace(stderrStr) != "" {
		if output != "" {
			output += "\n[stderr]\n" + strings.TrimSpace(stderrStr)
		} else {
			output = "[stderr]\n" + strings.TrimSpace(stderrStr)
		}
	}

	if output == "" {
		output = "Program executed successfully with no output"
	}

	return &ExecutionResult{
		Success:       true,
		Output:        output,
		ExecutionTime: totalTime,
		ContainerID:   containerID,
		Verdict:       "AC",
	}
}

// ExecutePython runs Python code in a Docker container
func (de *DockerExecutor) ExecutePython(ctx context.Context, code, input string) *ExecutionResult {
	startTime := time.Now()

	// Create temp directory
	tempDir, err := os.MkdirTemp("", "codeweave-python-*")
	if err != nil {
		return &ExecutionResult{
			Success:       false,
			Error:         "Failed to create temp directory",
			ExecutionTime: 0,
			Verdict:       "RE",
		}
	}
	defer os.RemoveAll(tempDir)

	// Write script file
	scriptFile := filepath.Join(tempDir, "script.py")
	if err := os.WriteFile(scriptFile, []byte(code), 0644); err != nil {
		return &ExecutionResult{
			Success:       false,
			Error:         "Failed to write script file",
			ExecutionTime: 0,
			Verdict:       "RE",
		}
	}

	// Create input file if provided
	inputFile := ""
	if input != "" {
		inputFile = filepath.Join(tempDir, "input.txt")
		if err := os.WriteFile(inputFile, []byte(input), 0644); err != nil {
			return &ExecutionResult{
				Success:       false,
				Error:         "Failed to write input file",
				ExecutionTime: 0,
				Verdict:       "RE",
			}
		}
	}

	// Build Docker run command
	containerID := fmt.Sprintf("codeweave-py-%d", time.Now().UnixNano())
	dockerArgs := []string{
		"run",
		"--rm",
		"--name", containerID,
		"--label", "codeweave.executor=true",
		"--memory", de.containerMemory,
		"--cpus", fmt.Sprintf("%.1f", de.containerCPUs),
		"--pids-limit", fmt.Sprintf("%d", de.containerPidsMax),
		"--network", "none",
		"--read-only",
		fmt.Sprintf("--tmpfs=/tmp:exec,size=64m"),
		"--ulimit", fmt.Sprintf("nproc=%d", de.containerPidsMax),
		"--ulimit", fmt.Sprintf("fsize=%d", de.containerFsizeMax),
		"--security-opt=no-new-privileges",
		"--user", "1000:1000",
		"-v", fmt.Sprintf("%s:/code:ro", tempDir),
	}

	// Execute Python script with timeout
	execCtx, cancel := context.WithTimeout(context.Background(), time.Duration(de.pythonTimeout)*time.Second)
	defer cancel()

	// Build execution command
	execShCmd := "cd /tmp && python3 /code/script.py"
	if inputFile != "" {
		execShCmd = fmt.Sprintf("cd /tmp && python3 /code/script.py < /code/input.txt")
	}

	execDockerArgs := append(dockerArgs, de.containerImage, "sh", "-c", execShCmd)
	execCmd := exec.CommandContext(execCtx, "docker", execDockerArgs...)

	var stdout, stderr bytes.Buffer
	execCmd.Stdout = &stdout
	execCmd.Stderr = &stderr

	err = execCmd.Run()
	totalTime := time.Since(startTime).Milliseconds()

	// Handle timeout
	if execCtx.Err() == context.DeadlineExceeded {
		de.logger.Warn("Python execution timeout", slog.String("container", containerID), slog.Duration("timeout", time.Duration(de.pythonTimeout)*time.Second))
		de.cleanupContainer(containerID)
		return &ExecutionResult{
			Success:       false,
			Error:         fmt.Sprintf("Time Limit Exceeded (%d seconds)", de.pythonTimeout),
			ExecutionTime: totalTime,
			ContainerID:   containerID,
			Verdict:       "TLE",
		}
	}

	// Check for memory limit exceeded
	if strings.Contains(stderr.String(), "MemoryError") {
		return &ExecutionResult{
			Success:       false,
			Error:         "Memory Limit Exceeded",
			ExecutionTime: totalTime,
			ContainerID:   containerID,
			Verdict:       "MLE",
		}
	}

	stderrStr := stderr.String()
	stdoutStr := stdout.String()

	// Check for runtime errors
	if err != nil {
		runtimeErr := strings.TrimSpace(stderrStr)
		if runtimeErr == "" {
			runtimeErr = strings.TrimSpace(stdoutStr)
		}
		if runtimeErr == "" {
			runtimeErr = "Runtime execution failed"
		}

		return &ExecutionResult{
			Success:       false,
			Error:         runtimeErr,
			ExecutionTime: totalTime,
			ContainerID:   containerID,
			Verdict:       "RE",
		}
	}

	output := strings.TrimSpace(stdoutStr)
	if strings.TrimSpace(stderrStr) != "" {
		if output != "" {
			output += "\n[stderr]\n" + strings.TrimSpace(stderrStr)
		} else {
			output = "[stderr]\n" + strings.TrimSpace(stderrStr)
		}
	}

	if output == "" {
		output = "Script executed successfully with no output"
	}

	return &ExecutionResult{
		Success:       true,
		Output:        output,
		ExecutionTime: totalTime,
		ContainerID:   containerID,
		Verdict:       "AC",
	}
}

// cleanupContainer removes a Docker container
func (de *DockerExecutor) cleanupContainer(containerID string) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "docker", "rm", "-f", containerID)
	if err := cmd.Run(); err != nil {
		de.logger.Error("Failed to cleanup container", slog.String("container", containerID), slog.Any("error", err))
	}
}

// CleanupOrphanedContainers removes containers older than maxAge
func (de *DockerExecutor) CleanupOrphanedContainers(maxAge time.Duration) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Only prune stopped containers created by the compiler executor.
	// This prevents accidental deletion of app services such as backend/postgres/redis.
	untilFilter := fmt.Sprintf("until=%ds", int(maxAge.Seconds()))
	cmd := exec.CommandContext(
		ctx,
		"docker", "container", "prune", "-f",
		"--filter", "label=codeweave.executor=true",
		"--filter", untilFilter,
	)
	output, err := cmd.CombinedOutput()
	if err != nil {
		de.logger.Error("Failed to prune executor containers", slog.Any("error", err), slog.String("output", string(output)))
		return
	}

	de.logger.Debug("Pruned executor containers", slog.String("result", strings.TrimSpace(string(output))))
}

// StartCleanupWorker starts a background goroutine to clean up orphaned containers
func (de *DockerExecutor) StartCleanupWorker() {
	ticker := time.NewTicker(de.cleanupTickerInterval)
	go func() {
		defer ticker.Stop()
		for range ticker.C {
			de.CleanupOrphanedContainers(60 * time.Second)
		}
	}()
}
