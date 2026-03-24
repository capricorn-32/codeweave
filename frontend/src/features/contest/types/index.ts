export interface ContestTestCase {
  id: string;
  input: number[];
  expected: number[];
  case_type: 'sample' | 'hidden';
  explanation?: string;
  order?: number;
}

export interface ContestProblem {
  id: string;
  contest_id?: string;
  title: string;
  difficulty: 'Easy' | 'Medium' | 'Hard';
  statement: string;
  inputFormat: string;
  outputFormat: string;
  constraints: string[];
  examples: Array<{
    input: string;
    output: string;
    explanation?: string;
  }>;
  starterCode: string;
  functionName: string;
  sampleTests: ContestTestCase[];
  hiddenTests: ContestTestCase[];
}

export interface ContestSummary {
  id: string;
  title: string;
  description: string;
  owner_id: string;
  starts_at: string;
  ends_at: string;
  created_at: string;
  updated_at: string;
}

export interface ContestViewResponse {
  contest: {
    id: string;
    title: string;
    description: string;
    owner_id: string;
    starts_at: string;
    ends_at: string;
    created_at: string;
    updated_at: string;
    problems: ContestProblem[];
  };
  is_owner: boolean;
}

export interface JudgeCaseResult {
  caseId: string;
  passed: boolean;
  expected: number[];
  received: number[] | null;
  error?: string;
  input: number[];
}

export interface JudgeRunResult {
  passedCount: number;
  totalCount: number;
  results: JudgeCaseResult[];
}

export interface SubmissionCaseResult {
  case_id: string;
  case_type: string;
  passed: boolean;
  input: number[];
  expected: number[];
  received?: number[];
  error?: string;
}

export interface SubmissionResult {
  passed_count: number;
  total_count: number;
  results: SubmissionCaseResult[];
}

export interface Submission {
  id: string;
  contest_id: string;
  problem_id: string;
  user_id: string;
  verdict: string;
  passed_count: number;
  total_count: number;
  is_sample_run: boolean;
  result: SubmissionResult;
  created_at: string;
}
