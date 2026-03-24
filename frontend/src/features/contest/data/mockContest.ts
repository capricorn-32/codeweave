import { ContestProblem } from '../types';

export const mockContestProblems: ContestProblem[] = [
  {
    id: 'cw-001',
    title: 'Squares Of A Sorted Array',
    difficulty: 'Easy',
    statement:
      'Given a sorted integer array nums in non-decreasing order, return an array of the squares of each number also sorted in non-decreasing order.',
    inputFormat: 'The first and only argument is an array nums of integers sorted in non-decreasing order.',
    outputFormat: 'Return an array containing squares of nums sorted in non-decreasing order.',
    constraints: [
      '1 <= nums.length <= 10^4',
      '-10^4 <= nums[i] <= 10^4',
      'nums is sorted in non-decreasing order',
    ],
    examples: [
      {
        input: 'nums = [-4,-1,0,3,10]',
        output: '[0,1,9,16,100]',
        explanation: 'After squaring: [16,1,0,9,100], then sort.',
      },
      {
        input: 'nums = [-7,-3,2,3,11]',
        output: '[4,9,9,49,121]',
      },
    ],
    functionName: 'solve',
    starterCode: `function solve(nums) {
  // Write your solution here
  // Return a new sorted array of squares
  return [];
}`,
    sampleTests: [
      {
        id: 'sample-1',
        input: [-4, -1, 0, 3, 10],
        expected: [0, 1, 9, 16, 100],
        case_type: 'sample',
        explanation: 'Mix of negative and positive values.',
      },
      {
        id: 'sample-2',
        input: [-7, -3, 2, 3, 11],
        expected: [4, 9, 9, 49, 121],
        case_type: 'sample',
      },
    ],
    hiddenTests: [
      {
        id: 'hidden-1',
        input: [-2, -1],
        expected: [1, 4],
        case_type: 'hidden',
      },
      {
        id: 'hidden-2',
        input: [0],
        expected: [0],
        case_type: 'hidden',
      },
      {
        id: 'hidden-3',
        input: [-5, -3, -2, -1],
        expected: [1, 4, 9, 25],
        case_type: 'hidden',
      },
    ],
  },
];
