export interface ContestTestCase {
  id: string;
  input: number[];
  expected: number[];
  order?: number;
  case_type?: 'sample' | 'hidden';
  explanation?: string;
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
