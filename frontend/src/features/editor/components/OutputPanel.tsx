import React from 'react';

interface OutputPanelProps {
  stdout: string;
  stderr: string;
  compileOutput: string;
  execTime: number;
  input: string;
  onInputChange: (value: string) => void;
}

const OutputPanel: React.FC<OutputPanelProps> = ({
  stdout,
  stderr,
  compileOutput,
  execTime,
  input,
  onInputChange,
}) => {
  const hasOutput = !!compileOutput || !!stdout || !!stderr;

  return (
    <div className="cw-terminal-stack">
      <div className="cw-output-card cw-terminal-input-card">
        <div className="cw-output-head">
          <span>Input</span>
        </div>
        <div className="cw-output-body">
          <div className="cw-terminal-input-head">Stdin</div>
          <textarea
            className="bg-transparent w-full h-full p-2 border-none rounded focus:outline-none focus:ring focus:border-black resize-none text-sm"
            value={input}
            onChange={(event) => onInputChange(event.target.value)}
            placeholder="Enter custom input for your program."
            spellCheck={false}
          />
        </div>
      </div>

      <div className="cw-output-card cw-terminal-output-card">
        <div className="cw-output-head">
          <span>Output</span>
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
    </div>
  );
};

export default OutputPanel;
