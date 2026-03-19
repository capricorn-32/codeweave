import React, { useCallback, useEffect, useRef } from 'react';
import Editor from '@monaco-editor/react';

interface CodeEditorProps {
  language: string;
  code: string;
  onChange: (code: string) => void;
  onCompile: () => void;
  onExecute: () => void;
  compiling: boolean;
  executing: boolean;
}

const CodeEditor: React.FC<CodeEditorProps> = ({
  language,
  code,
  onChange,
  onCompile,
  onExecute,
  compiling,
  executing,
}) => {
  const containerRef = useRef<HTMLDivElement | null>(null);
  const editorRef = useRef<any>(null);
  const frameRef = useRef<number | null>(null);

  const scheduleLayout = useCallback(() => {
    if (frameRef.current !== null) {
      window.cancelAnimationFrame(frameRef.current);
    }

    frameRef.current = window.requestAnimationFrame(() => {
      editorRef.current?.layout();
      frameRef.current = null;
    });
  }, []);

  useEffect(() => {
    const container = containerRef.current;
    if (!container) return;

    const observer = new ResizeObserver(() => {
      scheduleLayout();
    });

    observer.observe(container);

    return () => {
      observer.disconnect();
      if (frameRef.current !== null) {
        window.cancelAnimationFrame(frameRef.current);
        frameRef.current = null;
      }
    };
  }, [scheduleLayout]);

  const handleEditorMount = (editor: any) => {
    editorRef.current = editor;
    scheduleLayout();
  };

  return (
    <div className="cw-editor-card" ref={containerRef}>
      <div className="cw-editor-toolbar">
        <span className="cw-lang-chip">{language.toUpperCase()}</span>
        <div className="cw-editor-toolbar-actions">
        <button
          onClick={onCompile}
          disabled={compiling}
          className="cw-btn-primary"
        >
          {compiling ? 'Compiling...' : 'Compile'}
        </button>
        <button
          onClick={onExecute}
          disabled={executing}
          className="cw-btn-success"
        >
          {executing ? 'Running...' : 'Run'}
        </button>
        </div>
      </div>
      <div className="cw-editor-mount">
        <Editor
          height="100%"
          language={language}
          value={code}
          onMount={handleEditorMount}
          onChange={(value) => onChange(value || '')}
          theme="vs-dark"
          options={{
            minimap: { enabled: false },
            fontSize: 14,
            lineNumbers: 'on',
            automaticLayout: false,
            roundedSelection: false,
            scrollBeyondLastLine: false,
            fontFamily: "'IBM Plex Mono', monospace",
          }}
        />
      </div>
    </div>
  );
};

export default CodeEditor;
