import React from 'react';
import { getVerdictDisplay, formatExecutionMetrics } from '../shared/utils/editorPersistence';

interface VerdictDisplayProps {
  verdict: string;
  executionTimeMs?: number;
  memoryUsedKb?: number;
  output?: string;
  error?: string;
}

const VerdictDisplay: React.FC<VerdictDisplayProps> = ({
  verdict,
  executionTimeMs,
  memoryUsedKb,
  output,
  error
}) => {
  const { label, color } = getVerdictDisplay(verdict);
  const metrics = formatExecutionMetrics(executionTimeMs, memoryUsedKb);

  return (
    <div
      style={{
        border: `2px solid ${color.border}`,
        backgroundColor: color.bg,
        borderRadius: '8px',
        padding: '16px',
        marginBottom: '16px'
      }}
    >
      {/* Verdict header */}
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '12px' }}>
        <div style={{ fontSize: '18px', fontWeight: 'bold', color: color.text }}>
          {label}
        </div>
        {metrics && (
          <div style={{ fontSize: '12px', color: color.text, opacity: 0.8 }}>
            {metrics}
          </div>
        )}
      </div>

      {/* Output or error */}
      {(output || error) && (
        <pre
          style={{
            backgroundColor: '#ffffff',
            borderRadius: '4px',
            padding: '12px',
            fontSize: '12px',
            fontFamily: 'monospace',
            maxHeight: '200px',
            overflowY: 'auto',
            margin: 0,
            color: error ? '#991b1b' : '#000000',
            border: `1px solid ${error ? '#fecaca' : '#e5e7eb'}`
          }}
        >
          {error || output || '(No output)'}
        </pre>
      )}
    </div>
  );
};

export default VerdictDisplay;
