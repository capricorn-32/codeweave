import { ContestProblem, ContestTestCase, JudgeCaseResult, JudgeRunResult } from '../types';

const getUserFunction = (code: string, functionName: string): ((input: number[]) => number[]) => {
  // Intentional dynamic evaluation for local mock judge execution.
  // eslint-disable-next-line no-new-func
  const wrapper = new Function(
    `${code}\nif (typeof ${functionName} !== 'function') { throw new Error('Function ${functionName} is not defined'); }\nreturn ${functionName};`
  );

  const fn = wrapper();

  if (typeof fn !== 'function') {
    throw new Error(`Expected ${functionName} to be a function`);
  }

  return fn as (input: number[]) => number[];
};

const normalizeArray = (value: unknown): number[] | null => {
  if (!Array.isArray(value)) {
    return null;
  }

  if (value.some((entry) => typeof entry !== 'number' || Number.isNaN(entry))) {
    return null;
  }

  return value;
};

const parseTestInput = (input: string): number[] => {
  return input
    .split(/[\s,]+/)
    .map((entry) => entry.trim())
    .filter((entry) => entry !== '')
    .map((entry) => Number(entry))
    .filter((entry) => !Number.isNaN(entry));
};

const isEqual = (left: number[], right: number[]): boolean => {
  if (left.length !== right.length) {
    return false;
  }

  for (let i = 0; i < left.length; i += 1) {
    if (left[i] !== right[i]) {
      return false;
    }
  }

  return true;
};

const runCase = (
  solution: (input: number[]) => number[],
  testCase: ContestTestCase
): JudgeCaseResult => {
  try {
    const parsedInput = parseTestInput(testCase.input);
    const parsedExpected = parseTestInput(testCase.expected);
    const receivedRaw = solution(parsedInput);
    const received = normalizeArray(receivedRaw);

    if (!received) {
      return {
        caseId: testCase.id,
        passed: false,
        expected: testCase.expected,
        received: null,
        error: 'Your function must return an array of numbers.',
        input: testCase.input,
      };
    }

    const receivedStr = received.join(' ');
    return {
      caseId: testCase.id,
      passed: isEqual(received, parsedExpected),
      expected: testCase.expected,
      received: receivedStr,
      input: testCase.input,
    };
  } catch (err) {
    return {
      caseId: testCase.id,
      passed: false,
      expected: testCase.expected,
      received: null,
      error: err instanceof Error ? err.message : 'Unknown runtime error',
      input: testCase.input,
    };
  }
};

const summarize = (results: JudgeCaseResult[]): JudgeRunResult => {
  const passedCount = results.filter((result) => result.passed).length;

  return {
    passedCount,
    totalCount: results.length,
    results,
  };
};

export const contestJudge = {
  runSamples: (problem: ContestProblem, code: string): JudgeRunResult => {
    try {
      const solution = getUserFunction(code, problem.functionName);
      return summarize(problem.sampleTests.map((testCase) => runCase(solution, testCase)));
    } catch (err) {
      return summarize(
        problem.sampleTests.map((testCase) => ({
          caseId: testCase.id,
          passed: false,
          expected: testCase.expected,
          received: null,
          error: err instanceof Error ? err.message : 'Invalid solution',
          input: testCase.input,
        }))
      );
    }
  },

  submit: (problem: ContestProblem, code: string): JudgeRunResult => {
    try {
      const solution = getUserFunction(code, problem.functionName);
      const allTests = [...problem.sampleTests, ...problem.hiddenTests];
      return summarize(allTests.map((testCase) => runCase(solution, testCase)));
    } catch (err) {
      const allTests = [...problem.sampleTests, ...problem.hiddenTests];
      return summarize(
        allTests.map((testCase) => ({
          caseId: testCase.id,
          passed: false,
          expected: testCase.expected,
          received: null,
          error: err instanceof Error ? err.message : 'Invalid solution',
          input: testCase.input,
        }))
      );
    }
  },
};
