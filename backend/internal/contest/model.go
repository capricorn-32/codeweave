package contest

import "time"

type Contest struct {
	ID          string     `json:"id" db:"id"`
	Title       string     `json:"title" db:"title"`
	Description string     `json:"description" db:"description"`
	OwnerID     string     `json:"owner_id" db:"owner_id"`
	StartsAt    time.Time  `json:"starts_at" db:"starts_at"`
	EndsAt      time.Time  `json:"ends_at" db:"ends_at"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at" db:"updated_at"`
	Problems    []*Problem `json:"problems,omitempty"`
}

type ProblemExample struct {
	Input       string `json:"input"`
	Output      string `json:"output"`
	Explanation string `json:"explanation,omitempty"`
}

type TestCase struct {
	ID          string    `json:"id" db:"id"`
	ProblemID   string    `json:"problem_id" db:"problem_id"`
	CaseType    string    `json:"case_type" db:"case_type"`
	Order       int       `json:"order" db:"order_index"`
	Input       []float64 `json:"input"`
	Expected    []float64 `json:"expected"`
	Explanation string    `json:"explanation,omitempty" db:"explanation"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

type Problem struct {
	ID              string           `json:"id" db:"id"`
	ContestID       string           `json:"contest_id" db:"contest_id"`
	Title           string           `json:"title" db:"title"`
	Difficulty      string           `json:"difficulty" db:"difficulty"`
	Statement       string           `json:"statement" db:"statement"`
	InputFormat     string           `json:"input_format" db:"input_format"`
	OutputFormat    string           `json:"output_format" db:"output_format"`
	Constraints     []string         `json:"constraints"`
	Examples        []ProblemExample `json:"examples"`
	StarterCode     string           `json:"starter_code" db:"starter_code"`
	FunctionName    string           `json:"function_name" db:"function_name"`
	CorrectSolution string           `json:"-" db:"correct_solution"`
	SampleTests     []TestCase       `json:"sample_tests"`
	HiddenTests     []TestCase       `json:"hidden_tests,omitempty"`
	CreatedAt       time.Time        `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time        `json:"updated_at" db:"updated_at"`
}

type ContestView struct {
	Contest *Contest `json:"contest"`
	IsOwner bool     `json:"is_owner"`
}

type SubmissionCaseResult struct {
	CaseID   string    `json:"case_id"`
	CaseType string    `json:"case_type"`
	Passed   bool      `json:"passed"`
	Input    []float64 `json:"input"`
	Expected []float64 `json:"expected"`
	Received []float64 `json:"received,omitempty"`
	Error    string    `json:"error,omitempty"`
}

type SubmissionResult struct {
	PassedCount int                    `json:"passed_count"`
	TotalCount  int                    `json:"total_count"`
	Results     []SubmissionCaseResult `json:"results"`
}

type Submission struct {
	ID          string           `json:"id" db:"id"`
	ContestID   string           `json:"contest_id" db:"contest_id"`
	ProblemID   string           `json:"problem_id" db:"problem_id"`
	UserID      string           `json:"user_id" db:"user_id"`
	Code        string           `json:"-" db:"code"`
	Verdict     string           `json:"verdict" db:"verdict"`
	PassedCount int              `json:"passed_count" db:"passed_count"`
	TotalCount  int              `json:"total_count" db:"total_count"`
	IsSampleRun bool             `json:"is_sample_run" db:"is_sample_run"`
	Result      SubmissionResult `json:"result"`
	CreatedAt   time.Time        `json:"created_at" db:"created_at"`
}
