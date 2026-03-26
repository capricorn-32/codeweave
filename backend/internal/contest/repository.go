package contest

import (
	"context"
	"database/sql"
	"encoding/json"
	"sort"
	"time"

	"github.com/codeweave/backend/internal/db"
	apperrors "github.com/codeweave/backend/pkg/errors"
)

type Repository interface {
	CreateContest(ctx context.Context, contest *Contest) error
	UpdateContest(ctx context.Context, contest *Contest) error
	DeleteContest(ctx context.Context, id string) error
	ListUpcoming(ctx context.Context, now time.Time, limit int) ([]*Contest, error)
	ListOngoing(ctx context.Context, now time.Time, limit int) ([]*Contest, error)
	ListByOwner(ctx context.Context, ownerID string, limit int) ([]*Contest, error)
	GetByID(ctx context.Context, id string) (*Contest, error)
	CreateProblem(ctx context.Context, problem *Problem) error
	DeleteProblem(ctx context.Context, contestID, problemID string) error
	CreateTestCases(ctx context.Context, testCases []TestCase) error
	ListProblems(ctx context.Context, contestID string) ([]*Problem, error)
	GetProblemByID(ctx context.Context, contestID, problemID string) (*Problem, error)
	ListTestCases(ctx context.Context, problemID string, caseType string) ([]TestCase, error)
	CreateSubmission(ctx context.Context, submission *Submission) error
	ListSubmissions(ctx context.Context, userID, contestID, problemID string, limit int) ([]*Submission, error)
}

type DBRepository struct {
	db *db.Database
}

func NewRepository(database *db.Database) *DBRepository {
	return &DBRepository{db: database}
}

func (r *DBRepository) CreateContest(ctx context.Context, contest *Contest) error {
	query := `
		INSERT INTO contests (id, title, description, owner_id, starts_at, ends_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	_, err := r.db.ExecContext(ctx, query, contest.ID, contest.Title, contest.Description, contest.OwnerID, contest.StartsAt, contest.EndsAt)
	if err != nil {
		return apperrors.NewInternalError("failed to create contest", err)
	}

	return nil
}

func (r *DBRepository) UpdateContest(ctx context.Context, contest *Contest) error {
	query := `
		UPDATE contests
		SET title = $2, description = $3, starts_at = $4, ends_at = $5, updated_at = NOW()
		WHERE id = $1
	`

	result, err := r.db.ExecContext(ctx, query, contest.ID, contest.Title, contest.Description, contest.StartsAt, contest.EndsAt)
	if err != nil {
		return apperrors.NewInternalError("failed to update contest", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return apperrors.NewInternalError("failed to get affected rows", err)
	}

	if rows == 0 {
		return apperrors.NewNotFoundError("contest")
	}

	return nil
}

func (r *DBRepository) DeleteContest(ctx context.Context, id string) error {
	query := `DELETE FROM contests WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return apperrors.NewInternalError("failed to delete contest", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return apperrors.NewInternalError("failed to get affected rows", err)
	}

	if rows == 0 {
		return apperrors.NewNotFoundError("contest")
	}

	return nil
}

func scanContestRows(rows *sql.Rows) ([]*Contest, error) {
	contests := make([]*Contest, 0)
	for rows.Next() {
		contest := &Contest{}
		if err := rows.Scan(
			&contest.ID,
			&contest.Title,
			&contest.Description,
			&contest.OwnerID,
			&contest.StartsAt,
			&contest.EndsAt,
			&contest.CreatedAt,
			&contest.UpdatedAt,
		); err != nil {
			return nil, apperrors.NewInternalError("failed to scan contest", err)
		}

		contests = append(contests, contest)
	}

	return contests, rows.Err()
}

func (r *DBRepository) ListUpcoming(ctx context.Context, now time.Time, limit int) ([]*Contest, error) {
	query := `
		SELECT id, title, description, owner_id, starts_at, ends_at, created_at, updated_at
		FROM contests
		WHERE starts_at > $1
		ORDER BY starts_at ASC
		LIMIT $2
	`

	rows, err := r.db.QueryContext(ctx, query, now, limit)
	if err != nil {
		return nil, apperrors.NewInternalError("failed to list upcoming contests", err)
	}
	defer rows.Close()

	return scanContestRows(rows)
}

func (r *DBRepository) ListOngoing(ctx context.Context, now time.Time, limit int) ([]*Contest, error) {
	query := `
		SELECT id, title, description, owner_id, starts_at, ends_at, created_at, updated_at
		FROM contests
		WHERE starts_at <= $1 AND ends_at >= $1
		ORDER BY ends_at ASC
		LIMIT $2
	`

	rows, err := r.db.QueryContext(ctx, query, now, limit)
	if err != nil {
		return nil, apperrors.NewInternalError("failed to list ongoing contests", err)
	}
	defer rows.Close()

	return scanContestRows(rows)
}

func (r *DBRepository) ListByOwner(ctx context.Context, ownerID string, limit int) ([]*Contest, error) {
	query := `
		SELECT id, title, description, owner_id, starts_at, ends_at, created_at, updated_at
		FROM contests
		WHERE owner_id = $1
		ORDER BY created_at DESC
		LIMIT $2
	`

	rows, err := r.db.QueryContext(ctx, query, ownerID, limit)
	if err != nil {
		return nil, apperrors.NewInternalError("failed to list owner contests", err)
	}
	defer rows.Close()

	return scanContestRows(rows)
}

func (r *DBRepository) GetByID(ctx context.Context, id string) (*Contest, error) {
	contest := &Contest{}
	query := `
		SELECT id, title, description, owner_id, starts_at, ends_at, created_at, updated_at
		FROM contests
		WHERE id = $1
	`

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&contest.ID,
		&contest.Title,
		&contest.Description,
		&contest.OwnerID,
		&contest.StartsAt,
		&contest.EndsAt,
		&contest.CreatedAt,
		&contest.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, apperrors.NewNotFoundError("contest")
	}
	if err != nil {
		return nil, apperrors.NewInternalError("failed to get contest", err)
	}

	return contest, nil
}

func (r *DBRepository) CreateProblem(ctx context.Context, problem *Problem) error {
	constraintsJSON, err := json.Marshal(problem.Constraints)
	if err != nil {
		return apperrors.NewValidationError("invalid constraints payload")
	}

	examplesJSON, err := json.Marshal(problem.Examples)
	if err != nil {
		return apperrors.NewValidationError("invalid examples payload")
	}

	query := `
		INSERT INTO contest_problems (
			id, contest_id, title, difficulty, statement, constraints_json, examples_json,
			input_format, output_format, starter_code, function_name, correct_solution
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`

	_, execErr := r.db.ExecContext(
		ctx,
		query,
		problem.ID,
		problem.ContestID,
		problem.Title,
		problem.Difficulty,
		problem.Statement,
		string(constraintsJSON),
		string(examplesJSON),
		problem.InputFormat,
		problem.OutputFormat,
		problem.StarterCode,
		problem.FunctionName,
		problem.CorrectSolution,
	)
	if execErr != nil {
		return apperrors.NewInternalError("failed to create contest problem", execErr)
	}

	return nil
}

func (r *DBRepository) DeleteProblem(ctx context.Context, contestID, problemID string) error {
	if _, err := r.db.ExecContext(ctx, `DELETE FROM contest_test_cases WHERE problem_id = $1`, problemID); err != nil {
		return apperrors.NewInternalError("failed to delete problem testcases", err)
	}

	result, err := r.db.ExecContext(ctx, `DELETE FROM contest_problems WHERE contest_id = $1 AND id = $2`, contestID, problemID)
	if err != nil {
		return apperrors.NewInternalError("failed to delete contest problem", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return apperrors.NewInternalError("failed to get affected rows", err)
	}

	if rows == 0 {
		return apperrors.NewNotFoundError("problem")
	}

	return nil
}

func (r *DBRepository) CreateTestCases(ctx context.Context, testCases []TestCase) error {
	if len(testCases) == 0 {
		return nil
	}

	query := `
		INSERT INTO contest_test_cases (
			id, problem_id, case_type, order_index, input_json, expected_json, explanation
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`

	for _, testCase := range testCases {
		inputJSON, err := json.Marshal(testCase.Input)
		if err != nil {
			return apperrors.NewValidationError("invalid testcase input")
		}
		expectedJSON, err := json.Marshal(testCase.Expected)
		if err != nil {
			return apperrors.NewValidationError("invalid testcase expected output")
		}

		_, execErr := r.db.ExecContext(
			ctx,
			query,
			testCase.ID,
			testCase.ProblemID,
			testCase.CaseType,
			testCase.Order,
			string(inputJSON),
			string(expectedJSON),
			testCase.Explanation,
		)
		if execErr != nil {
			return apperrors.NewInternalError("failed to create testcase", execErr)
		}
	}

	return nil
}

func (r *DBRepository) ListProblems(ctx context.Context, contestID string) ([]*Problem, error) {
	query := `
		SELECT id, contest_id, title, difficulty, statement, constraints_json, examples_json,
			input_format, output_format, starter_code, function_name, created_at, updated_at
		FROM contest_problems
		WHERE contest_id = $1
		ORDER BY created_at ASC
	`

	rows, err := r.db.QueryContext(ctx, query, contestID)
	if err != nil {
		return nil, apperrors.NewInternalError("failed to list problems", err)
	}
	defer rows.Close()

	problems := make([]*Problem, 0)
	for rows.Next() {
		problem := &Problem{}
		var constraintsRaw string
		var examplesRaw string
		if scanErr := rows.Scan(
			&problem.ID,
			&problem.ContestID,
			&problem.Title,
			&problem.Difficulty,
			&problem.Statement,
			&constraintsRaw,
			&examplesRaw,
			&problem.InputFormat,
			&problem.OutputFormat,
			&problem.StarterCode,
			&problem.FunctionName,
			&problem.CreatedAt,
			&problem.UpdatedAt,
		); scanErr != nil {
			return nil, apperrors.NewInternalError("failed to scan problem", scanErr)
		}

		if unmarshalErr := json.Unmarshal([]byte(constraintsRaw), &problem.Constraints); unmarshalErr != nil {
			return nil, apperrors.NewInternalError("invalid constraints json", unmarshalErr)
		}
		if unmarshalErr := json.Unmarshal([]byte(examplesRaw), &problem.Examples); unmarshalErr != nil {
			return nil, apperrors.NewInternalError("invalid examples json", unmarshalErr)
		}

		problems = append(problems, problem)
	}

	if rowsErr := rows.Err(); rowsErr != nil {
		return nil, rowsErr
	}

	return problems, nil
}

func (r *DBRepository) GetProblemByID(ctx context.Context, contestID, problemID string) (*Problem, error) {
	query := `
		SELECT id, contest_id, title, difficulty, statement, constraints_json, examples_json,
			input_format, output_format, starter_code, function_name, created_at, updated_at
		FROM contest_problems
		WHERE id = $1 AND contest_id = $2
	`

	problem := &Problem{}
	var constraintsRaw string
	var examplesRaw string
	if err := r.db.QueryRowContext(ctx, query, problemID, contestID).Scan(
		&problem.ID,
		&problem.ContestID,
		&problem.Title,
		&problem.Difficulty,
		&problem.Statement,
		&constraintsRaw,
		&examplesRaw,
		&problem.InputFormat,
		&problem.OutputFormat,
		&problem.StarterCode,
		&problem.FunctionName,
		&problem.CreatedAt,
		&problem.UpdatedAt,
	); err != nil {
		if err == sql.ErrNoRows {
			return nil, apperrors.NewNotFoundError("problem")
		}
		return nil, apperrors.NewInternalError("failed to get problem", err)
	}

	if unmarshalErr := json.Unmarshal([]byte(constraintsRaw), &problem.Constraints); unmarshalErr != nil {
		return nil, apperrors.NewInternalError("invalid constraints json", unmarshalErr)
	}
	if unmarshalErr := json.Unmarshal([]byte(examplesRaw), &problem.Examples); unmarshalErr != nil {
		return nil, apperrors.NewInternalError("invalid examples json", unmarshalErr)
	}

	return problem, nil
}

func (r *DBRepository) ListTestCases(ctx context.Context, problemID string, caseType string) ([]TestCase, error) {
	query := `
		SELECT id, problem_id, case_type, order_index, input_json, expected_json, explanation, created_at
		FROM contest_test_cases
		WHERE problem_id = $1 AND case_type = $2
		ORDER BY order_index ASC
	`

	rows, err := r.db.QueryContext(ctx, query, problemID, caseType)
	if err != nil {
		return nil, apperrors.NewInternalError("failed to list testcases", err)
	}
	defer rows.Close()

	results := make([]TestCase, 0)
	for rows.Next() {
		var testCase TestCase
		var inputRaw string
		var expectedRaw string
		if scanErr := rows.Scan(
			&testCase.ID,
			&testCase.ProblemID,
			&testCase.CaseType,
			&testCase.Order,
			&inputRaw,
			&expectedRaw,
			&testCase.Explanation,
			&testCase.CreatedAt,
		); scanErr != nil {
			return nil, apperrors.NewInternalError("failed to scan testcase", scanErr)
		}

		if unmarshalErr := json.Unmarshal([]byte(inputRaw), &testCase.Input); unmarshalErr != nil {
			return nil, apperrors.NewInternalError("invalid testcase input json", unmarshalErr)
		}
		if unmarshalErr := json.Unmarshal([]byte(expectedRaw), &testCase.Expected); unmarshalErr != nil {
			return nil, apperrors.NewInternalError("invalid testcase expected json", unmarshalErr)
		}

		results = append(results, testCase)
	}

	if rowsErr := rows.Err(); rowsErr != nil {
		return nil, rowsErr
	}

	sort.SliceStable(results, func(i, j int) bool {
		return results[i].Order < results[j].Order
	})

	return results, nil
}

func (r *DBRepository) CreateSubmission(ctx context.Context, submission *Submission) error {
	resultJSON, err := json.Marshal(submission.Result)
	if err != nil {
		return apperrors.NewValidationError("invalid submission result")
	}

	query := `
		INSERT INTO contest_submissions (
			id, contest_id, problem_id, user_id, code, verdict, passed_count, total_count, is_sample_run, result_json
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`

	_, execErr := r.db.ExecContext(
		ctx,
		query,
		submission.ID,
		submission.ContestID,
		submission.ProblemID,
		submission.UserID,
		submission.Code,
		submission.Verdict,
		submission.PassedCount,
		submission.TotalCount,
		submission.IsSampleRun,
		string(resultJSON),
	)
	if execErr != nil {
		return apperrors.NewInternalError("failed to create submission", execErr)
	}

	return nil
}

func (r *DBRepository) ListSubmissions(ctx context.Context, userID, contestID, problemID string, limit int) ([]*Submission, error) {
	query := `
		SELECT id, contest_id, problem_id, user_id, verdict, passed_count, total_count, is_sample_run, result_json, created_at
		FROM contest_submissions
		WHERE user_id = $1 AND contest_id = $2 AND problem_id = $3
		ORDER BY created_at DESC
		LIMIT $4
	`

	rows, err := r.db.QueryContext(ctx, query, userID, contestID, problemID, limit)
	if err != nil {
		return nil, apperrors.NewInternalError("failed to list submissions", err)
	}
	defer rows.Close()

	submissions := make([]*Submission, 0)
	for rows.Next() {
		submission := &Submission{}
		var resultRaw string
		if scanErr := rows.Scan(
			&submission.ID,
			&submission.ContestID,
			&submission.ProblemID,
			&submission.UserID,
			&submission.Verdict,
			&submission.PassedCount,
			&submission.TotalCount,
			&submission.IsSampleRun,
			&resultRaw,
			&submission.CreatedAt,
		); scanErr != nil {
			return nil, apperrors.NewInternalError("failed to scan submission", scanErr)
		}

		if unmarshalErr := json.Unmarshal([]byte(resultRaw), &submission.Result); unmarshalErr != nil {
			return nil, apperrors.NewInternalError("invalid submission result json", unmarshalErr)
		}

		submissions = append(submissions, submission)
	}

	if rowsErr := rows.Err(); rowsErr != nil {
		return nil, rowsErr
	}

	return submissions, nil
}
