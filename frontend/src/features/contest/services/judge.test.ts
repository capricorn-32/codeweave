import { mockContestProblems } from '../data/mockContest';
import { contestJudge } from './judge';

describe('contestJudge', () => {
  const problem = mockContestProblems[0];

  it('passes all sample tests for a correct solution', () => {
    const code = `function solve(nums) {
  const squared = nums.map((value) => value * value);
  return squared.sort((a, b) => a - b);
}`;

    const result = contestJudge.runSamples(problem, code);

    expect(result.totalCount).toBe(problem.sampleTests.length);
    expect(result.passedCount).toBe(problem.sampleTests.length);
    expect(result.results.every((entry) => entry.passed)).toBe(true);
  });

  it('fails submit when hidden tests are not handled', () => {
    const code = `function solve(nums) {
  if (nums.length === 1) {
    return nums;
  }
  return nums.map((value) => value * value);
}`;

    const result = contestJudge.submit(problem, code);

    expect(result.totalCount).toBe(problem.sampleTests.length + problem.hiddenTests.length);
    expect(result.passedCount).toBeLessThan(result.totalCount);
  });

  it('returns structured errors when function is missing', () => {
    const code = `const notSolve = () => [];`;

    const result = contestJudge.runSamples(problem, code);

    expect(result.passedCount).toBe(0);
    expect(result.results[0].error).toMatch(/not defined/i);
  });
});
