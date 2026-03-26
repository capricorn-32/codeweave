import React, { useEffect, useMemo, useState } from 'react';
import Editor from '@monaco-editor/react';
import { useSearchParams } from 'react-router-dom';
import toast from 'react-hot-toast';
import { mockContestProblems } from '../features/contest/data/mockContest';
import { contestService } from '../features/contest/services/contest';
import { ContestProblem, ContestTestCase, ContestViewResponse, JudgeRunResult } from '../features/contest/types';

const createId = (prefix: string): string => `${prefix}-${Date.now()}-${Math.floor(Math.random() * 1000)}`;

const formatTestInput = (value: string): string => value;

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

    if (cursor+n > values.length) {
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

const mapCaseInputToString = (value: unknown): string => {
  if (typeof value === 'string') {
    return value;
  }
  if (Array.isArray(value)) {
    return formatCaseInputFromArray(value as number[]);
  }
  return '';
};

const mapCaseOutputToString = (value: unknown): string => {
  if (typeof value === 'string') {
    return value;
  }
  if (Array.isArray(value)) {
    return (value as number[]).map(numberToToken).join(' ');
  }
  return '';
};

type VerificationStatus = 'idle' | 'pending' | 'passed' | 'failed';

const createEmptyTestCase = (kind: 'sample' | 'hidden'): ContestTestCase => ({
  id: createId(kind),
  input: '',
  expected: '',
  case_type: kind,
  explanation: '',
  order: 1,
});

const createEmptyProblem = (): ContestProblem => ({
  id: createId('problem'),
  title: 'Untitled Problem',
  difficulty: 'Easy',
  statement: 'Describe the problem statement here.',
  inputFormat: 'Describe the input format.',
  outputFormat: 'Describe the expected output format.',
  constraints: ['Add at least one constraint'],
  examples: [
    {
      input: 'nums = [1,2,3]',
      output: '[1,4,9]',
      explanation: 'Replace with a proper example.',
    },
  ],
  starterCode: `function solve(nums) {
  // Write your solution
  return [];
}`,
  functionName: 'solve',
  sampleTests: [createEmptyTestCase('sample')],
  hiddenTests: [createEmptyTestCase('hidden')],
});

const toLocalDateTime = (date: Date): string => {
  const yyyy = date.getFullYear();
  const mm = `${date.getMonth() + 1}`.padStart(2, '0');
  const dd = `${date.getDate()}`.padStart(2, '0');
  const hh = `${date.getHours()}`.padStart(2, '0');
  const min = `${date.getMinutes()}`.padStart(2, '0');
  return `${yyyy}-${mm}-${dd}T${hh}:${min}`;
};

const fromLocalDateTime = (value: string): string => new Date(value).toISOString();

const getEditorDraftKey = (contestId: string, problemId: string): string =>
  `contest-editor-draft:${contestId || 'new'}:${problemId}`;

const CREATE_DRAFT_STORAGE_KEY = 'contest-create-draft:v1';

type ProblemArtifactState = {
  hiddenZipFile: File | null;
  correctSolutionFile: File | null;
  correctSolution: string;
  correctSolutionFileName: string;
  verificationStatus: VerificationStatus;
  verificationMessage: string;
};

type PersistedProblemArtifactState = {
  correctSolution: string;
  correctSolutionFileName: string;
  verificationStatus: VerificationStatus;
  verificationMessage: string;
};

type ContestCreateDraft = {
  contestTitle: string;
  contestDescription: string;
  contestStartsAt: string;
  contestEndsAt: string;
  problems: ContestProblem[];
  selectedProblemIndex: number;
  problemArtifacts: Record<string, PersistedProblemArtifactState>;
};

type EditorLanguage = 'python' | 'cpp' | 'java';
type EditorWordWrap = 'off' | 'on' | 'wordWrapColumn' | 'bounded';
type EditorLineNumbers = 'on' | 'off' | 'relative' | 'interval';

const editorLanguageToMonacoLanguage = (language: EditorLanguage): string => {
  if (language === 'cpp') {
    return 'cpp';
  }
  return language;
};

const mapApiProblem = (raw: any): ContestProblem => {
  const mapTest = (testCase: any): ContestTestCase => {
    return {
      id: testCase.id || createId('test'),
      input: mapCaseInputToString(testCase.input),
      expected: mapCaseOutputToString(testCase.expected),
      case_type: testCase.case_type || 'sample',
      explanation: testCase.explanation || '',
      order: testCase.order || 1,
    };
  };

  return {
    id: raw.id,
    contest_id: raw.contest_id,
    title: raw.title,
    difficulty: raw.difficulty || 'Easy',
    statement: raw.statement || '',
    inputFormat: raw.input_format || raw.inputFormat || '',
    outputFormat: raw.output_format || raw.outputFormat || '',
    constraints: Array.isArray(raw.constraints) ? raw.constraints : [],
    examples: Array.isArray(raw.examples) ? raw.examples : [],
    starterCode: raw.starter_code || raw.starterCode || '',
    functionName: raw.function_name || raw.functionName || 'solve',
    sampleTests: (raw.sample_tests || raw.sampleTests || []).map(mapTest),
    hiddenTests: (raw.hidden_tests || raw.hiddenTests || []).map(mapTest),
  };
};

const cloneProblem = (problem: ContestProblem): ContestProblem => ({
  ...problem,
  inputFormat: problem.inputFormat,
  outputFormat: problem.outputFormat,
  constraints: [...problem.constraints],
  examples: problem.examples.map((example) => ({ ...example })),
  sampleTests: problem.sampleTests.map((testCase) => ({
    ...testCase,
    input: testCase.input,
    expected: testCase.expected,
  })),
  hiddenTests: problem.hiddenTests.map((testCase) => ({
    ...testCase,
    input: testCase.input,
    expected: testCase.expected,
  })),
});

const ContestPage: React.FC = () => {
  const [searchParams] = useSearchParams();
  const [mode, setMode] = useState<'arena' | 'create'>('arena');
  const [isOwner, setIsOwner] = useState(false);
  const [canEdit, setCanEdit] = useState(false);
  const [canDelete, setCanDelete] = useState(false);
  const [activeContestId, setActiveContestId] = useState<string>('');
  const [loadingContest, setLoadingContest] = useState(true);

  const now = new Date();
  const later = new Date(now.getTime() + 60 * 60 * 1000);
  const [contestTitle, setContestTitle] = useState('');
  const [contestDescription, setContestDescription] = useState('');
  const [contestStartsAt, setContestStartsAt] = useState(toLocalDateTime(now));
  const [contestEndsAt, setContestEndsAt] = useState(toLocalDateTime(later));

  const [problemArtifacts, setProblemArtifacts] = useState<Record<string, ProblemArtifactState>>({});

  const [problems, setProblems] = useState<ContestProblem[]>(() => {
    if (!mockContestProblems.length) {
      return [createEmptyProblem()];
    }

    return mockContestProblems.map((problem) => cloneProblem(problem));
  });
  const [selectedProblemIndex, setSelectedProblemIndex] = useState(0);
  const problem = problems[selectedProblemIndex] || problems[0];

  const [code, setCode] = useState(problem.starterCode);
  const [editorLanguage, setEditorLanguage] = useState<EditorLanguage>('python');
  const [selectedSampleIndex, setSelectedSampleIndex] = useState(0);
  const [runResult, setRunResult] = useState<JudgeRunResult | null>(null);
  const [submitResult, setSubmitResult] = useState<JudgeRunResult | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [showEditorSettings, setShowEditorSettings] = useState(false);
  const [editorSettings, setEditorSettings] = useState({
    fontSize: 14,
    tabSize: 4,
    insertSpaces: true,
    wordWrap: 'off' as EditorWordWrap,
    lineNumbers: 'on' as EditorLineNumbers,
    minimap: false,
    smoothScrolling: true,
    formatOnType: false,
    formatOnPaste: false,
  });

  const ensureArtifact = (problemId: string) => {
    setProblemArtifacts((previous) => {
      if (previous[problemId]) {
        return previous;
      }

      return {
        ...previous,
        [problemId]: {
          hiddenZipFile: null,
          correctSolutionFile: null,
          correctSolution: '',
          correctSolutionFileName: '',
          verificationStatus: 'idle',
          verificationMessage: '',
        },
      };
    });
  };

  const hydrateCreateDraft = (): boolean => {
    const rawDraft = localStorage.getItem(CREATE_DRAFT_STORAGE_KEY);
    if (!rawDraft) {
      return false;
    }

    try {
      const parsed = JSON.parse(rawDraft) as ContestCreateDraft;
      if (!Array.isArray(parsed.problems) || parsed.problems.length === 0) {
        return false;
      }

      const normalizedIndex = Math.min(Math.max(parsed.selectedProblemIndex || 0, 0), parsed.problems.length - 1);
      const restoredProblems = parsed.problems.map((entry) => cloneProblem(entry));

      setContestTitle(parsed.contestTitle || '');
      setContestDescription(parsed.contestDescription || '');
      setContestStartsAt(parsed.contestStartsAt || toLocalDateTime(new Date()));
      setContestEndsAt(parsed.contestEndsAt || toLocalDateTime(new Date(Date.now() + 60 * 60 * 1000)));
      setProblems(restoredProblems);
      setSelectedProblemIndex(normalizedIndex);
      setProblemArtifacts(
        Object.entries(parsed.problemArtifacts || {}).reduce<Record<string, ProblemArtifactState>>((acc, [problemId, value]) => {
          acc[problemId] = {
            hiddenZipFile: null,
            correctSolutionFile: null,
            correctSolution: value?.correctSolution || '',
            correctSolutionFileName: value?.correctSolutionFileName || '',
            verificationStatus: value?.verificationStatus || 'idle',
            verificationMessage: value?.verificationMessage || '',
          };
          return acc;
        }, {})
      );
      return true;
    } catch {
      return false;
    }
  };

  useEffect(() => {
    ensureArtifact(problem.id);
    const draftKey = getEditorDraftKey(activeContestId, problem.id);
    const savedDraft = localStorage.getItem(draftKey);
    setCode(savedDraft ?? problem.starterCode);
    setSelectedSampleIndex(0);
    setRunResult(null);
    setSubmitResult(null);
  }, [problem, activeContestId]);

  useEffect(() => {
    if (!problem?.id) {
      return;
    }

    const draftKey = getEditorDraftKey(activeContestId, problem.id);
    localStorage.setItem(draftKey, code);
  }, [activeContestId, problem?.id, code]);

  useEffect(() => {
    if (mode !== 'create') {
      return;
    }

    const persistedArtifacts = Object.entries(problemArtifacts).reduce<Record<string, PersistedProblemArtifactState>>(
      (acc, [problemId, value]) => {
        acc[problemId] = {
          correctSolution: value.correctSolution,
          correctSolutionFileName: value.correctSolutionFileName,
          verificationStatus: value.verificationStatus,
          verificationMessage: value.verificationMessage,
        };
        return acc;
      },
      {}
    );

    const draft: ContestCreateDraft = {
      contestTitle,
      contestDescription,
      contestStartsAt,
      contestEndsAt,
      problems,
      selectedProblemIndex,
      problemArtifacts: persistedArtifacts,
    };

    localStorage.setItem(CREATE_DRAFT_STORAGE_KEY, JSON.stringify(draft));
  }, [mode, contestTitle, contestDescription, contestStartsAt, contestEndsAt, problems, selectedProblemIndex, problemArtifacts]);

  useEffect(() => {
    const requestedContestId = searchParams.get('contestId') || '';
    const forcedCreateMode = searchParams.get('mode') === 'create';

    const loadContestView = async (contestId: string) => {
      const response = await contestService.getContest(contestId);
      const view: ContestViewResponse = response.data;
      const mapped = Array.isArray(view.contest.problems)
        ? view.contest.problems.map((entry: any) => mapApiProblem(entry))
        : [];
      const startsAt = new Date(view.contest.starts_at);
      const endsAt = new Date(view.contest.ends_at);
      const ownerCanEdit = view.is_owner && endsAt.getTime() > Date.now();
      const ownerCanDelete = view.is_owner && startsAt.getTime() > Date.now();

      setProblems(mapped.length ? mapped : [createEmptyProblem()]);
      setSelectedProblemIndex(0);
      setActiveContestId(view.contest.id);
      setIsOwner(view.is_owner);
      setCanEdit(ownerCanEdit);
      setCanDelete(ownerCanDelete);
      setMode(ownerCanEdit ? 'create' : 'arena');
      setContestTitle(view.contest.title || '');
      setContestDescription(view.contest.description || '');
      setContestStartsAt(toLocalDateTime(new Date(view.contest.starts_at)));
      setContestEndsAt(toLocalDateTime(new Date(view.contest.ends_at)));
      if (ownerCanEdit && ownerCanDelete) {
        toast.success('Owner edit mode enabled. You can modify or delete this contest before it starts.');
      } else if (ownerCanEdit) {
        toast.success('Owner edit mode enabled for ongoing contest. Delete is disabled after start.');
      } else if (view.is_owner) {
        toast('Contest has ended. Owner access is now read-only.');
      }
    };

    const bootstrap = async () => {
      try {
        setLoadingContest(true);

        if (forcedCreateMode && !requestedContestId) {
          setActiveContestId('');
          setIsOwner(true);
          setCanEdit(false);
          setCanDelete(false);
          setMode('create');

          if (hydrateCreateDraft()) {
            toast.success('Restored your local contest draft.');
          } else {
            const freshProblem = createEmptyProblem();
            setProblems([freshProblem]);
            setSelectedProblemIndex(0);
            setCode(freshProblem.starterCode);
            toast.success('Create mode enabled. Set contest details and add problems.');
          }
          return;
        }

        if (requestedContestId) {
          await loadContestView(requestedContestId);
          return;
        }

        const [mineRes, ongoingRes] = await Promise.all([
          contestService.listMine(),
          contestService.listOngoing(),
        ]);

        const mine = Array.isArray(mineRes.data) ? mineRes.data : [];
        const ongoing = Array.isArray(ongoingRes.data) ? ongoingRes.data : [];

        const firstContestId = mine[0]?.id || ongoing[0]?.id || '';
        if (firstContestId) {
          await loadContestView(firstContestId);
          return;
        }

        if (hydrateCreateDraft()) {
          setActiveContestId('');
          setIsOwner(true);
          setCanEdit(false);
          setCanDelete(false);
          setMode('create');
          toast.success('Restored your local contest draft.');
          return;
        }

        setCanEdit(false);
        setCanDelete(false);
        setIsOwner(true);
        setMode('arena');
        toast('No contests found yet. Create one to get started.');
      } catch (error: any) {
        toast.error(error?.response?.data?.error || 'Unable to load contests right now.');
      } finally {
        setLoadingContest(false);
      }
    };

    bootstrap().catch(() => undefined);
  }, [searchParams]);

  useEffect(() => {
    if (activeContestId && !canEdit && mode === 'create') {
      setMode('arena');
    }
  }, [activeContestId, canEdit, mode]);

  useEffect(() => {
    if (selectedSampleIndex > problem.sampleTests.length - 1) {
      setSelectedSampleIndex(Math.max(0, problem.sampleTests.length - 1));
    }
  }, [problem.sampleTests.length, selectedSampleIndex]);

  const selectedSample = problem.sampleTests[selectedSampleIndex];
  const currentProblemArtifact = problemArtifacts[problem.id];

  const updateProblem = (updater: (value: ContestProblem) => ContestProblem) => {
    setProblems((previous) => previous.map((entry, index) => (index === selectedProblemIndex ? updater(entry) : entry)));
  };

  const handleAddProblem = () => {
    const nextProblem = createEmptyProblem();
    setProblems((previous) => [...previous, nextProblem]);
    setSelectedProblemIndex((previous) => previous + 1);
    setMode('create');
    ensureArtifact(nextProblem.id);
  };

  const handleDeleteProblem = async () => {
    const removedProblemId = problems[selectedProblemIndex]?.id;

    if (!removedProblemId) {
      return;
    }

    if (activeContestId && problem.contest_id) {
      const shouldDelete = window.confirm('Delete this problem from contest? This action cannot be undone.');
      if (!shouldDelete) {
        return;
      }

      try {
        await contestService.deleteProblem(activeContestId, removedProblemId);

        const viewResponse = await contestService.getContest(activeContestId);
        const mapped = Array.isArray(viewResponse.data.contest.problems)
          ? viewResponse.data.contest.problems.map((entry: any) => mapApiProblem(entry))
          : [];

        if (mapped.length > 0) {
          setProblems(mapped);
          setSelectedProblemIndex((previous) => Math.min(previous, mapped.length - 1));
        } else {
          const freshProblem = createEmptyProblem();
          setProblems([freshProblem]);
          setSelectedProblemIndex(0);
        }

        setProblemArtifacts((previous) => {
          const next = { ...previous };
          delete next[removedProblemId];
          return next;
        });
        localStorage.removeItem(getEditorDraftKey(activeContestId, removedProblemId));
        toast.success('Problem deleted successfully.');
      } catch (error: any) {
        toast.error(error?.response?.data?.error || 'Failed to delete problem.');
      }
      return;
    }

    if (problems.length === 1) {
      const freshProblem = createEmptyProblem();
      setProblems([freshProblem]);
      setSelectedProblemIndex(0);
      setProblemArtifacts({
        [freshProblem.id]: {
          hiddenZipFile: null,
          correctSolutionFile: null,
          correctSolution: '',
          correctSolutionFileName: '',
          verificationStatus: 'idle',
          verificationMessage: '',
        },
      });
      if (removedProblemId) {
        localStorage.removeItem(getEditorDraftKey(activeContestId, removedProblemId));
      }
      return;
    }

    setProblems((previous) => previous.filter((_, index) => index !== selectedProblemIndex));
    setSelectedProblemIndex((previous) => Math.max(0, previous - 1));
    if (removedProblemId) {
      setProblemArtifacts((previous) => {
        const next = { ...previous };
        delete next[removedProblemId];
        return next;
      });
      localStorage.removeItem(getEditorDraftKey(activeContestId, removedProblemId));
    }
  };

  const handleSaveContestMetadata = async () => {
    if (!contestTitle.trim()) {
      toast.error('Contest title is required.');
      return;
    }

    try {
      const payload = {
        title: contestTitle,
        description: contestDescription,
        starts_at: fromLocalDateTime(contestStartsAt),
        ends_at: fromLocalDateTime(contestEndsAt),
      };
      const response = activeContestId
        ? await contestService.updateContest(activeContestId, payload)
        : await contestService.createContest(payload);
      const ownerCanEdit = new Date(fromLocalDateTime(contestEndsAt)).getTime() > Date.now();
      const ownerCanDelete = new Date(fromLocalDateTime(contestStartsAt)).getTime() > Date.now();

      setActiveContestId(response.data.id);
      setIsOwner(true);
      setCanEdit(ownerCanEdit);
      setCanDelete(ownerCanDelete);
      setMode(ownerCanEdit ? 'create' : 'arena');
      if (activeContestId) {
        toast.success('Contest metadata updated successfully.');
      } else if (ownerCanDelete) {
        toast.success('Contest created. You can add problems, edit metadata, or delete before it starts.');
      } else if (ownerCanEdit) {
        toast.success('Contest created and ongoing. You can still edit problems but cannot delete the contest.');
      } else {
        toast('Contest created but already ended. Owner access is read-only.');
      }
    } catch (error: any) {
      toast.error(error?.response?.data?.error || 'Failed to save contest metadata.');
    }
  };

  const handleDeleteContest = async () => {
    if (!activeContestId) {
      toast.error('No active contest selected.');
      return;
    }

    if (!canDelete) {
      toast.error('Contest can only be deleted before it starts.');
      return;
    }

    const shouldDelete = window.confirm('Delete this contest and all of its problems? This action cannot be undone.');
    if (!shouldDelete) {
      return;
    }

    try {
      await contestService.deleteContest(activeContestId);
      const freshProblem = createEmptyProblem();
      setActiveContestId('');
      setIsOwner(true);
      setCanEdit(false);
      setCanDelete(false);
      setMode('create');
      setContestTitle('');
      setContestDescription('');
      setContestStartsAt(toLocalDateTime(new Date()));
      setContestEndsAt(toLocalDateTime(new Date(Date.now() + 60 * 60 * 1000)));
      setProblems([freshProblem]);
      setSelectedProblemIndex(0);
      setProblemArtifacts({});
      localStorage.removeItem(CREATE_DRAFT_STORAGE_KEY);
      setCode(freshProblem.starterCode);
      setRunResult(null);
      setSubmitResult(null);
      toast.success('Contest deleted successfully. You can create a new contest now.');
    } catch (error: any) {
      toast.error(error?.response?.data?.error || 'Failed to delete contest.');
    }
  };

  const handleSaveCurrentProblem = async () => {
    if (!activeContestId) {
      toast.error('Create contest first before adding problems.');
      return;
    }
    if (!canEdit) {
      toast.error('Contest has ended. Editing is disabled.');
      return;
    }

    const artifact = problemArtifacts[problem.id];
    const hasHiddenZip = !!artifact?.hiddenZipFile;
    const hasHiddenCases = problem.hiddenTests.length > 0;
    const hasCorrectSolutionFile = !!artifact?.correctSolutionFile;
    const correctSolution = artifact?.correctSolution?.trim() || '';
    if (!hasHiddenZip && !hasHiddenCases) {
      toast.error('Add at least one hidden testcase or upload hidden tests zip before saving.');
      return;
    }
    if (!hasCorrectSolutionFile || !correctSolution) {
      toast.error('Correct solution file is required for hidden testcase validation.');
      return;
    }

    try {
      const saveResponse = await contestService.createProblem(
        activeContestId,
        {
          title: problem.title,
          difficulty: problem.difficulty,
          statement: problem.statement,
          output_format: problem.outputFormat,
          constraints: problem.constraints,
          examples: problem.examples,
          function_name: problem.functionName,
          sample_tests: problem.sampleTests,
          hidden_tests: problem.hiddenTests,
          correct_solution: correctSolution,
        },
        artifact.hiddenZipFile || null,
        artifact.correctSolutionFile || null
      );

      const viewResponse = await contestService.getContest(activeContestId);
      const mapped = Array.isArray(viewResponse.data.contest.problems)
        ? viewResponse.data.contest.problems.map((entry: any) => mapApiProblem(entry))
        : [];

      if (mapped.length > 0) {
        const savedProblemId = saveResponse.data.id;
        const sourceArtifact = problemArtifacts[problem.id] || {
          hiddenZipFile: null,
          correctSolutionFile: null,
          correctSolution: '',
          correctSolutionFileName: '',
          verificationStatus: 'idle' as VerificationStatus,
          verificationMessage: '',
        };
        const selectedIndex = Math.max(0, mapped.findIndex((entry) => entry.id === savedProblemId));

        setProblems(mapped);
        setSelectedProblemIndex(selectedIndex);
        setProblemArtifacts((previous) => {
          const next = { ...previous };
          if (problem.id !== savedProblemId) {
            delete next[problem.id];
          }
          next[savedProblemId] = {
            ...sourceArtifact,
            hiddenZipFile: null,
            correctSolutionFile: null,
            verificationStatus: 'passed',
            verificationMessage: 'Hidden tests and correct solution verified.',
          };
          return next;
        });
      }

      toast.success('Problem saved and hidden tests verified by backend.');
    } catch (error: any) {
      setProblemArtifacts((previous) => ({
        ...previous,
        [problem.id]: {
          hiddenZipFile: previous[problem.id]?.hiddenZipFile || null,
          correctSolutionFile: previous[problem.id]?.correctSolutionFile || null,
          correctSolution: previous[problem.id]?.correctSolution || '',
          correctSolutionFileName: previous[problem.id]?.correctSolutionFileName || '',
          verificationStatus: 'failed',
          verificationMessage: error?.response?.data?.error || 'Hidden verification failed.',
        },
      }));
      toast.error(error?.response?.data?.error || 'Failed to save problem.');
    }
  };

  const updateTestCases = (
    kind: 'sample' | 'hidden',
    updater: (value: ContestTestCase[]) => ContestTestCase[]
  ) => {
    updateProblem((previous) => {
      if (kind === 'sample') {
        return { ...previous, sampleTests: updater(previous.sampleTests) };
      }

      return { ...previous, hiddenTests: updater(previous.hiddenTests) };
    });
  };

  const handleRunSamples = async () => {
    if (!activeContestId) {
      toast.error('No active contest selected.');
      return;
    }
    
    try {
      setSubmitting(true);
      const response = await contestService.runSamples(activeContestId, problem.id, { code });
      const submission = response.data;
      const submissionResult = submission.result;
      
      // Convert server response to JudgeRunResult format
      const result: JudgeRunResult = {
        passedCount: submissionResult?.passed_count ?? submission.passed_count,
        totalCount: submissionResult?.total_count ?? submission.total_count,
        results: (submissionResult?.results || []).map((caseResult) => ({
          caseId: caseResult.case_id,
          passed: caseResult.passed,
          expected: mapCaseOutputToString(caseResult.expected),
          received: caseResult.received ? mapCaseOutputToString(caseResult.received) : null,
          error: caseResult.error,
          input: mapCaseInputToString(caseResult.input),
        })),
      };
      
      setRunResult(result);
      toast.success(`Sample tests: ${submissionResult.passed_count}/${submissionResult.total_count} passed`);
    } catch (error: any) {
      toast.error(error?.response?.data?.error || 'Failed to run sample tests');
      console.error('Error running samples:', error);
    } finally {
      setSubmitting(false);
    }
  };

  const handleSubmit = async () => {
    if (!activeContestId) {
      toast.error('No active contest selected.');
      return;
    }
    
    try {
      setSubmitting(true);
      const response = await contestService.submitSolution(activeContestId, problem.id, { code });
      const submission = response.data;
      
      // Convert server response to JudgeRunResult format
      const result: JudgeRunResult = {
        passedCount: submission.result.passed_count,
        totalCount: submission.result.total_count,
        results: submission.result.results.map((caseResult) => ({
          caseId: caseResult.case_id,
          passed: caseResult.passed,
          expected: mapCaseOutputToString(caseResult.expected),
          received: caseResult.received ? mapCaseOutputToString(caseResult.received) : null,
          error: caseResult.error,
          input: mapCaseInputToString(caseResult.input),
        })),
      };
      
      setSubmitResult(result);
      
      // Show verdict message
      const verdictMessages: Record<string, string> = {
        accepted: 'Accepted! All tests passed!',
        wrong_answer: 'Wrong Answer',
        sample_passed: 'Sample tests passed',
        sample_failed: 'Sample tests failed',
      };
      
      const message = verdictMessages[submission.verdict] || submission.verdict;
      if (submission.verdict === 'accepted') {
        toast.success(message);
      } else if (submission.verdict === 'sample_passed') {
        toast.success(message);
      } else {
        toast.error(message);
      }
    } catch (error: any) {
      toast.error(error?.response?.data?.error || 'Failed to submit solution');
      console.error('Error submitting solution:', error);
    } finally {
      setSubmitting(false);
    }
  };

  const selectedRunCase = useMemo(() => {
    if (!runResult) {
      return null;
    }

    if (!selectedSample) {
      return null;
    }

    return runResult.results.find((entry) => entry.caseId === selectedSample.id) || null;
  }, [runResult, selectedSample]);

  const renderCaseEditor = (kind: 'sample' | 'hidden', title: string, testCases: ContestTestCase[]) => {
    return (
      <div className="border border-line-strong rounded-lg bg-bg-soft p-2.5">
        <div className="flex items-center justify-between gap-2 mb-2">
          <p className="text-xs uppercase tracking-widest text-text-muted">{title}</p>
          <button
            className="border rounded-md px-2 py-1 text-xs bg-bg-elevated border-line-strong text-text-default hover:bg-bg-hover"
            onClick={() => {
              updateTestCases(kind, (previous) => [...previous, createEmptyTestCase(kind)]);
            }}
          >
            Add Case
          </button>
        </div>

        <div className="flex flex-col gap-2">
          {testCases.map((testCase, index) => (
            <div key={testCase.id} className="border border-line-default rounded-md p-2 bg-bg-elevated">
              <div className="flex items-center justify-between gap-2 mb-2">
                <p className="text-xs text-text-muted">Case {index + 1}</p>
                <button
                  className="border rounded-md px-2 py-1 text-xs border-line-strong text-text-muted hover:bg-bg-hover"
                  onClick={() => {
                    updateTestCases(kind, (previous) => previous.filter((_, caseIndex) => caseIndex !== index));
                  }}
                >
                  Remove
                </button>
              </div>

              <div className="grid grid-cols-1 xl:grid-cols-2 gap-2">
                <label className="text-xs text-text-muted flex flex-col gap-1">
                  Input
                  <textarea
                    className="border border-line-strong rounded-md bg-bg-soft text-text-default p-2 min-h-[96px] font-mono"
                    value={formatTestInput(testCase.input)}
                    onChange={(event) => {
                      const value = event.target.value;
                      updateTestCases(kind, (previous) =>
                        previous.map((entry, caseIndex) =>
                          caseIndex === index ? { ...entry, input: value } : entry
                        )
                      );
                    }}
                    placeholder={'3\n5\n1 2 3 4 5\n4\n10 20 30 40\n3\n7 8 9'}
                  />
                </label>

                <label className="text-xs text-text-muted flex flex-col gap-1">
                  Expected Output
                  <textarea
                    className="border border-line-strong rounded-md bg-bg-soft text-text-default p-2 min-h-[96px] font-mono"
                    value={formatTestInput(testCase.expected)}
                    onChange={(event) => {
                      const value = event.target.value;
                      updateTestCases(kind, (previous) =>
                        previous.map((entry, caseIndex) =>
                          caseIndex === index ? { ...entry, expected: value } : entry
                        )
                      );
                    }}
                    placeholder={'15\n100\n24'}
                  />
                </label>
              </div>

              <label className="text-xs text-text-muted flex flex-col gap-1 mt-2">
                Explanation
                <input
                  className="border border-line-strong rounded-md bg-bg-soft text-text-default p-2"
                  value={testCase.explanation || ''}
                  onChange={(event) => {
                    updateTestCases(kind, (previous) =>
                      previous.map((entry, caseIndex) =>
                        caseIndex === index ? { ...entry, explanation: event.target.value } : entry
                      )
                    );
                  }}
                  placeholder="Optional explanation"
                />
              </label>
            </div>
          ))}
        </div>
      </div>
    );
  };

  return (
    <div className="w-full h-[calc(100vh-60px)] px-4 py-4 pb-4 flex flex-col gap-3 overflow-hidden">
      {isOwner ? (
        <div className="border border-line-default rounded-card bg-bg-elevated shadow-card p-2.5 flex items-center justify-between gap-2">
          <div className="flex items-center gap-2">
            <button
              className={
                mode === 'arena'
                  ? 'border rounded-md px-2.5 py-1.5 text-xs bg-accent-default text-accent-text'
                  : 'border rounded-md px-2.5 py-1.5 text-xs border-line-strong text-text-muted bg-bg-soft hover:bg-bg-hover'
              }
              onClick={() => setMode('arena')}
            >
              Code Arena
            </button>
            {canEdit || !activeContestId ? (
              <button
                className={
                  mode === 'create'
                    ? 'border rounded-md px-2.5 py-1.5 text-xs bg-accent-default text-accent-text'
                    : 'border rounded-md px-2.5 py-1.5 text-xs border-line-strong text-text-muted bg-bg-soft hover:bg-bg-hover'
                }
                onClick={() => setMode('create')}
              >
                Create Contest
              </button>
            ) : null}
          </div>
          {canEdit || !activeContestId ? (
            <div className="flex items-center gap-2">
              <button
                className="border rounded-md px-2.5 py-1.5 text-xs border-line-strong text-text-default bg-bg-soft hover:bg-bg-hover"
                onClick={handleAddProblem}
              >
                Add Problem
              </button>
              <button
                className="border rounded-md px-2.5 py-1.5 text-xs border-line-strong text-text-muted bg-bg-soft hover:bg-bg-hover"
                onClick={handleDeleteProblem}
              >
                Delete Problem
              </button>
              {activeContestId ? (
                <button
                  className="border rounded-md px-2.5 py-1.5 text-xs border-line-strong text-text-muted bg-bg-soft hover:bg-bg-hover"
                  onClick={handleDeleteContest}
                  disabled={!canDelete}
                  title={canDelete ? 'Delete contest' : 'Contest can only be deleted before it starts'}
                >
                  Delete Contest
                </button>
              ) : null}
            </div>
          ) : null}
        </div>
      ) : null}

      <div
        className={`grid gap-3 flex-1 min-h-0 ${
          mode === 'arena'
            ? 'grid-cols-1 grid-rows-[auto_auto_minmax(340px,1fr)_245px] lg:grid-cols-[62px_minmax(400px,600px)_minmax(0,1fr)] lg:grid-rows-[minmax(390px,1fr)_245px]'
            : 'grid-cols-1 grid-rows-[auto_auto] lg:grid-cols-[62px_minmax(0,1fr)_minmax(0,1fr)] lg:grid-rows-[minmax(0,1fr)]'
        }`}
      >
        <aside className="border border-line-default rounded-card bg-bg-elevated shadow-card p-2 flex flex-row lg:flex-col justify-start lg:justify-start items-center gap-2 lg:row-[1/span_2]">
          {/* <p className="mb-1 text-[10px] text-center text-text-muted uppercase tracking-widest font-medium">Problems</p> */}
          {problems.map((entry, index) => (
            <button
              key={entry.id}
              className={
                selectedProblemIndex === index
                  ? 'w-9 h-9 rounded-lg  border border-[#8fe5c3] text-[#8fe5c3] text-sm font-semibold bg-[rgba(79,155,122,0.18)] transition-all duration-150'
                  : 'w-9 h-9 rounded-lg border border-line-strong bg-bg-soft text-text-default text-sm font-semibold transition-all duration-150 hover:bg-bg-hover'
              }
              onClick={() => setSelectedProblemIndex(index)}
              title={entry.title}
            >
              {index + 1}
            </button>
          ))}
        </aside>

        <section className={`border border-line-default rounded-card bg-bg-elevated shadow-card p-4 overflow-y-auto ${mode === 'arena' ? 'lg:row-[1/span_2]' : 'lg:col-[2] lg:row-[1]'}`}>
          {loadingContest ? <p className="text-text-muted text-sm mb-3">Loading contest...</p> : null}

          {mode === 'arena' ? (
            <>
              <div className="flex items-center justify-between gap-3 mb-2">
                <h2 className="m-0 font-serif font-medium text-xl text-text-default">{problem.title}</h2>
                <span className="inline-flex border border-line-strong rounded-full py-0.5 px-2 text-xs text-text-muted bg-bg-soft">
                  {problem.difficulty}
                </span>
              </div>

              <p className="text-sm leading-relaxed text-text-default">{problem.statement}</p>

              {isOwner && currentProblemArtifact?.verificationStatus !== 'idle' ? (
                <p className="mt-2 text-xs text-text-muted">
                  Hidden Verification: {currentProblemArtifact?.verificationStatus.toUpperCase()}
                  {currentProblemArtifact?.verificationMessage ? ` - ${currentProblemArtifact.verificationMessage}` : ''}
                </p>
              ) : null}

              <h3 className="mt-4 mb-1.5 text-sm uppercase tracking-wider text-text-muted">Input</h3>
              <p className="text-sm leading-relaxed text-text-default">{problem.inputFormat || 'Not specified.'}</p>

              <h3 className="mt-4 mb-1.5 text-sm uppercase tracking-wider text-text-muted">Output</h3>
              <p className="text-sm leading-relaxed text-text-default">{problem.outputFormat || 'Not specified.'}</p>

              <h3 className="mt-4 mb-1.5 text-sm uppercase tracking-wider text-text-muted">Constraints</h3>
              <ul className="pl-4 text-sm text-text-muted flex flex-col gap-1">
                {problem.constraints.map((constraint) => (
                  <li key={constraint}>{constraint}</li>
                ))}
              </ul>

              <h3 className="mt-4 mb-1.5 text-sm uppercase tracking-wider text-text-muted">Examples</h3>
              <div className="flex flex-col gap-2">
                {problem.examples.map((example, index) => (
                  <article
                    key={`${example.input}-${index}`}
                    className="border border-line-strong rounded-lg bg-bg-soft p-2.5 text-sm text-text-default"
                  >
                    <p><strong>Input:</strong> {example.input}</p>
                    <p><strong>Output:</strong> {example.output}</p>
                    {example.explanation ? <p><strong>Why:</strong> {example.explanation}</p> : null}
                  </article>
                ))}
              </div>
            </>
          ) : (
            <div className="flex flex-col gap-3">
              <div className="border border-line-strong rounded-lg bg-bg-soft p-2.5">
                <p className="text-xs uppercase tracking-widest text-text-muted mb-2">Contest Details</p>

                <div className="grid grid-cols-1 xl:grid-cols-2 gap-2">
                  <label className="text-xs text-text-muted flex flex-col gap-1">
                    Contest Title
                    <input
                      className="border border-line-strong rounded-md bg-bg-elevated text-text-default p-2"
                      value={contestTitle}
                      onChange={(event) => setContestTitle(event.target.value)}
                    />
                  </label>

                  <label className="text-xs text-text-muted flex flex-col gap-1">
                    Description
                    <input
                      className="border border-line-strong rounded-md bg-bg-elevated text-text-default p-2"
                      value={contestDescription}
                      onChange={(event) => setContestDescription(event.target.value)}
                    />
                  </label>
                </div>

                <div className="grid grid-cols-1 xl:grid-cols-2 gap-2 mt-2">
                  <label className="text-xs text-text-muted flex flex-col gap-1">
                    Starts At
                    <input
                      type="datetime-local"
                      className="border border-line-strong rounded-md bg-bg-elevated text-text-default p-2"
                      value={contestStartsAt}
                      onChange={(event) => setContestStartsAt(event.target.value)}
                    />
                  </label>
                  <label className="text-xs text-text-muted flex flex-col gap-1">
                    Ends At
                    <input
                      type="datetime-local"
                      className="border border-line-strong rounded-md bg-bg-elevated text-text-default p-2"
                      value={contestEndsAt}
                      onChange={(event) => setContestEndsAt(event.target.value)}
                    />
                  </label>
                </div>

                <div className="flex gap-2 mt-2">
                  <button
                    className="border rounded-lg py-1.5 px-3 text-sm cursor-pointer transition-all duration-120 bg-accent-default text-accent-text hover:brightness-90"
                    onClick={handleSaveContestMetadata}
                  >
                    {activeContestId ? 'Update Metadata' : 'Create Contest'}
                  </button>
                  {activeContestId && canDelete ? (
                    <button
                      className="border rounded-lg py-1.5 px-3 text-sm cursor-pointer transition-all duration-120 border-line-strong text-text-muted bg-bg-elevated hover:bg-bg-hover"
                      onClick={handleDeleteContest}
                    >
                      Delete Contest
                    </button>
                  ) : null}
                  {activeContestId ? <span className="text-xs text-text-muted self-center">Contest ID: {activeContestId}</span> : null}
                </div>
              </div>

              <label className="text-xs text-text-muted flex flex-col gap-1">
                Problem Title
                <input
                  className="border border-line-strong rounded-md bg-bg-soft text-text-default p-2"
                  value={problem.title}
                  onChange={(event) => updateProblem((previous) => ({ ...previous, title: event.target.value }))}
                />
              </label>

              <div className="grid grid-cols-1 xl:grid-cols-2 gap-2">
                <label className="text-xs text-text-muted flex flex-col gap-1">
                  Difficulty
                  <select
                    className="border border-line-strong rounded-md bg-bg-soft text-text-default p-2"
                    value={problem.difficulty}
                    onChange={(event) =>
                      updateProblem((previous) => ({
                        ...previous,
                        difficulty: event.target.value as ContestProblem['difficulty'],
                      }))
                    }
                  >
                    <option value="Easy">Easy</option>
                    <option value="Medium">Medium</option>
                    <option value="Hard">Hard</option>
                  </select>
                </label>

                <label className="text-xs text-text-muted flex flex-col gap-1">
                  Function Name
                  <input
                    className="border border-line-strong rounded-md bg-bg-soft text-text-default p-2"
                    value={problem.functionName}
                    onChange={(event) =>
                      updateProblem((previous) => ({ ...previous, functionName: event.target.value || 'solve' }))
                    }
                  />
                </label>
              </div>

              <label className="text-xs text-text-muted flex flex-col gap-1">
                Problem Statement
                <textarea
                  className="border border-line-strong rounded-md bg-bg-soft text-text-default p-2 min-h-[120px]"
                  value={problem.statement}
                  onChange={(event) => updateProblem((previous) => ({ ...previous, statement: event.target.value }))}
                />
              </label>

              <label className="text-xs text-text-muted flex flex-col gap-1">
                Output Format
                <textarea
                  className="border border-line-strong rounded-md bg-bg-soft text-text-default p-2 min-h-[100px]"
                  value={problem.outputFormat}
                  onChange={(event) => updateProblem((previous) => ({ ...previous, outputFormat: event.target.value }))}
                />
              </label>

              <div className="border border-line-strong rounded-lg bg-bg-soft p-2.5">
                <div className="flex items-center justify-between gap-2 mb-2">
                  <p className="text-xs uppercase tracking-widest text-text-muted">Constraints</p>
                  <button
                    className="border rounded-md px-2 py-1 text-xs bg-bg-elevated border-line-strong text-text-default hover:bg-bg-hover"
                    onClick={() => updateProblem((previous) => ({ ...previous, constraints: [...previous.constraints, ''] }))}
                  >
                    Add Constraint
                  </button>
                </div>

                <div className="flex flex-col gap-2">
                  {problem.constraints.map((constraint, index) => (
                    <div key={`${constraint}-${index}`} className="flex gap-2">
                      <input
                        className="flex-1 border border-line-strong rounded-md bg-bg-elevated text-text-default p-2 text-sm"
                        value={constraint}
                        onChange={(event) =>
                          updateProblem((previous) => ({
                            ...previous,
                            constraints: previous.constraints.map((entry, entryIndex) =>
                              entryIndex === index ? event.target.value : entry
                            ),
                          }))
                        }
                      />
                      <button
                        className="border rounded-md px-2 py-1 text-xs border-line-strong text-text-muted hover:bg-bg-hover"
                        onClick={() =>
                          updateProblem((previous) => ({
                            ...previous,
                            constraints: previous.constraints.filter((_, entryIndex) => entryIndex !== index),
                          }))
                        }
                      >
                        Remove
                      </button>
                    </div>
                  ))}
                </div>
              </div>

              <div className="border border-line-strong rounded-lg bg-bg-soft p-2.5">
                <div className="flex items-center justify-between gap-2 mb-2">
                  <p className="text-xs uppercase tracking-widest text-text-muted">Examples</p>
                  <button
                    className="border rounded-md px-2 py-1 text-xs bg-bg-elevated border-line-strong text-text-default hover:bg-bg-hover"
                    onClick={() =>
                      updateProblem((previous) => ({
                        ...previous,
                        examples: [...previous.examples, { input: '', output: '', explanation: '' }],
                      }))
                    }
                  >
                    Add Example
                  </button>
                </div>

                <div className="flex flex-col gap-2">
                  {problem.examples.map((example, index) => (
                    <div key={`${example.input}-${index}`} className="border border-line-default rounded-md p-2 bg-bg-elevated">
                      <div className="grid grid-cols-1 xl:grid-cols-2 gap-2">
                        <input
                          className="border border-line-strong rounded-md bg-bg-soft text-text-default p-2 text-sm"
                          value={example.input}
                          onChange={(event) =>
                            updateProblem((previous) => ({
                              ...previous,
                              examples: previous.examples.map((entry, entryIndex) =>
                                entryIndex === index ? { ...entry, input: event.target.value } : entry
                              ),
                            }))
                          }
                          placeholder="Input"
                        />
                        <input
                          className="border border-line-strong rounded-md bg-bg-soft text-text-default p-2 text-sm"
                          value={example.output}
                          onChange={(event) =>
                            updateProblem((previous) => ({
                              ...previous,
                              examples: previous.examples.map((entry, entryIndex) =>
                                entryIndex === index ? { ...entry, output: event.target.value } : entry
                              ),
                            }))
                          }
                          placeholder="Output"
                        />
                      </div>
                      <div className="flex gap-2 mt-2">
                        <input
                          className="flex-1 border border-line-strong rounded-md bg-bg-soft text-text-default p-2 text-sm"
                          value={example.explanation || ''}
                          onChange={(event) =>
                            updateProblem((previous) => ({
                              ...previous,
                              examples: previous.examples.map((entry, entryIndex) =>
                                entryIndex === index ? { ...entry, explanation: event.target.value } : entry
                              ),
                            }))
                          }
                          placeholder="Explanation"
                        />
                        <button
                          className="border rounded-md px-2 py-1 text-xs border-line-strong text-text-muted hover:bg-bg-hover"
                          onClick={() =>
                            updateProblem((previous) => ({
                              ...previous,
                              examples: previous.examples.filter((_, entryIndex) => entryIndex !== index),
                            }))
                          }
                        >
                          Remove
                        </button>
                      </div>
                    </div>
                  ))}
                </div>
              </div>
            </div>
          )}
        </section>

        {mode === 'arena' ? (
          <section className="flex flex-col min-h-0 border border-line-default rounded-card bg-bg-elevated shadow-card overflow-hidden">
          <div className="border-b border-line-default p-2 flex justify-between items-center gap-2.5 bg-bg-soft">
            <div className="flex items-center gap-2">
              <span className="text-xs uppercase tracking-wider text-text-muted">Language</span>
              <select
                className="border border-line-strong rounded-md bg-bg-elevated text-text-default px-2 py-1 text-xs"
                value={editorLanguage}
                onChange={(event) => setEditorLanguage(event.target.value as EditorLanguage)}
              >
                <option value="python">Python</option>
                <option value="cpp">C++</option>
                <option value="java">Java</option>
              </select>
            </div>
            <div className="flex gap-1.5 flex-wrap">
              <button
                className="border rounded-lg py-1.5 px-3 text-sm cursor-pointer transition-all duration-120 border-line-strong text-text-default bg-bg-elevated hover:bg-bg-hover"
                onClick={() => setShowEditorSettings((previous) => !previous)}
              >
                Editor Settings
              </button>
              <button
                className="border rounded-lg py-1.5 px-3 text-sm cursor-pointer transition-all duration-120 bg-accent-default text-accent-text hover:brightness-90"
                onClick={handleRunSamples}
              >
                Run Sample
              </button>
              <button
                className="border rounded-lg py-1.5 px-3 text-sm cursor-pointer transition-all duration-120 bg-accent-default text-accent-text hover:brightness-90 disabled:opacity-[0.68] disabled:cursor-not-allowed"
                onClick={handleSubmit}
                disabled={submitting}
              >
                {submitting ? 'Submitting...' : 'Submit'}
              </button>
            </div>
          </div>
          {showEditorSettings ? (
            <div className="border-b border-line-default p-2.5 bg-bg-elevated grid grid-cols-1 md:grid-cols-2 xl:grid-cols-4 gap-2">
              <label className="text-xs text-text-muted flex flex-col gap-1">
                Font Size
                <input
                  type="number"
                  min={10}
                  max={28}
                  className="border border-line-strong rounded-md bg-bg-soft text-text-default p-2"
                  value={editorSettings.fontSize}
                  onChange={(event) =>
                    setEditorSettings((previous) => ({
                      ...previous,
                      fontSize: Number(event.target.value) || 14,
                    }))
                  }
                />
              </label>

              <label className="text-xs text-text-muted flex flex-col gap-1">
                Tab Size
                <input
                  type="number"
                  min={1}
                  max={8}
                  className="border border-line-strong rounded-md bg-bg-soft text-text-default p-2"
                  value={editorSettings.tabSize}
                  onChange={(event) =>
                    setEditorSettings((previous) => ({
                      ...previous,
                      tabSize: Number(event.target.value) || 4,
                    }))
                  }
                />
              </label>

              <label className="text-xs text-text-muted flex flex-col gap-1">
                Word Wrap
                <select
                  className="border border-line-strong rounded-md bg-bg-soft text-text-default p-2"
                  value={editorSettings.wordWrap}
                  onChange={(event) =>
                    setEditorSettings((previous) => ({
                      ...previous,
                      wordWrap: event.target.value as EditorWordWrap,
                    }))
                  }
                >
                  <option value="off">Off</option>
                  <option value="on">On</option>
                  <option value="wordWrapColumn">Word Wrap Column</option>
                  <option value="bounded">Bounded</option>
                </select>
              </label>

              <label className="text-xs text-text-muted flex flex-col gap-1">
                Line Numbers
                <select
                  className="border border-line-strong rounded-md bg-bg-soft text-text-default p-2"
                  value={editorSettings.lineNumbers}
                  onChange={(event) =>
                    setEditorSettings((previous) => ({
                      ...previous,
                      lineNumbers: event.target.value as EditorLineNumbers,
                    }))
                  }
                >
                  <option value="on">On</option>
                  <option value="off">Off</option>
                  <option value="relative">Relative</option>
                  <option value="interval">Interval</option>
                </select>
              </label>

              <label className="text-xs text-text-muted inline-flex items-center gap-2">
                <input
                  type="checkbox"
                  checked={editorSettings.insertSpaces}
                  onChange={(event) =>
                    setEditorSettings((previous) => ({
                      ...previous,
                      insertSpaces: event.target.checked,
                    }))
                  }
                />
                Use Spaces (instead of tabs)
              </label>

              <label className="text-xs text-text-muted inline-flex items-center gap-2">
                <input
                  type="checkbox"
                  checked={editorSettings.minimap}
                  onChange={(event) =>
                    setEditorSettings((previous) => ({
                      ...previous,
                      minimap: event.target.checked,
                    }))
                  }
                />
                Show Minimap
              </label>

              <label className="text-xs text-text-muted inline-flex items-center gap-2">
                <input
                  type="checkbox"
                  checked={editorSettings.smoothScrolling}
                  onChange={(event) =>
                    setEditorSettings((previous) => ({
                      ...previous,
                      smoothScrolling: event.target.checked,
                    }))
                  }
                />
                Smooth Scrolling
              </label>

              <label className="text-xs text-text-muted inline-flex items-center gap-2">
                <input
                  type="checkbox"
                  checked={editorSettings.formatOnType}
                  onChange={(event) =>
                    setEditorSettings((previous) => ({
                      ...previous,
                      formatOnType: event.target.checked,
                    }))
                  }
                />
                Format on Type
              </label>

              <label className="text-xs text-text-muted inline-flex items-center gap-2">
                <input
                  type="checkbox"
                  checked={editorSettings.formatOnPaste}
                  onChange={(event) =>
                    setEditorSettings((previous) => ({
                      ...previous,
                      formatOnPaste: event.target.checked,
                    }))
                  }
                />
                Format on Paste
              </label>
            </div>
          ) : null}
          <div className="flex-1 min-h-0 overflow-hidden">
            <Editor
              height="100%"
              language={editorLanguageToMonacoLanguage(editorLanguage)}
              value={code}
              onChange={(value) => {
                const next = value || '';
                setCode(next);
              }}
              theme="vs-dark"
              options={{
                minimap: { enabled: editorSettings.minimap },
                fontSize: editorSettings.fontSize,
                tabSize: editorSettings.tabSize,
                insertSpaces: editorSettings.insertSpaces,
                wordWrap: editorSettings.wordWrap,
                lineNumbers: editorSettings.lineNumbers,
                smoothScrolling: editorSettings.smoothScrolling,
                formatOnType: editorSettings.formatOnType,
                formatOnPaste: editorSettings.formatOnPaste,
                fontFamily: "'IBM Plex Mono', monospace",
                scrollBeyondLastLine: false,
                automaticLayout: true,
              }}
            />
          </div>
          </section>
        ) : null}

        <section className={`border border-line-default rounded-card bg-bg-elevated shadow-card overflow-hidden ${mode === 'create' ? 'lg:col-[3] lg:row-[1]' : ''}`}>
          <div className="p-3 text-sm text-text-default overflow-y-auto h-full flex flex-col gap-3">
            {mode === 'arena' ? (
              <>
                {problem.sampleTests.length ? (
                  <>
                    <div className="border-b border-line-default pb-2 flex gap-1.5 flex-wrap">
                      {problem.sampleTests.map((testCase, index) => (
                        <button
                          key={testCase.id}
                          className={
                            selectedSampleIndex === index
                              ? 'border border-[#80d8ff] text-[#80d8ff] bg-[rgba(69,118,139,0.2)] rounded-md px-2 py-1 text-xs transition-all duration-150'
                              : 'border border-line-strong rounded-md px-2 py-1 text-xs text-text-muted bg-bg-elevated transition-all duration-150 hover:bg-bg-hover'
                          }
                          onClick={() => setSelectedSampleIndex(index)}
                        >
                          Test {index + 1}
                        </button>
                      ))}
                    </div>

                    <div>
                      <p><strong>Input:</strong></p>
                      <pre className="mt-1 whitespace-pre-wrap break-words rounded-md border border-line-default bg-bg-soft p-2 text-xs font-mono text-text-default">{selectedSample.input}</pre>
                    </div>
                    <div>
                      <p><strong>Expected:</strong></p>
                      <pre className="mt-1 whitespace-pre-wrap break-words rounded-md border border-line-default bg-bg-soft p-2 text-xs font-mono text-text-default">{selectedSample.expected}</pre>
                    </div>
                    {selectedSample.explanation ? <p><strong>Note:</strong> {selectedSample.explanation}</p> : null}

                    {selectedRunCase ? (
                      <div
                        className={
                          selectedRunCase.passed
                            ? 'mt-3 border rounded-lg p-2.5 border-[#2f5c47] text-[#a1efc9] bg-[rgba(46,166,111,0.12)]'
                            : 'mt-3 border rounded-lg p-2.5 border-[#603333] text-[#efb3b3] bg-[rgba(219,94,94,0.12)]'
                        }
                      >
                        <p><strong>Status:</strong> {selectedRunCase.passed ? 'Passed' : 'Failed'}</p>
                        <div>
                          <p><strong>Your Output:</strong></p>
                          <pre className="mt-1 whitespace-pre-wrap break-words rounded-md border border-line-default bg-bg-soft p-2 text-xs font-mono text-text-default">{selectedRunCase.received || 'No valid output'}</pre>
                        </div>
                        {selectedRunCase.error ? <p><strong>Error:</strong> {selectedRunCase.error}</p> : null}
                      </div>
                    ) : (
                      <p className="text-text-muted text-sm">Run sample tests to inspect case-by-case output.</p>
                    )}
                  </>
                ) : (
                  <p className="text-text-muted text-sm">No sample testcases available for this problem.</p>
                )}
              </>
            ) : (
              <>
                {renderCaseEditor('sample', 'Sample Test Cases', problem.sampleTests)}
                {renderCaseEditor('hidden', 'Hidden Test Cases', problem.hiddenTests)}

                <div className="border border-line-strong rounded-lg bg-bg-soft p-2.5">
                  <p className="text-xs uppercase tracking-widest text-text-muted mb-2">Hidden Tests + Correct Solution</p>

                  <label className="text-xs text-text-muted flex flex-col gap-1">
                    Hidden Tests Zip (optional, files: test_X and out_X)
                    <input
                      type="file"
                      accept=".zip"
                      className="border border-line-strong rounded-md bg-bg-elevated text-text-default p-2"
                      onChange={(event) => {
                        const file = event.target.files?.[0] || null;
                        setProblemArtifacts((previous) => ({
                          ...previous,
                          [problem.id]: {
                            hiddenZipFile: file,
                            correctSolutionFile: previous[problem.id]?.correctSolutionFile || null,
                            correctSolution: previous[problem.id]?.correctSolution || '',
                            correctSolutionFileName: previous[problem.id]?.correctSolutionFileName || '',
                            verificationStatus: 'pending',
                            verificationMessage: 'Pending verification. Save problem to validate.',
                          },
                        }));
                      }}
                    />
                  </label>

                  <label className="text-xs text-text-muted flex flex-col gap-1 mt-2">
                    Correct Solution File (required, supports .cpp/.py/.java/.js)
                    <input
                      type="file"
                      accept=".cpp,.cc,.cxx,.py,.java,.js,.txt"
                      className="border border-line-strong rounded-md bg-bg-elevated text-text-default p-2"
                      onChange={async (event) => {
                        const file = event.target.files?.[0] || null;

                        if (!file) {
                          setProblemArtifacts((previous) => ({
                            ...previous,
                            [problem.id]: {
                              hiddenZipFile: previous[problem.id]?.hiddenZipFile || null,
                              correctSolutionFile: null,
                              correctSolution: '',
                              correctSolutionFileName: '',
                              verificationStatus: 'pending',
                              verificationMessage: 'Pending verification. Save problem to validate.',
                            },
                          }));
                          return;
                        }

                        try {
                          const content = await file.text();
                          setProblemArtifacts((previous) => ({
                            ...previous,
                            [problem.id]: {
                              hiddenZipFile: previous[problem.id]?.hiddenZipFile || null,
                              correctSolutionFile: file,
                              correctSolution: content,
                              correctSolutionFileName: file.name,
                              verificationStatus: 'pending',
                              verificationMessage: 'Pending verification. Save problem to validate.',
                            },
                          }));
                          toast.success(`Loaded correct solution file: ${file.name}`);
                        } catch {
                          toast.error('Unable to read correct solution file.');
                        }
                      }}
                    />
                  </label>

                  {problemArtifacts[problem.id]?.correctSolutionFileName ? (
                    <p className="text-xs text-text-muted mt-2">
                      Selected file: {problemArtifacts[problem.id]?.correctSolutionFileName}
                    </p>
                  ) : null}

                  {currentProblemArtifact?.verificationStatus !== 'idle' ? (
                    <p className="text-xs text-text-muted mt-2">
                      Verification: {currentProblemArtifact?.verificationStatus.toUpperCase()}
                      {currentProblemArtifact?.verificationMessage ? ` - ${currentProblemArtifact.verificationMessage}` : ''}
                    </p>
                  ) : null}

                  <button
                    className="mt-2 border rounded-lg py-1.5 px-3 text-sm cursor-pointer transition-all duration-120 bg-accent-default text-accent-text hover:brightness-90"
                    onClick={handleSaveCurrentProblem}
                  >
                    Save Problem To Contest
                  </button>
                </div>
              </>
            )}

            {runResult ? (
              <p className="mt-2 text-xs uppercase tracking-wide text-text-muted">
                Run Result: {runResult.passedCount}/{runResult.totalCount} sample tests passed
              </p>
            ) : null}

            {submitResult ? (
              <p className="mt-2 text-xs uppercase tracking-wide text-text-muted">
                Submit Result: {submitResult.passedCount}/{submitResult.totalCount} total tests passed
              </p>
            ) : null}
          </div>
        </section>
      </div>
    </div>
  );
};

export default ContestPage;
