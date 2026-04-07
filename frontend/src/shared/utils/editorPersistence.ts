/**
 * Editor state persistence utilities
 * Handles localStorage for code editor content
 */

const EDITOR_STORAGE_PREFIX = 'codeweave_editor_';

/**
 * Save code to localStorage with debouncing
 */
let saveTimeout: NodeJS.Timeout | null = null;

export function saveCodeToLocalStorage(sessionId: string, code: string, delayMs: number = 500): void {
  if (saveTimeout) {
    clearTimeout(saveTimeout);
  }

  saveTimeout = setTimeout(() => {
    const key = `${EDITOR_STORAGE_PREFIX}${sessionId}`;
    try {
      localStorage.setItem(key, code);
    } catch (error) {
      console.warn('Failed to save code to localStorage:', error);
    }
  }, delayMs);
}

/**
 * Load code from localStorage
 */
export function loadCodeFromLocalStorage(sessionId: string): string | null {
  const key = `${EDITOR_STORAGE_PREFIX}${sessionId}`;
  try {
    return localStorage.getItem(key);
  } catch (error) {
    console.warn('Failed to load code from localStorage:', error);
    return null;
  }
}

/**
 * Clear code from localStorage
 */
export function clearCodeFromLocalStorage(sessionId: string): void {
  const key = `${EDITOR_STORAGE_PREFIX}${sessionId}`;
  try {
    localStorage.removeItem(key);
  } catch (error) {
    console.warn('Failed to clear code from localStorage:', error);
  }
}

/**
 * Verdict color mapping
 */
export const VERDICT_COLORS: Record<string, { bg: string; text: string; border: string }> = {
  'AC': {
    bg: '#dcfce7',   // Green background
    text: '#16a34a', // Green text
    border: '#16a34a'
  },
  'WA': {
    bg: '#fee2e2',   // Red background
    text: '#dc2626', // Red text
    border: '#dc2626'
  },
  'TLE': {
    bg: '#fef3c7',   // Yellow background
    text: '#ca8a04', // Yellow text
    border: '#ca8a04'
  },
  'MLE': {
    bg: '#fed7aa',   // Orange background
    text: '#ea580c', // Orange text
    border: '#ea580c'
  },
  'RE': {
    bg: '#f3e8ff',   // Purple background
    text: '#9333ea', // Purple text
    border: '#9333ea'
  },
  'PENDING': {
    bg: '#e0e7ff',   // Indigo background
    text: '#4f46e5', // Indigo text
    border: '#4f46e5'
  },
  'ERROR': {
    bg: '#fee2e2',   // Red background
    text: '#991b1b', // Dark red text
    border: '#991b1b'
  }
};

/**
 * Get verdict display information
 */
export function getVerdictDisplay(verdict: string): { label: string; color: typeof VERDICT_COLORS['AC'] } {
  const colors = VERDICT_COLORS[verdict] || VERDICT_COLORS['ERROR'];
  
  const labels: Record<string, string> = {
    'AC': 'Accepted',
    'WA': 'Wrong Answer',
    'TLE': 'Time Limit Exceeded',
    'MLE': 'Memory Limit Exceeded',
    'RE': 'Runtime Error',
    'PENDING': 'Pending',
    'ERROR': 'Error'
  };

  return {
    label: labels[verdict] || verdict,
    color: colors
  };
}

/**
 * Format execution metrics for display
 */
export function formatExecutionMetrics(executionTimeMs?: number, memoryUsedKb?: number): string {
  const parts: string[] = [];
  
  if (executionTimeMs !== undefined) {
    if (executionTimeMs < 1000) {
      parts.push(`${executionTimeMs}ms`);
    } else {
      parts.push(`${(executionTimeMs / 1000).toFixed(2)}s`);
    }
  }
  
  if (memoryUsedKb !== undefined) {
    if (memoryUsedKb < 1024) {
      parts.push(`${memoryUsedKb}KB`);
    } else {
      parts.push(`${(memoryUsedKb / 1024).toFixed(2)}MB`);
    }
  }
  
  return parts.join(' | ');
}
