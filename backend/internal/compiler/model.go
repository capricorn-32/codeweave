package compiler

// CompileRequest contains the code execution request payload.
type CompileRequest struct {
	Language string `json:"language"`
	Code     string `json:"code"`
	Input    string `json:"input,omitempty"`
}

// CompileResponse is the runtime result payload.
type CompileResponse struct {
	Success bool   `json:"success"`
	Output  string `json:"output"`
	Error   string `json:"error,omitempty"`
	Time    int64  `json:"time"`
}
