import axios from 'axios';
import { API_URL } from '../../../config';
import { useAuthStore } from '../../auth/store/authStore';
import { ContestProblem, ContestSummary, ContestViewResponse, ContestTestCase, Submission } from '../types';
import { normalizeAuthToken } from '../../../shared/utils/authToken';

const client = axios.create({
  baseURL: API_URL,
});

client.interceptors.request.use((config) => {
  const token = normalizeAuthToken(useAuthStore.getState().accessToken || localStorage.getItem('accessToken'));
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

export interface CreateContestPayload {
  title: string;
  description: string;
  starts_at: string;
  ends_at: string;
}

export interface CreateProblemPayload {
  title: string;
  difficulty: ContestProblem['difficulty'];
  statement: string;
  output_format: string;
  constraints: string[];
  examples: ContestProblem['examples'];
  function_name: string;
  sample_tests: ContestTestCase[];
  hidden_tests: ContestTestCase[];
  correct_solution: string;
}

export interface SolveProblemPayload {
  code: string;
}

const numberToToken = (value: number): string =>
  Number.isInteger(value) ? String(value) : String(value);

const formatCaseInputFromArray = (values: number[]): string => {
  if (!values.length) {
    return '';
  }

  const fallback = values.map(numberToToken).join(' ');
  const t = values[0];
  if (!Number.isInteger(t) || t <= 0) {
    return fallback;
  }

  let cursor = 1;
  const lines: string[] = [String(t)];
  for (let i = 0; i < t; i += 1) {
    if (cursor >= values.length) {
      return fallback;
    }

    const n = values[cursor];
    if (!Number.isInteger(n) || n < 0) {
      return fallback;
    }
    cursor += 1;

    if (cursor + n > values.length) {
      return fallback;
    }

    lines.push(String(n));
    lines.push(values.slice(cursor, cursor + n).map(numberToToken).join(' '));
    cursor += n;
  }

  if (cursor !== values.length) {
    return fallback;
  }

  return lines.join('\n');
};

const mapTestCase = (testCase: any): ContestTestCase => {
  let input = '';
  let expected = '';

  if (typeof testCase.input === 'string') {
    input = testCase.input;
  } else if (Array.isArray(testCase.input)) {
    input = formatCaseInputFromArray(testCase.input);
  }

  if (typeof testCase.expected === 'string') {
    expected = testCase.expected;
  } else if (Array.isArray(testCase.expected)) {
    expected = testCase.expected.join(' ');
  }

  return {
    id: testCase.id || '',
    input,
    expected,
    case_type: testCase.case_type || 'sample',
    explanation: testCase.explanation || '',
    order: testCase.order || 1,
  };
};

const mapProblemFromApi = (raw: any): ContestProblem => ({
  id: raw.id,
  contest_id: raw.contest_id,
  title: raw.title,
  difficulty: raw.difficulty || 'Easy',
  statement: raw.statement || '',
  inputFormat: raw.input_format || '',
  outputFormat: raw.output_format || '',
  constraints: Array.isArray(raw.constraints) ? raw.constraints : [],
  examples: Array.isArray(raw.examples) ? raw.examples : [],
  starterCode: raw.starter_code || '',
  functionName: raw.function_name || 'solve',
  sampleTests: (raw.sample_tests || []).map(mapTestCase),
  hiddenTests: (raw.hidden_tests || []).map(mapTestCase),
});

export const contestService = {
  listUpcoming: () => client.get<ContestSummary[]>('/contests/upcoming'),

  listOngoing: () => client.get<ContestSummary[]>('/contests/ongoing'),

  listMine: () => client.get<ContestSummary[]>('/contests/mine'),

  getContest: (id: string) => client.get<ContestViewResponse>(`/contests/${id}`),

  createContest: (payload: CreateContestPayload) => client.post<ContestSummary>('/contests', payload),

  updateContest: (id: string, payload: CreateContestPayload) => client.put<ContestSummary>(`/contests/${id}`, payload),

  deleteContest: (id: string) => client.delete<{ message: string }>(`/contests/${id}`),

  createProblem: (
    contestId: string,
    payload: CreateProblemPayload,
    hiddenTestsZip?: File | null,
    correctSolutionFile?: File | null
  ) => {
    const formData = new FormData();
    formData.append('problem_json', JSON.stringify(payload));
    if (hiddenTestsZip) {
      formData.append('hidden_tests_zip', hiddenTestsZip);
    }
    if (correctSolutionFile) {
      formData.append('correct_solution_file', correctSolutionFile);
    }

    return client.post<ContestProblem>(`/contests/${contestId}/problems`, formData, {
      headers: {
        'Content-Type': 'multipart/form-data',
      },
    });
  },

  deleteProblem: (contestId: string, problemId: string) =>
    client.delete<{ message: string }>(`/contests/${contestId}/problems/${problemId}`),

  // New API methods for problem solving
  listProblems: (contestId: string) =>
    client.get<ContestProblem[]>(`/contests/${contestId}/problems`).then((res) => ({
      ...res,
      data: Array.isArray(res.data) ? res.data.map(mapProblemFromApi) : [],
    })),

  getProblem: (contestId: string, problemId: string) =>
    client.get<ContestProblem>(`/contests/${contestId}/problems/${problemId}`).then((res) => ({
      ...res,
      data: mapProblemFromApi(res.data),
    })),

  runSamples: (contestId: string, problemId: string, payload: SolveProblemPayload) =>
    client.post<Submission>(`/contests/${contestId}/problems/${problemId}/run-sample`, payload),

  submitSolution: (contestId: string, problemId: string, payload: SolveProblemPayload) =>
    client.post<Submission>(`/contests/${contestId}/problems/${problemId}/submit`, payload),

  listSubmissions: (contestId: string, problemId: string, limit: number = 20) =>
    client.get<Submission[]>(`/contests/${contestId}/problems/${problemId}/submissions`, {
      params: { limit },
    }),
};
