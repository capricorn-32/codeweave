package contest

import (
	"encoding/json"
	"io"
	"net/http"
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
	InputFormat     string           `json:"input_format"`
	OutputFormat    string           `json:"output_format"`
	Constraints     []string         `json:"constraints"`
	Examples        []ProblemExample `json:"examples"`
	StarterCode     string           `json:"starter_code"`
	FunctionName    string           `json:"function_name"`
	SampleTests     []TestCase       `json:"sample_tests"`
	CorrectSolution string           `json:"correct_solution"`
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

	zipFile, _, err := c.Request.FormFile("hidden_tests_zip")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "hidden_tests_zip is required"})
		return
	}
	defer zipFile.Close()

	zipData, readErr := io.ReadAll(zipFile)
	if readErr != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "failed to read hidden zip"})
		return
	}

	problem, createErr := h.service.CreateProblem(c.Request.Context(), userID, contestID, CreateProblemInput{
		Title:           payload.Title,
		Difficulty:      payload.Difficulty,
		Statement:       payload.Statement,
		InputFormat:     payload.InputFormat,
		OutputFormat:    payload.OutputFormat,
		Constraints:     payload.Constraints,
		Examples:        payload.Examples,
		StarterCode:     payload.StarterCode,
		FunctionName:    payload.FunctionName,
		SampleTests:     payload.SampleTests,
		CorrectSolution: payload.CorrectSolution,
	}, zipData)
	if createErr != nil {
		appErr := apperrors.GetAppError(createErr)
		c.JSON(appErr.Code, gin.H{"error": appErr.Message})
		return
	}

	c.JSON(http.StatusCreated, problem)
}
