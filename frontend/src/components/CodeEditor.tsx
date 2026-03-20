import React, { useCallback, useEffect, useRef } from 'react';
import Editor from '@monaco-editor/react';

interface RemoteCursor {
  participantId: string;
  username: string;
  line: number;
  column: number;
}

interface CodeEditorProps {
  language: string;
  code: string;
  onChange: (code: string) => void;
  onCursorChange: (line: number, column: number) => void;
  remoteCursors: RemoteCursor[];
  onCompile: () => void;
  onExecute: () => void;
  compiling: boolean;
  executing: boolean;
}

const CodeEditor: React.FC<CodeEditorProps> = ({
  language,
  code,
  onChange,
  onCursorChange,
  remoteCursors,
  onCompile,
  onExecute,
  compiling,
  executing,
}) => {
  const containerRef = useRef<HTMLDivElement | null>(null);
  const editorRef = useRef<any>(null);
  const monacoRef = useRef<any>(null);
  const decorationIdsRef = useRef<string[]>([]);
  const frameRef = useRef<number | null>(null);

  const cursorColorClass = useCallback((participantId: string) => {
    const palette = [
      'cw-remote-cursor-a',
      'cw-remote-cursor-b',
      'cw-remote-cursor-c',
      'cw-remote-cursor-d',
      'cw-remote-cursor-e',
      'cw-remote-cursor-f',
    ];

    let hash = 0;
    for (let i = 0; i < participantId.length; i += 1) {
      hash = (hash * 31 + participantId.charCodeAt(i)) >>> 0;
    }

    return palette[hash % palette.length];
  }, []);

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

  const handleEditorMount = (editor: any, monaco: any) => {
    editorRef.current = editor;
    monacoRef.current = monaco;

    editor.onDidChangeCursorPosition((event: any) => {
      const { lineNumber, column } = event.position;
      onCursorChange(lineNumber, column);
    });

    scheduleLayout();
  };

  useEffect(() => {
    const editor = editorRef.current;
    const monaco = monacoRef.current;
    if (!editor || !monaco) {
      return;
    }

    const model = editor.getModel();
    if (!model) {
      return;
    }

    const decorations = remoteCursors.map((cursor) => {
      const safeLine = Math.min(Math.max(1, cursor.line), model.getLineCount());
      const maxColumn = model.getLineMaxColumn(safeLine);
      const safeColumn = Math.min(Math.max(1, cursor.column), maxColumn);
      const colorClass = cursorColorClass(cursor.participantId);

      return {
        range: new monaco.Range(safeLine, safeColumn, safeLine, safeColumn),
        options: {
          zIndex: 20,
          hoverMessage: { value: `${cursor.username}` },
          before: {
            contentText: ' ',
            inlineClassName: `cw-remote-caret ${colorClass}`,
          },
          after: {
            contentText: ` ${cursor.username}`,
            inlineClassName: `cw-remote-cursor-label ${colorClass}`,
          },
        },
      };
    });

    decorationIdsRef.current = editor.deltaDecorations(decorationIdsRef.current, decorations);
  }, [remoteCursors, cursorColorClass]);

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
