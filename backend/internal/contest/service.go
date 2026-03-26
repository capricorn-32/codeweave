package contest

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	apperrors "github.com/codeweave/backend/pkg/errors"
	"github.com/google/uuid"
)

type CreateContestInput struct {
	Title       string
	Description string
	StartsAt    time.Time
	EndsAt      time.Time
}

type UpdateContestInput struct {
	Title       string
	Description string
	StartsAt    time.Time
	EndsAt      time.Time
}

type CreateProblemInput struct {
	Title           string
	Difficulty      string
	Statement       string
	OutputFormat    string
	Constraints     []string
	Examples        []ProblemExample
	FunctionName    string
	SampleTests     []TestCase
	HiddenTests     []TestCase
	CorrectSolution string
	Language        string
}

type SolveProblemInput struct {
	Code string
}

type Service interface {
	CreateContest(ctx context.Context, ownerID string, input CreateContestInput) (*Contest, error)
	UpdateContest(ctx context.Context, ownerID, contestID string, input UpdateContestInput) (*Contest, error)
	DeleteContest(ctx context.Context, ownerID, contestID string) error
	DeleteProblem(ctx context.Context, ownerID, contestID, problemID string) error
	ListUpcoming(ctx context.Context) ([]*Contest, error)
	ListOngoing(ctx context.Context) ([]*Contest, error)
	ListByOwner(ctx context.Context, ownerID string) ([]*Contest, error)
	GetContestView(ctx context.Context, contestID, viewerID string) (*ContestView, error)
	ListProblems(ctx context.Context, contestID, viewerID string) ([]*Problem, error)
	GetProblem(ctx context.Context, contestID, problemID, viewerID string) (*Problem, error)
	CreateProblem(ctx context.Context, ownerID, contestID string, input CreateProblemInput, hiddenZip []byte) (*Problem, error)
	RunSamples(ctx context.Context, userID, contestID, problemID string, input SolveProblemInput) (*Submission, error)
	SubmitSolution(ctx context.Context, userID, contestID, problemID string, input SolveProblemInput) (*Submission, error)
	ListSubmissions(ctx context.Context, userID, contestID, problemID string, limit int) ([]*Submission, error)
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) CreateContest(ctx context.Context, ownerID string, input CreateContestInput) (*Contest, error) {
	if strings.TrimSpace(input.Title) == "" {
		return nil, apperrors.NewValidationError("contest title is required")
	}
	if !input.EndsAt.After(input.StartsAt) {
		return nil, apperrors.NewValidationError("contest end time must be after start time")
	}

	contest := &Contest{
		ID:          uuid.New().String(),
		Title:       strings.TrimSpace(input.Title),
		Description: strings.TrimSpace(input.Description),
		OwnerID:     ownerID,
		StartsAt:    input.StartsAt,
		EndsAt:      input.EndsAt,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.repo.CreateContest(ctx, contest); err != nil {
		return nil, err
	}

	return contest, nil
}

func (s *service) UpdateContest(ctx context.Context, ownerID, contestID string, input UpdateContestInput) (*Contest, error) {
	if strings.TrimSpace(input.Title) == "" {
		return nil, apperrors.NewValidationError("contest title is required")
	}
	if !input.EndsAt.After(input.StartsAt) {
		return nil, apperrors.NewValidationError("contest end time must be after start time")
	}

	contest, err := s.repo.GetByID(ctx, contestID)
	if err != nil {
		return nil, err
	}

	if contest.OwnerID != ownerID {
		return nil, apperrors.NewUnauthorizedError("only contest owner can update contest")
	}
	if contestIsEnded(contest.EndsAt) {
		return nil, apperrors.NewValidationError("contest has already ended and cannot be edited")
	}

	contest.Title = strings.TrimSpace(input.Title)
	contest.Description = strings.TrimSpace(input.Description)
	contest.StartsAt = input.StartsAt
	contest.EndsAt = input.EndsAt
	contest.UpdatedAt = time.Now()

	if err := s.repo.UpdateContest(ctx, contest); err != nil {
		return nil, err
	}

	return contest, nil
}

func contestIsStarted(startsAt time.Time) bool {
	return !startsAt.After(time.Now())
}

func contestIsEnded(endsAt time.Time) bool {
	return !endsAt.After(time.Now())
}

func (s *service) DeleteContest(ctx context.Context, ownerID, contestID string) error {
	contest, err := s.repo.GetByID(ctx, contestID)
	if err != nil {
		return err
	}

	if contest.OwnerID != ownerID {
		return apperrors.NewUnauthorizedError("only contest owner can delete contest")
	}
	if contestIsStarted(contest.StartsAt) {
		return apperrors.NewValidationError("contest has already started and cannot be deleted")
	}

	return s.repo.DeleteContest(ctx, contestID)
}

func (s *service) DeleteProblem(ctx context.Context, ownerID, contestID, problemID string) error {
	contest, err := s.repo.GetByID(ctx, contestID)
	if err != nil {
		return err
	}

	if contest.OwnerID != ownerID {
		return apperrors.NewUnauthorizedError("only contest owner can delete problems")
	}
	if contestIsEnded(contest.EndsAt) {
		return apperrors.NewValidationError("contest has already ended and cannot be edited")
	}

	if _, err := s.repo.GetProblemByID(ctx, contestID, problemID); err != nil {
		return err
	}

	return s.repo.DeleteProblem(ctx, contestID, problemID)
}

func (s *service) ListUpcoming(ctx context.Context) ([]*Contest, error) {
	return s.repo.ListUpcoming(ctx, time.Now(), 20)
}

func (s *service) ListOngoing(ctx context.Context) ([]*Contest, error) {
	return s.repo.ListOngoing(ctx, time.Now(), 20)
}

func (s *service) ListByOwner(ctx context.Context, ownerID string) ([]*Contest, error) {
	return s.repo.ListByOwner(ctx, ownerID, 30)
}

func (s *service) GetContestView(ctx context.Context, contestID, viewerID string) (*ContestView, error) {
	contest, err := s.repo.GetByID(ctx, contestID)
	if err != nil {
		return nil, err
	}

	isOwner := contest.OwnerID == viewerID
	problems, err := s.repo.ListProblems(ctx, contestID)
	if err != nil {
		return nil, err
	}

	for _, problem := range problems {
		sampleTests, sampleErr := s.repo.ListTestCases(ctx, problem.ID, "sample")
		if sampleErr != nil {
			return nil, sampleErr
		}
		problem.SampleTests = sampleTests

		if isOwner {
			hiddenTests, hiddenErr := s.repo.ListTestCases(ctx, problem.ID, "hidden")
			if hiddenErr != nil {
				return nil, hiddenErr
			}
			problem.HiddenTests = hiddenTests
		} else {
			problem.HiddenTests = nil
		}
	}

	contest.Problems = problems

	return &ContestView{Contest: contest, IsOwner: isOwner}, nil
}

func (s *service) ListProblems(ctx context.Context, contestID, viewerID string) ([]*Problem, error) {
	view, err := s.GetContestView(ctx, contestID, viewerID)
	if err != nil {
		return nil, err
	}
	return view.Contest.Problems, nil
}

func (s *service) GetProblem(ctx context.Context, contestID, problemID, viewerID string) (*Problem, error) {
	contest, err := s.repo.GetByID(ctx, contestID)
	if err != nil {
		return nil, err
	}

	problem, err := s.repo.GetProblemByID(ctx, contestID, problemID)
	if err != nil {
		return nil, err
	}

	sampleTests, sampleErr := s.repo.ListTestCases(ctx, problem.ID, "sample")
	if sampleErr != nil {
		return nil, sampleErr
	}
	problem.SampleTests = sampleTests

	if contest.OwnerID == viewerID {
		hiddenTests, hiddenErr := s.repo.ListTestCases(ctx, problem.ID, "hidden")
		if hiddenErr != nil {
			return nil, hiddenErr
		}
		problem.HiddenTests = hiddenTests
	} else {
		problem.HiddenTests = nil
	}

	return problem, nil
}

func parseZipTestKey(name string, prefix string) (string, bool) {
	base := strings.ToLower(filepath.Base(name))
	if !strings.HasPrefix(base, prefix) {
		return "", false
	}

	token := strings.TrimPrefix(base, prefix)
	token = strings.TrimSpace(token)
	if token == "" {
		return "", false
	}

	if dot := strings.Index(token, "."); dot > 0 {
		token = token[:dot]
	}

	if token == "" {
		return "", false
	}

	return token, true
}

func parseNumberArray(raw string) ([]float64, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return []float64{}, nil
	}

	if strings.HasPrefix(trimmed, "[") {
		var out []float64
		if err := json.Unmarshal([]byte(trimmed), &out); err == nil {
			return out, nil
		}
	}

	parts := strings.FieldsFunc(trimmed, func(r rune) bool {
		return r == ',' || unicode.IsSpace(r)
	})
	result := make([]float64, 0, len(parts))
	for _, part := range parts {
		item := strings.TrimSpace(part)
		if item == "" {
			continue
		}

		value, err := strconv.ParseFloat(item, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid numeric value: %s", item)
		}
		result = append(result, value)
	}

	return result, nil
}

func formatCodeforcesInput(values []float64) string {
	if len(values) == 0 {
		return "\n"
	}

	parts := make([]string, 0, len(values))
	for _, value := range values {
		if math.Mod(value, 1) == 0 {
			parts = append(parts, strconv.FormatInt(int64(value), 10))
			continue
		}
		parts = append(parts, strconv.FormatFloat(value, 'f', -1, 64))
	}

	return strings.Join(parts, " ") + "\n"
}

func compileCppSubmission(ctx context.Context, code string) (string, string, error) {
	log.Printf("[judge] compile start: language=cpp code_size=%d", len(code))

	tempDir, err := os.MkdirTemp("", "codeweave-submit-cpp-")
	if err != nil {
		log.Printf("[judge] compile setup failed: %v", err)
		return "", "", apperrors.NewInternalError("failed to prepare cpp runtime", err)
	}

	sourcePath := filepath.Join(tempDir, "solution.cpp")
	binaryPath := filepath.Join(tempDir, "solution")
	if writeErr := os.WriteFile(sourcePath, []byte(code), 0600); writeErr != nil {
		_ = os.RemoveAll(tempDir)
		log.Printf("[judge] compile write failed: %v", writeErr)
		return "", "", apperrors.NewInternalError("failed to write cpp solution", writeErr)
	}

	compile := exec.CommandContext(ctx, "g++", "-std=c++17", "-O2", sourcePath, "-o", binaryPath)
	compileOut, compileErr := compile.CombinedOutput()
	if compileErr != nil {
		_ = os.RemoveAll(tempDir)
		message := strings.TrimSpace(string(compileOut))
		if message == "" {
			message = compileErr.Error()
		}
		log.Printf("[judge] compile failed: %s", message)
		return "", "", apperrors.NewValidationError(message)
	}

	log.Printf("[judge] compile success: binary=%s", binaryPath)

	return tempDir, binaryPath, nil
}

func runCppSubmission(ctx context.Context, binaryPath string, input []float64) ([]float64, error) {
	stdinPayload := formatCodeforcesInput(input)
	log.Printf("[judge] run case start: binary=%s stdin=%q", binaryPath, strings.TrimSpace(stdinPayload))

	cmd := exec.CommandContext(ctx, binaryPath)
	cmd.Stdin = strings.NewReader(stdinPayload)
	output, runErr := cmd.CombinedOutput()
	if runErr != nil {
		message := strings.TrimSpace(string(output))
		if message == "" {
			message = runErr.Error()
		}
		log.Printf("[judge] run case failed: %s", message)
		return nil, apperrors.NewValidationError(message)
	}

	rawOutput := strings.TrimSpace(string(output))
	log.Printf("[judge] run case raw output: %q", rawOutput)

	parsed, parseErr := parseNumberArray(rawOutput)
	if parseErr != nil {
		log.Printf("[judge] run case parse failed: %v", parseErr)
		return nil, apperrors.NewValidationError("solution output format is invalid")
	}

	log.Printf("[judge] run case parsed output: %v", parsed)

	return parsed, nil
}

func parseHiddenTestZip(data []byte) ([]TestCase, error) {
	if len(data) == 0 {
		return nil, apperrors.NewValidationError("hidden testcase zip is required")
	}

	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, apperrors.NewValidationError("invalid hidden testcase zip")
	}

	type pair struct {
		in  string
		out string
	}

	pairs := map[string]*pair{}

	for _, file := range reader.File {
		if file.FileInfo().IsDir() {
			continue
		}

		contentReader, openErr := file.Open()
		if openErr != nil {
			return nil, apperrors.NewInternalError("failed to read zip file", openErr)
		}

		buf := new(bytes.Buffer)
		_, copyErr := buf.ReadFrom(contentReader)
		closeErr := contentReader.Close()
		if copyErr != nil {
			return nil, apperrors.NewInternalError("failed reading testcase file", copyErr)
		}
		if closeErr != nil {
			return nil, apperrors.NewInternalError("failed closing testcase file", closeErr)
		}

		content := strings.TrimSpace(buf.String())
		if key, ok := parseZipTestKey(file.Name, "test_"); ok {
			if _, exists := pairs[key]; !exists {
				pairs[key] = &pair{}
			}
			pairs[key].in = content
			continue
		}

		if key, ok := parseZipTestKey(file.Name, "out_"); ok {
			if _, exists := pairs[key]; !exists {
				pairs[key] = &pair{}
			}
			pairs[key].out = content
		}
	}

	if len(pairs) == 0 {
		return nil, apperrors.NewValidationError("zip must contain test_X and out_X files")
	}

	keys := make([]string, 0, len(pairs))
	for key := range pairs {
		keys = append(keys, key)
	}

	sort.Slice(keys, func(i, j int) bool {
		ai, aErr := strconv.Atoi(keys[i])
		bi, bErr := strconv.Atoi(keys[j])
		if aErr == nil && bErr == nil {
			return ai < bi
		}
		return keys[i] < keys[j]
	})

	hiddenTests := make([]TestCase, 0, len(keys))
	for index, key := range keys {
		entry := pairs[key]
		if strings.TrimSpace(entry.in) == "" || strings.TrimSpace(entry.out) == "" {
			return nil, apperrors.NewValidationError("each test_X must have a corresponding out_X")
		}

		input, inputErr := parseNumberArray(entry.in)
		if inputErr != nil {
			return nil, apperrors.NewValidationError("hidden testcase input format is invalid")
		}

		expected, expectedErr := parseNumberArray(entry.out)
		if expectedErr != nil {
			return nil, apperrors.NewValidationError("hidden testcase output format is invalid")
		}

		hiddenTests = append(hiddenTests, TestCase{
			ID:       uuid.New().String(),
			CaseType: "hidden",
			Order:    index,
			Input:    input,
			Expected: expected,
		})
	}

	return hiddenTests, nil
}

func normalizeHiddenTestCases(tests []TestCase) ([]TestCase, error) {
	if len(tests) == 0 {
		return nil, apperrors.NewValidationError("at least one hidden testcase is required")
	}

	normalized := make([]TestCase, 0, len(tests))
	for index, test := range tests {
		if len(test.Input) == 0 && len(test.Expected) == 0 {
			return nil, apperrors.NewValidationError("hidden testcase input and expected output are required")
		}

		normalized = append(normalized, TestCase{
			ID:          uuid.New().String(),
			CaseType:    "hidden",
			Order:       index,
			Input:       test.Input,
			Expected:    test.Expected,
			Explanation: strings.TrimSpace(test.Explanation),
		})
	}

	return normalized, nil
}

func runJavascriptSolution(ctx context.Context, code, functionName string, input []float64) ([]float64, error) {
	inputJSON, err := json.Marshal(input)
	if err != nil {
		return nil, apperrors.NewInternalError("failed to encode testcase input", err)
	}

	safeFunctionName, marshalErr := json.Marshal(functionName)
	if marshalErr != nil {
		return nil, apperrors.NewInternalError("failed to encode function name", marshalErr)
	}

	script := fmt.Sprintf(`
%s
const fnName = %s;
if (typeof globalThis[fnName] !== 'function') {
  throw new Error('Function ' + fnName + ' is not defined');
}
const input = JSON.parse(process.argv[1]);
const result = globalThis[fnName](input);
if (!Array.isArray(result) || result.some((x) => typeof x !== 'number' || Number.isNaN(x))) {
  throw new Error(fnName + ' must return an array of numbers');
}
console.log(JSON.stringify(result));
`, code, string(safeFunctionName))

	cmd := exec.CommandContext(ctx, "node", "-e", script, string(inputJSON))
	output, runErr := cmd.CombinedOutput()
	if runErr != nil {
		message := strings.TrimSpace(string(output))
		if message == "" {
			message = runErr.Error()
		}
		return nil, apperrors.NewValidationError(message)
	}

	parsed := make([]float64, 0)
	if unmarshalErr := json.Unmarshal(bytes.TrimSpace(output), &parsed); unmarshalErr != nil {
		return nil, apperrors.NewValidationError("solution output format is invalid")
	}

	return parsed, nil
}

type correctSolutionRunner interface {
	Run(ctx context.Context, input []float64) ([]float64, error)
	Close()
}

type functionRunner struct {
	command      string
	code         string
	functionName string
}

func (r *functionRunner) Run(ctx context.Context, input []float64) ([]float64, error) {
	inputJSON, err := json.Marshal(input)
	if err != nil {
		return nil, apperrors.NewInternalError("failed to encode testcase input", err)
	}

	safeFunctionName, marshalErr := json.Marshal(r.functionName)
	if marshalErr != nil {
		return nil, apperrors.NewInternalError("failed to encode function name", marshalErr)
	}

	var script string
	if r.command == "node" {
		script = fmt.Sprintf(`
%s
const fnName = %s;
if (typeof globalThis[fnName] !== 'function') {
  throw new Error('Function ' + fnName + ' is not defined');
}
const input = JSON.parse(process.argv[1]);
const result = globalThis[fnName](input);
if (!Array.isArray(result) || result.some((x) => typeof x !== 'number' || Number.isNaN(x))) {
  throw new Error(fnName + ' must return an array of numbers');
}
console.log(JSON.stringify(result));
`, r.code, string(safeFunctionName))
	} else {
		script = fmt.Sprintf(`
%s
import json
import sys

fn_name = json.loads(%s)
if fn_name not in globals() or not callable(globals()[fn_name]):
    raise Exception(f"Function {fn_name} is not defined")

input_data = json.loads(sys.argv[1])
result = globals()[fn_name](input_data)
if not isinstance(result, list) or any((not isinstance(x, (int, float))) for x in result):
    raise Exception(f"{fn_name} must return an array of numbers")
print(json.dumps(result))
`, r.code, string(safeFunctionName))
	}

	args := []string{"-c", script, string(inputJSON)}
	if r.command == "node" {
		args = []string{"-e", script, string(inputJSON)}
	}

	cmd := exec.CommandContext(ctx, r.command, args...)
	output, runErr := cmd.CombinedOutput()
	if runErr != nil {
		message := strings.TrimSpace(string(output))
		if message == "" {
			message = runErr.Error()
		}
		return nil, apperrors.NewValidationError(message)
	}

	parsed := make([]float64, 0)
	if unmarshalErr := json.Unmarshal(bytes.TrimSpace(output), &parsed); unmarshalErr != nil {
		return nil, apperrors.NewValidationError("solution output format is invalid")
	}

	return parsed, nil
}

func (r *functionRunner) Close() {}

type compiledRunner struct {
	tempDir string
	runCmd  []string
}

func (r *compiledRunner) Run(ctx context.Context, input []float64) ([]float64, error) {
	if len(r.runCmd) == 0 {
		return nil, apperrors.NewInternalError("runtime command is not configured", nil)
	}

	stdinPayload := formatCodeforcesInput(input)
	log.Printf("[judge] correct solution run: stdin=%q", strings.TrimSpace(stdinPayload))

	cmd := exec.CommandContext(ctx, r.runCmd[0], r.runCmd[1:]...)
	cmd.Stdin = strings.NewReader(stdinPayload)
	cmd.Dir = r.tempDir
	output, runErr := cmd.CombinedOutput()
	if runErr != nil {
		message := strings.TrimSpace(string(output))
		if message == "" {
			message = runErr.Error()
		}
		return nil, apperrors.NewValidationError(message)
	}

	trimmed := strings.TrimSpace(string(output))
	parsed := make([]float64, 0)
	if err := json.Unmarshal([]byte(trimmed), &parsed); err == nil {
		return parsed, nil
	}

	fallback, parseErr := parseNumberArray(trimmed)
	if parseErr != nil {
		return nil, apperrors.NewValidationError("solution output format is invalid")
	}

	return fallback, nil
}

func (r *compiledRunner) Close() {
	if r.tempDir != "" {
		_ = os.RemoveAll(r.tempDir)
	}
}

var javaClassPattern = regexp.MustCompile(`(?m)public\s+class\s+([A-Za-z_][A-Za-z0-9_]*)`)

func buildCorrectSolutionRunner(ctx context.Context, code, language, functionName string) (correctSolutionRunner, error) {
	lang := strings.ToLower(strings.TrimSpace(language))
	if lang == "" {
		lang = ".js"
	}

	switch lang {
	case ".js", "js", "javascript":
		return &functionRunner{command: "node", code: code, functionName: functionName}, nil
	case ".py", "py", "python":
		return &functionRunner{command: "python3", code: code, functionName: functionName}, nil
	case ".cpp", ".cc", ".cxx", "cpp", "c++":
		tempDir, err := os.MkdirTemp("", "codeweave-cpp-")
		if err != nil {
			return nil, apperrors.NewInternalError("failed to prepare cpp runtime", err)
		}

		sourcePath := filepath.Join(tempDir, "solution.cpp")
		binaryPath := filepath.Join(tempDir, "solution")
		if writeErr := os.WriteFile(sourcePath, []byte(code), 0600); writeErr != nil {
			_ = os.RemoveAll(tempDir)
			return nil, apperrors.NewInternalError("failed to write cpp solution", writeErr)
		}

		compile := exec.CommandContext(ctx, "g++", "-std=c++17", "-O2", sourcePath, "-o", binaryPath)
		compileOut, compileErr := compile.CombinedOutput()
		if compileErr != nil {
			_ = os.RemoveAll(tempDir)
			message := strings.TrimSpace(string(compileOut))
			if message == "" {
				message = compileErr.Error()
			}
			return nil, apperrors.NewValidationError(message)
		}

		return &compiledRunner{tempDir: tempDir, runCmd: []string{binaryPath}}, nil
	case ".java", "java":
		tempDir, err := os.MkdirTemp("", "codeweave-java-")
		if err != nil {
			return nil, apperrors.NewInternalError("failed to prepare java runtime", err)
		}

		className := "Main"
		match := javaClassPattern.FindStringSubmatch(code)
		if len(match) > 1 {
			className = match[1]
		}

		sourcePath := filepath.Join(tempDir, className+".java")
		if writeErr := os.WriteFile(sourcePath, []byte(code), 0600); writeErr != nil {
			_ = os.RemoveAll(tempDir)
			return nil, apperrors.NewInternalError("failed to write java solution", writeErr)
		}

		compile := exec.CommandContext(ctx, "javac", sourcePath)
		compile.Dir = tempDir
		compileOut, compileErr := compile.CombinedOutput()
		if compileErr != nil {
			_ = os.RemoveAll(tempDir)
			message := strings.TrimSpace(string(compileOut))
			if message == "" {
				message = compileErr.Error()
			}
			return nil, apperrors.NewValidationError(message)
		}

		return &compiledRunner{tempDir: tempDir, runCmd: []string{"java", "-cp", tempDir, className}}, nil
	default:
		return nil, apperrors.NewValidationError("unsupported correct solution language")
	}
}

func isSameArray(left, right []float64) bool {
	if len(left) != len(right) {
		return false
	}

	for i := range left {
		if left[i] != right[i] {
			return false
		}
	}

	return true
}

func (s *service) RunSamples(ctx context.Context, userID, contestID, problemID string, input SolveProblemInput) (*Submission, error) {
	return s.evaluateAndStoreSubmission(ctx, userID, contestID, problemID, input, true)
}

func (s *service) SubmitSolution(ctx context.Context, userID, contestID, problemID string, input SolveProblemInput) (*Submission, error) {
	return s.evaluateAndStoreSubmission(ctx, userID, contestID, problemID, input, false)
}

func (s *service) ListSubmissions(ctx context.Context, userID, contestID, problemID string, limit int) ([]*Submission, error) {
	contest, err := s.repo.GetByID(ctx, contestID)
	if err != nil {
		return nil, err
	}
	if contest.OwnerID != userID && contest.StartsAt.After(time.Now()) {
		return nil, apperrors.NewValidationError("contest has not started yet")
	}

	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	if _, err := s.repo.GetProblemByID(ctx, contestID, problemID); err != nil {
		return nil, err
	}

	return s.repo.ListSubmissions(ctx, userID, contestID, problemID, limit)
}

func (s *service) evaluateAndStoreSubmission(ctx context.Context, userID, contestID, problemID string, input SolveProblemInput, sampleOnly bool) (*Submission, error) {
	code := strings.TrimSpace(input.Code)
	if code == "" {
		log.Printf("[judge] reject empty code: user=%s contest=%s problem=%s sample_only=%t", userID, contestID, problemID, sampleOnly)
		return nil, apperrors.NewValidationError("code is required")
	}

	log.Printf(
		"[judge] evaluate start: user=%s contest=%s problem=%s sample_only=%t code_size=%d",
		userID,
		contestID,
		problemID,
		sampleOnly,
		len(code),
	)

	contest, err := s.repo.GetByID(ctx, contestID)
	if err != nil {
		return nil, err
	}

	isOwner := contest.OwnerID == userID
	if !isOwner && contest.StartsAt.After(time.Now()) {
		log.Printf("[judge] blocked: contest not started user=%s contest=%s", userID, contestID)
		return nil, apperrors.NewValidationError("contest has not started yet")
	}
	if !sampleOnly && !isOwner && contestIsEnded(contest.EndsAt) {
		log.Printf("[judge] blocked: contest ended user=%s contest=%s", userID, contestID)
		return nil, apperrors.NewValidationError("contest has ended")
	}

	if _, err := s.repo.GetProblemByID(ctx, contestID, problemID); err != nil {
		log.Printf("[judge] problem lookup failed: contest=%s problem=%s err=%v", contestID, problemID, err)
		return nil, err
	}

	sampleTests, sampleErr := s.repo.ListTestCases(ctx, problemID, "sample")
	if sampleErr != nil {
		log.Printf("[judge] sample testcase fetch failed: problem=%s err=%v", problemID, sampleErr)
		return nil, sampleErr
	}
	log.Printf("[judge] sample tests loaded: count=%d", len(sampleTests))

	tests := sampleTests
	if !sampleOnly {
		hiddenTests, hiddenErr := s.repo.ListTestCases(ctx, problemID, "hidden")
		if hiddenErr != nil {
			log.Printf("[judge] hidden testcase fetch failed: problem=%s err=%v", problemID, hiddenErr)
			return nil, hiddenErr
		}
		tests = append(tests, hiddenTests...)
		log.Printf("[judge] hidden tests loaded: count=%d", len(hiddenTests))
	}
	log.Printf("[judge] total tests to run: %d", len(tests))

	execCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	tempDir, binaryPath, compileErr := compileCppSubmission(execCtx, code)
	if compileErr != nil {
		log.Printf("[judge] compile step failed: %v", compileErr)
		return nil, compileErr
	}
	defer os.RemoveAll(tempDir)

	caseResults := make([]SubmissionCaseResult, 0, len(tests))
	passedCount := 0
	for index, testCase := range tests {
		log.Printf(
			"[judge] running testcase: index=%d case_id=%s case_type=%s input=%v expected=%v",
			index,
			testCase.ID,
			testCase.CaseType,
			testCase.Input,
			testCase.Expected,
		)

		received, runErr := runCppSubmission(execCtx, binaryPath, testCase.Input)
		if runErr != nil {
			log.Printf(
				"[judge] testcase failed (runtime): index=%d case_id=%s err=%s",
				index,
				testCase.ID,
				apperrors.GetAppError(runErr).Message,
			)
			caseResults = append(caseResults, SubmissionCaseResult{
				CaseID:   testCase.ID,
				CaseType: testCase.CaseType,
				Passed:   false,
				Input:    testCase.Input,
				Expected: testCase.Expected,
				Error:    apperrors.GetAppError(runErr).Message,
			})
			continue
		}

		passed := isSameArray(received, testCase.Expected)
		log.Printf(
			"[judge] testcase result: index=%d case_id=%s passed=%t received=%v expected=%v",
			index,
			testCase.ID,
			passed,
			received,
			testCase.Expected,
		)
		if passed {
			passedCount++
		}
		caseResults = append(caseResults, SubmissionCaseResult{
			CaseID:   testCase.ID,
			CaseType: testCase.CaseType,
			Passed:   passed,
			Input:    testCase.Input,
			Expected: testCase.Expected,
			Received: received,
		})
	}

	totalCount := len(tests)
	verdict := "wrong_answer"
	if sampleOnly {
		if passedCount == totalCount {
			verdict = "sample_passed"
		} else {
			verdict = "sample_failed"
		}
	} else if passedCount == totalCount {
		verdict = "accepted"
	}

	log.Printf(
		"[judge] evaluate done: user=%s contest=%s problem=%s sample_only=%t passed=%d total=%d verdict=%s",
		userID,
		contestID,
		problemID,
		sampleOnly,
		passedCount,
		totalCount,
		verdict,
	)

	submission := &Submission{
		ID:          uuid.New().String(),
		ContestID:   contestID,
		ProblemID:   problemID,
		UserID:      userID,
		Code:        code,
		Verdict:     verdict,
		PassedCount: passedCount,
		TotalCount:  totalCount,
		IsSampleRun: sampleOnly,
		Result: SubmissionResult{
			PassedCount: passedCount,
			TotalCount:  totalCount,
			Results:     caseResults,
		},
		CreatedAt: time.Now(),
	}

	if err := s.repo.CreateSubmission(ctx, submission); err != nil {
		log.Printf("[judge] save submission failed: user=%s contest=%s problem=%s err=%v", userID, contestID, problemID, err)
		return nil, err
	}

	log.Printf("[judge] submission saved: submission_id=%s", submission.ID)

	return submission, nil
}

func (s *service) CreateProblem(ctx context.Context, ownerID, contestID string, input CreateProblemInput, hiddenZip []byte) (*Problem, error) {
	contest, err := s.repo.GetByID(ctx, contestID)
	if err != nil {
		return nil, err
	}

	if contest.OwnerID != ownerID {
		return nil, apperrors.NewUnauthorizedError("only contest owner can add problems")
	}
	if contestIsEnded(contest.EndsAt) {
		return nil, apperrors.NewValidationError("contest has already ended and cannot be edited")
	}

	if strings.TrimSpace(input.Title) == "" {
		return nil, apperrors.NewValidationError("problem title is required")
	}
	if strings.TrimSpace(input.Statement) == "" {
		return nil, apperrors.NewValidationError("problem statement is required")
	}
	if strings.TrimSpace(input.CorrectSolution) == "" {
		return nil, apperrors.NewValidationError("correct solution is required")
	}
	if len(input.SampleTests) == 0 {
		return nil, apperrors.NewValidationError("at least one sample testcase is required")
	}

	functionName := strings.TrimSpace(input.FunctionName)
	if functionName == "" {
		functionName = "solve"
	}

	var hiddenTests []TestCase
	if len(hiddenZip) > 0 {
		parsedHiddenTests, parseErr := parseHiddenTestZip(hiddenZip)
		if parseErr != nil {
			return nil, parseErr
		}
		hiddenTests = parsedHiddenTests
	} else {
		normalizedHiddenTests, normalizeErr := normalizeHiddenTestCases(input.HiddenTests)
		if normalizeErr != nil {
			return nil, normalizeErr
		}
		hiddenTests = normalizedHiddenTests
	}

	verificationCtx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()

	runner, runnerErr := buildCorrectSolutionRunner(verificationCtx, input.CorrectSolution, input.Language, functionName)
	if runnerErr != nil {
		return nil, runnerErr
	}
	defer runner.Close()

	for _, testCase := range hiddenTests {
		received, runErr := runner.Run(verificationCtx, testCase.Input)
		if runErr != nil {
			log.Printf(
				"[judge] correct solution runtime error on hidden testcase: case_id=%s input=%v expected=%v err=%v",
				testCase.ID,
				testCase.Input,
				testCase.Expected,
				runErr,
			)
			return nil, apperrors.NewValidationError("correct solution failed on hidden testcases")
		}

		if !isSameArray(received, testCase.Expected) {
			log.Printf(
				"[judge] correct solution mismatch on hidden testcase: case_id=%s input=%v expected=%v received=%v",
				testCase.ID,
				testCase.Input,
				testCase.Expected,
				received,
			)
			return nil, apperrors.NewValidationError("correct solution does not pass all hidden testcases")
		}
	}

	problem := &Problem{
		ID:              uuid.New().String(),
		ContestID:       contestID,
		Title:           strings.TrimSpace(input.Title),
		Difficulty:      strings.TrimSpace(input.Difficulty),
		Statement:       strings.TrimSpace(input.Statement),
		InputFormat:     "",
		OutputFormat:    strings.TrimSpace(input.OutputFormat),
		Constraints:     input.Constraints,
		Examples:        input.Examples,
		StarterCode:     "",
		FunctionName:    functionName,
		CorrectSolution: input.CorrectSolution,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}

	if problem.Difficulty == "" {
		problem.Difficulty = "Easy"
	}
	if strings.TrimSpace(problem.FunctionName) == "" {
		problem.FunctionName = "solve"
	}

	if err := s.repo.CreateProblem(ctx, problem); err != nil {
		return nil, err
	}

	allCases := make([]TestCase, 0, len(input.SampleTests)+len(hiddenTests))
	for index, sample := range input.SampleTests {
		sample.ID = uuid.New().String()
		sample.ProblemID = problem.ID
		sample.CaseType = "sample"
		sample.Order = index
		allCases = append(allCases, sample)
	}
	for index, hidden := range hiddenTests {
		hidden.ProblemID = problem.ID
		hidden.Order = index
		allCases = append(allCases, hidden)
	}

	if err := s.repo.CreateTestCases(ctx, allCases); err != nil {
		return nil, err
	}

	problem.SampleTests = make([]TestCase, 0, len(input.SampleTests))
	problem.HiddenTests = make([]TestCase, 0, len(hiddenTests))
	for _, entry := range allCases {
		if entry.CaseType == "sample" {
			problem.SampleTests = append(problem.SampleTests, entry)
		}
		if entry.CaseType == "hidden" {
			problem.HiddenTests = append(problem.HiddenTests, entry)
		}
	}

	return problem, nil
}
