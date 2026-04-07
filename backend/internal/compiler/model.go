package compiler

// CompileRequest contains the code execution request payload.
type CompileRequest struct {
	Language string `json:"language"`
	Code     string `json:"code"`
	Input    string `json:"input,omitempty"`
}

// CompileResponse is the runtime result payload.
type CompileResponse struct {
	Success       bool   `json:"success"`
	Output        string `json:"output"`
	Error         string `json:"error,omitempty"`
	Time          int64  `json:"time"`
	SubmissionID  string `json:"submission_id,omitempty"`
	Status        string `json:"status,omitempty"` // QUEUED, RUNNING, COMPLETED
	ExecutionTime int64  `json:"execution_time_ms,omitempty"`
	Verdict       string `json:"verdict,omitempty"` // AC, WA, TLE, MLE, RE
}
