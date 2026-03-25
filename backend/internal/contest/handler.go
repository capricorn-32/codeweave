package contest

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	apperrors "github.com/codeweave/backend/pkg/errors"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

type CreateContestRequest struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description"`
	StartsAt    string `json:"starts_at" binding:"required"`
	EndsAt      string `json:"ends_at" binding:"required"`
}

type ProblemCreatePayload struct {
	Title           string           `json:"title"`
	Difficulty      string           `json:"difficulty"`
	Statement       string           `json:"statement"`
	OutputFormat    string           `json:"output_format"`
	Constraints     []string         `json:"constraints"`
	Examples        []ProblemExample `json:"examples"`
	FunctionName    string           `json:"function_name"`
	SampleTests     []TestCase       `json:"sample_tests"`
	HiddenTests     []TestCase       `json:"hidden_tests"`
	CorrectSolution string           `json:"correct_solution"`
	Language        string           `json:"language"`
}

type SolveProblemRequest struct {
	Code string `json:"code" binding:"required"`
}

func parseTime(value string) (time.Time, error) {
	if value == "" {
		return time.Time{}, apperrors.NewValidationError("time value is required")
	}

	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return time.Time{}, apperrors.NewValidationError("invalid RFC3339 time")
	}

	return parsed, nil
}

func (h *Handler) CreateContest(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req CreateContestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	startsAt, startsErr := parseTime(req.StartsAt)
	if startsErr != nil {
		appErr := apperrors.GetAppError(startsErr)
		c.JSON(appErr.Code, gin.H{"error": appErr.Message})
		return
	}

	endsAt, endsErr := parseTime(req.EndsAt)
	if endsErr != nil {
		appErr := apperrors.GetAppError(endsErr)
		c.JSON(appErr.Code, gin.H{"error": appErr.Message})
		return
	}

	contest, err := h.service.CreateContest(c.Request.Context(), userID, CreateContestInput{
		Title:       req.Title,
		Description: req.Description,
		StartsAt:    startsAt,
		EndsAt:      endsAt,
	})
	if err != nil {
		appErr := apperrors.GetAppError(err)
		c.JSON(appErr.Code, gin.H{"error": appErr.Message})
		return
	}

	c.JSON(http.StatusCreated, contest)
}

func (h *Handler) DeleteContest(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	contestID := strings.TrimSpace(c.Param("id"))
	if contestID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "contest id is required"})
		return
	}

	err := h.service.DeleteContest(c.Request.Context(), userID, contestID)
	if err != nil {
		appErr := apperrors.GetAppError(err)
		c.JSON(appErr.Code, gin.H{"error": appErr.Message})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "contest deleted successfully"})
}

func (h *Handler) ListUpcoming(c *gin.Context) {
	contests, err := h.service.ListUpcoming(c.Request.Context())
	if err != nil {
		appErr := apperrors.GetAppError(err)
		c.JSON(appErr.Code, gin.H{"error": appErr.Message})
		return
	}

	c.JSON(http.StatusOK, contests)
}

func (h *Handler) ListOngoing(c *gin.Context) {
	contests, err := h.service.ListOngoing(c.Request.Context())
	if err != nil {
		appErr := apperrors.GetAppError(err)
		c.JSON(appErr.Code, gin.H{"error": appErr.Message})
		return
	}

	c.JSON(http.StatusOK, contests)
}

func (h *Handler) ListMine(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	contests, err := h.service.ListByOwner(c.Request.Context(), userID)
	if err != nil {
		appErr := apperrors.GetAppError(err)
		c.JSON(appErr.Code, gin.H{"error": appErr.Message})
		return
	}

	c.JSON(http.StatusOK, contests)
}

func (h *Handler) GetContest(c *gin.Context) {
	userID := c.GetString("user_id")
	contestID := c.Param("id")
	if strings.TrimSpace(contestID) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "contest id is required"})
		return
	}

	view, err := h.service.GetContestView(c.Request.Context(), contestID, userID)
	if err != nil {
		appErr := apperrors.GetAppError(err)
		c.JSON(appErr.Code, gin.H{"error": appErr.Message})
		return
	}

	c.JSON(http.StatusOK, view)
}

func (h *Handler) CreateProblem(c *gin.Context) {
	userID := c.GetString("user_id")
	contestID := c.Param("id")
	if strings.TrimSpace(contestID) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "contest id is required"})
		return
	}

	payloadRaw := c.PostForm("problem_json")
	if strings.TrimSpace(payloadRaw) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "problem_json is required"})
		return
	}

	var payload ProblemCreatePayload
	if err := json.Unmarshal([]byte(payloadRaw), &payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid problem_json payload"})
		return
	}

	var zipData []byte
	zipFile, _, err := c.Request.FormFile("hidden_tests_zip")
	if err == nil {
		defer zipFile.Close()

		zipData, err = io.ReadAll(zipFile)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "failed to read hidden zip"})
			return
		}
	} else if !errors.Is(err, http.ErrMissingFile) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid hidden_tests_zip upload"})
		return
	}

	correctSolution := strings.TrimSpace(payload.CorrectSolution)
	language := strings.TrimSpace(payload.Language)

	solutionFile, solutionHeader, err := c.Request.FormFile("correct_solution_file")
	if err == nil {
		defer solutionFile.Close()

		solutionData, readErr := io.ReadAll(solutionFile)
		if readErr != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "failed to read correct solution file"})
			return
		}

		correctSolution = string(solutionData)
		ext := strings.ToLower(strings.TrimSpace(filepath.Ext(solutionHeader.Filename)))
		if ext != "" {
			language = ext
		}
	} else if !errors.Is(err, http.ErrMissingFile) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid correct_solution_file upload"})
		return
	}

	problem, createErr := h.service.CreateProblem(c.Request.Context(), userID, contestID, CreateProblemInput{
		Title:           payload.Title,
		Difficulty:      payload.Difficulty,
		Statement:       payload.Statement,
		OutputFormat:    payload.OutputFormat,
		Constraints:     payload.Constraints,
		Examples:        payload.Examples,
		FunctionName:    payload.FunctionName,
		SampleTests:     payload.SampleTests,
		HiddenTests:     payload.HiddenTests,
		CorrectSolution: correctSolution,
		Language:        language,
	}, zipData)
	if createErr != nil {
		appErr := apperrors.GetAppError(createErr)
		c.JSON(appErr.Code, gin.H{"error": appErr.Message})
		return
	}

	c.JSON(http.StatusCreated, problem)
}

func (h *Handler) ListProblems(c *gin.Context) {
	userID := c.GetString("user_id")
	contestID := strings.TrimSpace(c.Param("id"))
	if contestID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "contest id is required"})
		return
	}

	problems, err := h.service.ListProblems(c.Request.Context(), contestID, userID)
	if err != nil {
		appErr := apperrors.GetAppError(err)
		c.JSON(appErr.Code, gin.H{"error": appErr.Message})
		return
	}

	c.JSON(http.StatusOK, problems)
}

func (h *Handler) GetProblem(c *gin.Context) {
	userID := c.GetString("user_id")
	contestID := strings.TrimSpace(c.Param("id"))
	problemID := strings.TrimSpace(c.Param("problem_id"))
	if contestID == "" || problemID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "contest id and problem id are required"})
		return
	}

	problem, err := h.service.GetProblem(c.Request.Context(), contestID, problemID, userID)
	if err != nil {
		appErr := apperrors.GetAppError(err)
		c.JSON(appErr.Code, gin.H{"error": appErr.Message})
		return
	}

	c.JSON(http.StatusOK, problem)
}

func (h *Handler) RunSample(c *gin.Context) {
	userID := c.GetString("user_id")
	contestID := strings.TrimSpace(c.Param("id"))
	problemID := strings.TrimSpace(c.Param("problem_id"))
	if contestID == "" || problemID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "contest id and problem id are required"})
		return
	}

	var req SolveProblemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	submission, err := h.service.RunSamples(c.Request.Context(), userID, contestID, problemID, SolveProblemInput{Code: req.Code})
	if err != nil {
		appErr := apperrors.GetAppError(err)
		c.JSON(appErr.Code, gin.H{"error": appErr.Message})
		return
	}

	c.JSON(http.StatusOK, submission)
}

func (h *Handler) SubmitProblem(c *gin.Context) {
	userID := c.GetString("user_id")
	contestID := strings.TrimSpace(c.Param("id"))
	problemID := strings.TrimSpace(c.Param("problem_id"))
	if contestID == "" || problemID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "contest id and problem id are required"})
		return
	}

	var req SolveProblemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	submission, err := h.service.SubmitSolution(c.Request.Context(), userID, contestID, problemID, SolveProblemInput{Code: req.Code})
	if err != nil {
		appErr := apperrors.GetAppError(err)
		c.JSON(appErr.Code, gin.H{"error": appErr.Message})
		return
	}

	c.JSON(http.StatusOK, submission)
}

func (h *Handler) ListMySubmissions(c *gin.Context) {
	userID := c.GetString("user_id")
	contestID := strings.TrimSpace(c.Param("id"))
	problemID := strings.TrimSpace(c.Param("problem_id"))
	if contestID == "" || problemID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "contest id and problem id are required"})
		return
	}

	limit := 20
	if raw := strings.TrimSpace(c.Query("limit")); raw != "" {
		parsed, parseErr := strconv.Atoi(raw)
		if parseErr != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "limit must be an integer"})
			return
		}
		limit = parsed
	}

	submissions, err := h.service.ListSubmissions(c.Request.Context(), userID, contestID, problemID, limit)
	if err != nil {
		appErr := apperrors.GetAppError(err)
		c.JSON(appErr.Code, gin.H{"error": appErr.Message})
		return
	}

	c.JSON(http.StatusOK, submissions)
}
