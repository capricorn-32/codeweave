/**
 * useVerdictPolling - Hook for polling submission verdicts
 */

import { useEffect, useRef, useState } from 'react';

export interface VerdictResult {
  verdict: string;
  execution_time_ms?: number;
  memory_used_kb?: number;
  output?: string;
  error?: string;
}

export function useVerdictPolling(
  submissionId: string | null,
  onComplete: (result: VerdictResult) => void,
  onError: (error: string) => void,
  pollIntervalMs: number = 1500,
  maxWaitMs: number = 30000
) {
  const [isPolling, setIsPolling] = useState(false);
  const pollStartTimeRef = useRef<number>(0);
  const pollIntervalRef = useRef<NodeJS.Timeout | null>(null);
  const pollCountRef = useRef(0);

  useEffect(() => {
    if (!submissionId) {
      setIsPolling(false);
      return;
    }

    setIsPolling(true);
    pollStartTimeRef.current = Date.now();
    pollCountRef.current = 0;

    const pollVerdictFetch = async () => {
      try {
        // TODO: Replace with actual API endpoint when available
        // const response = await fetch(`/api/v1/submissions/${submissionId}/verdict`);
        // const result = await response.json();
        
        // For now, simulate a delayed verdict response
        pollCountRef.current++;
        const elapsedMs = Date.now() - pollStartTimeRef.current;

        // Simulate getting verdict after a few polls
        if (pollCountRef.current > 2) {
          onComplete({
            verdict: 'AC',
            execution_time_ms: 100,
            memory_used_kb: 512,
            output: 'Code executed successfully'
          });
          setIsPolling(false);
          if (pollIntervalRef.current) {
            clearInterval(pollIntervalRef.current);
          }
          return;
        }

        // Check timeout
        if (elapsedMs > maxWaitMs) {
          onError('Judge is taking longer than expected. Check your network or retry.');
          setIsPolling(false);
          if (pollIntervalRef.current) {
            clearInterval(pollIntervalRef.current);
          }
          return;
        }
      } catch (error) {
        onError(`Failed to poll verdict: ${error instanceof Error ? error.message : 'Unknown error'}`);
        setIsPolling(false);
        if (pollIntervalRef.current) {
          clearInterval(pollIntervalRef.current);
        }
      }
    };

    // Poll immediately and then at regular intervals
    pollVerdictFetch();
    pollIntervalRef.current = setInterval(pollVerdictFetch, pollIntervalMs);

    return () => {
      if (pollIntervalRef.current) {
        clearInterval(pollIntervalRef.current);
      }
      setIsPolling(false);
    };
  }, [submissionId, onComplete, onError, pollIntervalMs, maxWaitMs]);

  return { isPolling };
}
