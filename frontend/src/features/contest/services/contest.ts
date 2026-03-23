import axios from 'axios';
import { API_URL } from '../../../config';
import { useAuthStore } from '../../auth/store/authStore';
import { ContestProblem, ContestSummary, ContestViewResponse, ContestTestCase } from '../types';

const client = axios.create({
  baseURL: API_URL,
});

client.interceptors.request.use((config) => {
  const token = useAuthStore.getState().accessToken || localStorage.getItem('accessToken');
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
  input_format: string;
  output_format: string;
  constraints: string[];
  examples: ContestProblem['examples'];
  starter_code: string;
  function_name: string;
  sample_tests: ContestTestCase[];
  correct_solution: string;
}

export const contestService = {
  listUpcoming: () => client.get<ContestSummary[]>('/contests/upcoming'),

  listOngoing: () => client.get<ContestSummary[]>('/contests/ongoing'),

  listMine: () => client.get<ContestSummary[]>('/contests/mine'),

  getContest: (id: string) => client.get<ContestViewResponse>(`/contests/${id}`),

  createContest: (payload: CreateContestPayload) => client.post<ContestSummary>('/contests', payload),

  deleteContest: (id: string) => client.delete<{ message: string }>(`/contests/${id}`),

  createProblem: (contestId: string, payload: CreateProblemPayload, hiddenTestsZip: File) => {
    const formData = new FormData();
    formData.append('problem_json', JSON.stringify(payload));
    formData.append('hidden_tests_zip', hiddenTestsZip);

    return client.post<ContestProblem>(`/contests/${contestId}/problems`, formData, {
      headers: {
        'Content-Type': 'multipart/form-data',
      },
    });
  },
};
