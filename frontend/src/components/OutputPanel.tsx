import React from 'react';

interface OutputPanelProps {
  stdout: string;
  stderr: string;
  compileOutput: string;
  execTime: number;
}

const OutputPanel: React.FC<OutputPanelProps> = ({ stdout, stderr, compileOutput, execTime }) => {
  const hasOutput = !!compileOutput || !!stdout || !!stderr;

  return (
    <div className="cw-output-card">
      <div className="cw-output-head">
        <span>Terminal</span>
        {execTime > 0 && <span>{execTime}ms</span>}
      </div>
      <div className="cw-output-body">
        {compileOutput && (
          <div className="cw-output-block">
            <div className="cw-output-label info">Build</div>
            <div className="cw-output-text">{compileOutput}</div>
          </div>
        )}
        
        {stdout && (
          <div className="cw-output-block">
            <div className="cw-output-label success">Stdout</div>
            <div className="cw-output-text">{stdout}</div>
          </div>
        )}

        {stderr && (
          <div className="cw-output-block">
            <div className="cw-output-label error">Stderr</div>
            <div className="cw-output-text">{stderr}</div>
          </div>
        )}

        {!hasOutput && <div className="cw-muted">Output will appear here after compile/run.</div>}
      </div>
    </div>
  );
};

export default OutputPanel;
