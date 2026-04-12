import React, { useCallback, useEffect, useRef, useState } from 'react';
import { useNavigate, useParams } from 'react-router-dom';
import { editorService, File, Collaborator } from '../features/editor/services/editor';
import { useWebSocket } from '../features/editor/hooks/useWebSocket';
import { useAuthStore } from '../features/auth/store/authStore';
import { getApiErrorMessage } from '../shared/utils/apiError';
import * as Y from 'yjs';
import CodeEditor from '../features/editor/components/CodeEditor';
import OutputPanel from '../features/editor/components/OutputPanel';
import CollaboratorList from '../features/editor/components/CollaboratorList';
import { WSMessage, RemoteCursor, ChatMessage } from '../features/editor/types';

const uint8ToBase64 = (bytes: Uint8Array): string => {
  let binary = '';
  const chunk = 0x8000;
  for (let i = 0; i < bytes.length; i += chunk) {
    const segment = bytes.subarray(i, i + chunk);
    binary += String.fromCharCode(...segment);
  }
  return btoa(binary);
};

const base64ToUint8 = (value: string): Uint8Array => {
  const binary = atob(value);
  const bytes = new Uint8Array(binary.length);
  for (let i = 0; i < binary.length; i += 1) {
    bytes[i] = binary.charCodeAt(i);
  }
  return bytes;
};

const EditorPage: React.FC = () => {
  const navigate = useNavigate();
  const { sessionId } = useParams<{ sessionId: string }>();
  const { user, accessToken } = useAuthStore();
  const [currentFile, setCurrentFile] = useState<File | null>(null);
  const [collaborators, setCollaborators] = useState<Collaborator[]>([]);
  const [code, setCode] = useState('');
  const [stdout, setStdout] = useState('');
  const [stderr, setStderr] = useState('');
  const [compileOutput, setCompileOutput] = useState('');
  const [stdin, setStdin] = useState('');
  const [execTime, setExecTime] = useState(0);
  const [statusMessage, setStatusMessage] = useState('');
  const [invalidAccessMessage, setInvalidAccessMessage] = useState('');
  const [loading, setLoading] = useState(true);
  const [compiling, setCompiling] = useState(false);
  const [executing, setExecuting] = useState(false);
  const [remoteCursors, setRemoteCursors] = useState<RemoteCursor[]>([]);
  const [chatMessages, setChatMessages] = useState<ChatMessage[]>([]);
  const [chatDraft, setChatDraft] = useState('');
  const [connectedUserIds, setConnectedUserIds] = useState<string[]>([]);
  const [autoSaving, setAutoSaving] = useState(false);
  const [hasUnsavedChanges, setHasUnsavedChanges] = useState(false);
  const [hydratedSessionIOKey, setHydratedSessionIOKey] = useState<string | null>(null);
  const cursorDebounceRef = useRef<number | null>(null);
  const autoSaveTimerRef = useRef<number | null>(null);
  const saveInFlightRef = useRef(false);
  const lastSavedCodeRef = useRef('');
  const yDocRef = useRef<Y.Doc | null>(null);
  const yTextRef = useRef<Y.Text | null>(null);
  const pendingCRDTUpdatesRef = useRef<string[]>([]);
  const sessionIOKey = sessionId ? `cw:session-io:${sessionId}` : null;

  const { connected, messages, send, clientId } = useWebSocket(sessionId || '', accessToken, user?.username);

  const loadFile = useCallback(async () => {
    try {
      setLoading(true);
      const response = await editorService.listFiles(sessionId || '');
      // Get the single file for this session
      if (response.data && response.data.length > 0) {
        const file = response.data[0];
        setCurrentFile(file);
        setCode(file.content);
        lastSavedCodeRef.current = file.content;
        setHasUnsavedChanges(false);
      } else {
        setStatusMessage('No file found for this session');
      }
    } catch (err: any) {
      if (err?.response?.status === 403) {
        setInvalidAccessMessage('This editor link is invalid or you do not have permission to access this session.');
        setCurrentFile(null);
        return;
      }

      const errorMsg = getApiErrorMessage(err, 'Failed to load file');
      console.error('Error loading file:', err);
      setStatusMessage(errorMsg);
    } finally {
      setLoading(false);
    }
  }, [sessionId]);

  const loadCollaborators = useCallback(async () => {
    try {
      const response = await editorService.getCollaborators(sessionId || '');
      setCollaborators(response.data);
    } catch (err: any) {
      console.error('Error loading collaborators:', err);
      // Don't set status message for collaborator load failure
    }
  }, [sessionId]);

  const loadPresence = useCallback(async () => {
    if (!sessionId) {
      setConnectedUserIds([]);
      return;
    }

    try {
      const response = await editorService.getSessionPresence(sessionId);
      const online = (response.data?.users || []).map((presenceUser) => presenceUser.user_id);
      setConnectedUserIds(online);
    } catch (err) {
      console.error('Error loading presence:', err);
      setConnectedUserIds([]);
    }
  }, [sessionId]);

  useEffect(() => {
    if (sessionId) {
      loadFile().catch((err) => {
        console.error('Uncaught error in loadFile:', err);
      });
      loadCollaborators().catch((err) => {
        console.error('Uncaught error in loadCollaborators:', err);
      });
      loadPresence().catch((err) => {
        console.error('Uncaught error in loadPresence:', err);
      });
    }
  }, [sessionId, loadFile, loadCollaborators, loadPresence]);

  useEffect(() => {
    setHydratedSessionIOKey(null);

    if (!sessionIOKey) {
      setStdin('');
      setStdout('');
      setStderr('');
      setCompileOutput('');
      setExecTime(0);
      setHydratedSessionIOKey(null);
      return;
    }

    try {
      const raw = localStorage.getItem(sessionIOKey);
      if (!raw) {
        setStdin('');
        setStdout('');
        setStderr('');
        setCompileOutput('');
        setExecTime(0);
        setHydratedSessionIOKey(sessionIOKey);
        return;
      }

      const parsed = JSON.parse(raw) as {
        stdin?: string;
        stdout?: string;
        stderr?: string;
        compileOutput?: string;
        execTime?: number;
      };

      setStdin(typeof parsed.stdin === 'string' ? parsed.stdin : '');
      setStdout(typeof parsed.stdout === 'string' ? parsed.stdout : '');
      setStderr(typeof parsed.stderr === 'string' ? parsed.stderr : '');
      setCompileOutput(typeof parsed.compileOutput === 'string' ? parsed.compileOutput : '');
      setExecTime(typeof parsed.execTime === 'number' ? parsed.execTime : 0);
      setHydratedSessionIOKey(sessionIOKey);
    } catch (err) {
      console.error('Failed to restore session terminal state:', err);
      setStdin('');
      setStdout('');
      setStderr('');
      setCompileOutput('');
      setExecTime(0);
      setHydratedSessionIOKey(sessionIOKey);
    }
  }, [sessionIOKey]);

  useEffect(() => {
    if (!sessionIOKey) {
      return;
    }

    // Avoid writing stale values during session transitions before hydration completes.
    if (hydratedSessionIOKey !== sessionIOKey) {
      return;
    }

    try {
      localStorage.setItem(
        sessionIOKey,
        JSON.stringify({
          stdin,
          stdout,
          stderr,
          compileOutput,
          execTime,
        }),
      );
    } catch (err) {
      console.error('Failed to persist session terminal state:', err);
    }
  }, [sessionIOKey, hydratedSessionIOKey, stdin, stdout, stderr, compileOutput, execTime]);

  useEffect(() => {
    setStatusMessage(connected ? 'Live collaboration connected' : 'Offline mode');
  }, [connected]);

  useEffect(() => {
    if (!currentFile) {
      return;
    }

    const doc = new Y.Doc();
    const text = doc.getText('content');
    text.insert(0, currentFile.content || '');

    text.observe(() => {
      const nextContent = text.toString();
      setCode(nextContent);
      setCurrentFile((prev) => {
        if (!prev) {
          return prev;
        }

        if (prev.content === nextContent) {
          return prev;
        }

        return {
          ...prev,
          content: nextContent,
        };
      });
      setHasUnsavedChanges(nextContent !== lastSavedCodeRef.current);
    });

    yDocRef.current = doc;
    yTextRef.current = text;

    if (pendingCRDTUpdatesRef.current.length > 0) {
      for (const updateB64 of pendingCRDTUpdatesRef.current) {
        try {
          Y.applyUpdate(doc, base64ToUint8(updateB64), 'remote');
        } catch (err) {
          console.error('Failed applying buffered CRDT update:', err);
        }
      }
      pendingCRDTUpdatesRef.current = [];
    }

    return () => {
      yDocRef.current = null;
      yTextRef.current = null;
      doc.destroy();
    };
  }, [currentFile]);

  useEffect(() => {
    if (!sessionId || !messages.length) {
      return;
    }

    const message = messages[messages.length - 1] as WSMessage;
    if (!message?.type) {
      return;
    }

    if (message.type === 'crdt_sync') {
      const payload = message.data as { updates?: string[] };
      const updates = Array.isArray(payload?.updates) ? payload.updates : [];
      if (!updates.length) {
        return;
      }

      const doc = yDocRef.current;
      if (!doc) {
        pendingCRDTUpdatesRef.current.push(...updates);
        return;
      }

      for (const updateB64 of updates) {
        try {
          Y.applyUpdate(doc, base64ToUint8(updateB64), 'remote');
        } catch (err) {
          console.error('Failed applying CRDT sync update:', err);
        }
      }
      return;
    }

    if (message.type === 'crdt_update') {
      if (message.client_id && message.client_id === clientId) {
        return;
      }

      const payload = message.data as { update?: string };
      if (typeof payload?.update !== 'string' || payload.update.trim() === '') {
        return;
      }

      const doc = yDocRef.current;
      if (!doc) {
        pendingCRDTUpdatesRef.current.push(payload.update);
        return;
      }

      try {
        Y.applyUpdate(doc, base64ToUint8(payload.update), 'remote');
      } catch (err) {
        console.error('Failed applying CRDT update:', err);
      }
      return;
    }

    if (message.type === 'code_update') {
      if (message.client_id && message.client_id === clientId) {
        return;
      }

      if (message.file_id && currentFile?.id && message.file_id !== currentFile.id) {
        return;
      }

      const payload = message.data as { content?: string };
      if (typeof payload?.content === 'string') {
        setCode(payload.content);
        lastSavedCodeRef.current = payload.content;
        setHasUnsavedChanges(false);
        setCurrentFile((prev) => {
          if (!prev) {
            return prev;
          }

          return {
            ...prev,
            content: payload.content as string,
          };
        });
      }
      return;
    }

    if (message.type === 'cursor_update') {
      if (message.client_id && message.client_id === clientId) {
        return;
      }

      const payload = message.data as { line?: number; column?: number };
      if (typeof payload?.line !== 'number' || typeof payload?.column !== 'number') {
        return;
      }

      const line = payload.line;
      const column = payload.column;

      setRemoteCursors((prev) => {
        const participantId = message.client_id || message.user_id;
        const withoutUser = prev.filter((cursor) => cursor.participantId !== participantId);
        return [
          ...withoutUser,
          {
            participantId,
            username: message.username,
            line,
            column,
          },
        ];
      });
      return;
    }

    if (message.type === 'chat_message') {
      const payload = message.data as { text?: string };
      if (typeof payload?.text !== 'string' || payload.text.trim() === '') {
        return;
      }

      const text = payload.text;

      setChatMessages((prev) => [
        ...prev,
        {
          id: `${message.user_id}-${message.timestamp}`,
          userId: message.user_id,
          username: message.username,
          text,
          timestamp: message.timestamp,
          own: !!message.client_id && message.client_id === clientId,
        },
      ]);
      return;
    }

    if (message.type === 'join' || message.type === 'leave') {
      if (message.type === 'join') {
        setConnectedUserIds((prev) => {
          if (prev.includes(message.user_id)) {
            return prev;
          }

          return [...prev, message.user_id];
        });
      }

      if (message.type === 'leave') {
        const leavingId = message.client_id || message.user_id;
        setRemoteCursors((prev) => prev.filter((cursor) => cursor.participantId !== leavingId));
        setConnectedUserIds((prev) => prev.filter((id) => id !== message.user_id));
      }

      loadCollaborators().catch((err) => {
        console.error('Failed to refresh collaborators after socket event:', err);
      });
    }
  }, [messages, sessionId, user?.id, currentFile, loadCollaborators, clientId]);

  useEffect(() => {
    const doc = yDocRef.current;
    if (!doc || !connected || !user?.id || !sessionId) {
      return;
    }

    const onUpdate = (update: Uint8Array, origin: unknown) => {
      if (origin === 'remote') {
        return;
      }

      if (!currentFile) {
        return;
      }

      send({
        type: 'crdt_update',
        session_id: sessionId,
        client_id: clientId,
        file_id: currentFile.id,
        user_id: user.id,
        username: user.username,
        timestamp: new Date().toISOString(),
        data: {
          update: uint8ToBase64(update),
        },
      });
    };

    doc.on('update', onUpdate);

    return () => {
      doc.off('update', onUpdate);
    };
  }, [connected, user?.id, user?.username, sessionId, clientId, currentFile, send]);

  const handleCodeChange = (newCode: string) => {
    const doc = yDocRef.current;
    const text = yTextRef.current;

    if (doc && text) {
      const current = text.toString();
      if (current === newCode) {
        return;
      }

      doc.transact(() => {
        text.delete(0, text.length);
        text.insert(0, newCode);
      }, 'editor-input');
      return;
    }

    setCode(newCode);
    if (!currentFile) {
      return;
    }
    setHasUnsavedChanges(newCode !== lastSavedCodeRef.current);
    setCurrentFile({ ...currentFile, content: newCode });
  };

  const handleCursorChange = (line: number, column: number) => {
    if (!connected || !currentFile || !user?.id) {
      return;
    }

    if (cursorDebounceRef.current !== null) {
      window.clearTimeout(cursorDebounceRef.current);
    }

    cursorDebounceRef.current = window.setTimeout(() => {
      send({
        type: 'cursor_update',
        session_id: sessionId,
        client_id: clientId,
        file_id: currentFile.id,
        user_id: user.id,
        username: user.username,
        timestamp: new Date().toISOString(),
        data: {
          line,
          column,
        },
      });
      cursorDebounceRef.current = null;
    }, 45);
  };

  useEffect(() => {
    if (!user?.id) {
      return;
    }

    if (connected) {
      setConnectedUserIds((prev) => (prev.includes(user.id) ? prev : [...prev, user.id]));
    } else {
      setConnectedUserIds((prev) => prev.filter((id) => id !== user.id));
    }
  }, [connected, user?.id]);

  useEffect(() => {
    return () => {
      if (cursorDebounceRef.current !== null) {
        window.clearTimeout(cursorDebounceRef.current);
      }

      if (autoSaveTimerRef.current !== null) {
        window.clearTimeout(autoSaveTimerRef.current);
      }
    };
  }, []);

  const handleSendChat = () => {
    if (!connected || !user?.id) {
      return;
    }

    const text = chatDraft.trim();
    if (!text) {
      return;
    }

    const now = new Date().toISOString();
    send({
      type: 'chat_message',
      session_id: sessionId,
      client_id: clientId,
      file_id: currentFile?.id,
      user_id: user.id,
      username: user.username,
      timestamp: now,
      data: { text },
    });

    // Hub does not echo messages to sender, so append optimistic local message.
    setChatMessages((prev) => [
      ...prev,
      {
        id: `${user.id}-${now}`,
        userId: user.id,
        username: user.username,
        text,
        timestamp: now,
        own: true,
      },
    ]);
    setChatDraft('');
  };

  const handleCompile = async () => {
    if (!currentFile) {
      setStatusMessage('Please select a file first');
      return;
    }

    // Capture current file and code to avoid stale closures
    const fileToCompile = currentFile;
    const codeToCompile = code;

    try {
      setCompiling(true);
      setStdout('');
      setStderr('');
      const response = await editorService.compile(
        sessionId || '',
        fileToCompile.language as 'cpp' | 'python',
        codeToCompile,
      );
      setCompileOutput(response.data.output || response.data.error || 'No compiler output');
      setExecTime(response.data.time || 0);
    } catch (error: any) {
      const errorMsg = 'Compilation error: ' + getApiErrorMessage(error, 'Unknown error');
      console.error('Compilation failed:', error);
      setCompileOutput(errorMsg);
      setStatusMessage('Compilation failed');
    } finally {
      setCompiling(false);
    }
  };

  const handleExecute = async () => {
    if (!currentFile) {
      setStatusMessage('Please select a file first');
      return;
    }

    // Capture current file and code to avoid stale closures
    const fileToExecute = currentFile;
    const codeToExecute = code;

    try {
      setExecuting(true);
      setStdout('');
      setStderr('');
      setCompileOutput('');
      const response = await editorService.compile(
        sessionId || '',
        fileToExecute.language as 'cpp' | 'python',
        codeToExecute,
        stdin,
      );
      if (response.data.success) {
        setStdout(response.data.output || 'Execution completed successfully');
        setStatusMessage('Execution successful');
      } else {
        setStderr(response.data.error || response.data.output || 'Execution failed');
        setStatusMessage('Execution failed');
      }
      setExecTime(response.data.time || 0);
    } catch (error: any) {
      const errorMsg = 'Execution error: ' + getApiErrorMessage(error, 'Unknown error');
      console.error('Execution failed:', error);
      setStderr(errorMsg);
      setStatusMessage('Execution error');
    } finally {
      setExecuting(false);
    }
  };

  const persistFile = useCallback(async (trigger: 'manual' | 'auto') => {
    if (!currentFile) {
      if (trigger === 'manual') {
        setStatusMessage('Please load file first');
      }
      return;
    }

    if (saveInFlightRef.current || code === lastSavedCodeRef.current) {
      setHasUnsavedChanges(code !== lastSavedCodeRef.current);
      return;
    }

    saveInFlightRef.current = true;
    if (trigger === 'auto') {
      setAutoSaving(true);
    }

    try {
      const response = await editorService.updateFile(sessionId || '', currentFile.id, code);
      setCurrentFile(response.data);
      lastSavedCodeRef.current = response.data.content;
      setHasUnsavedChanges(false);
      setStatusMessage(trigger === 'auto' ? 'Autosaved' : 'Saved successfully');
    } catch (err: any) {
      if (err?.response?.status === 403) {
        setInvalidAccessMessage('Your access to this session has been revoked.');
        setCurrentFile(null);
        return;
      }

      const errorMsg = getApiErrorMessage(err, 'Failed to save file');
      console.error('Save failed:', err);
      setStatusMessage(errorMsg);
    } finally {
      saveInFlightRef.current = false;
      if (trigger === 'auto') {
        setAutoSaving(false);
      }
    }
  }, [code, currentFile, sessionId]);

  useEffect(() => {
    if (!currentFile || loading || invalidAccessMessage || !hasUnsavedChanges) {
      return;
    }

    if (autoSaveTimerRef.current !== null) {
      window.clearTimeout(autoSaveTimerRef.current);
    }

    autoSaveTimerRef.current = window.setTimeout(() => {
      persistFile('auto').catch((err) => {
        console.error('Autosave failed:', err);
      });
      autoSaveTimerRef.current = null;
    }, 1200);

    return () => {
      if (autoSaveTimerRef.current !== null) {
        window.clearTimeout(autoSaveTimerRef.current);
      }
    };
  }, [code, currentFile, hasUnsavedChanges, invalidAccessMessage, loading, persistFile]);

  const handleSaveFile = async () => {
    await persistFile('manual');
  };

  if (invalidAccessMessage) {
    return (
      <div className="cw-editor-page">
        <div className="cw-editor-layout">
          <main className="cw-editor-main" style={{ maxWidth: 760, margin: '3rem auto' }}>
            <div className="cw-file-card">
              <div className="cw-section-title">Invalid Link</div>
              <h2 style={{ marginTop: '0.5rem' }}>You cannot open this editor</h2>
              <p className="cw-muted" style={{ marginTop: '0.5rem', marginBottom: '1rem' }}>
                {invalidAccessMessage}
              </p>
              <div className="cw-inline-actions">
                <button className="cw-btn-primary" onClick={() => navigate('/dashboard')}>
                  Go to Dashboard
                </button>
              </div>
            </div>
          </main>
        </div>
      </div>
    );
  }

  return (
    <div className="cw-editor-page">
      <div className="cw-editor-head cw-reveal">
        <div className="cw-editor-title-block">
          <p className="cw-kicker">Session Studio</p>
          <div className="flex justify-center items-center gap-2">
            <h1>{currentFile?.name || 'Editor'}</h1>
            {currentFile && <span className="cw-editor-meta-chip mt-2">{currentFile.language.toUpperCase()}</span>}
            {sessionId && <span className="cw-editor-meta-chip mt-2">Session {sessionId.slice(0, 8)}</span>}
            <p className='text-xs mt-2'>{statusMessage || 'Ready'}</p>
          </div>
        </div>
        <div className="cw-inline-actions">
          {autoSaving && <span className="cw-muted">Autosaving...</span>}
          {!autoSaving && hasUnsavedChanges && <span className="cw-muted">Unsaved changes</span>}
          <span className={`cw-status-pill ${connected ? 'online' : 'offline'}`}>
            {connected ? 'Connected' : 'Offline'}
          </span>
          <button className="cw-btn-ghost" onClick={() => navigate('/dashboard')}>
            Back
          </button>
          <button onClick={handleSaveFile} className="cw-btn-primary" disabled={!currentFile}>
            Save
          </button>
        </div>
      </div>

      <div className="cw-editor-layout">
        <aside className="cw-editor-side">
          {loading && <div className="cw-muted">Loading file...</div>}
          <CollaboratorList collaborators={collaborators} onlineUserIds={connectedUserIds} />
          <div className="cw-chat-card">
            <div className="cw-section-title">Live Chat</div>
            <div className="cw-chat-list">
              {chatMessages.length === 0 && <div className="cw-muted">No messages yet.</div>}
              {chatMessages.map((message) => (
                <div
                  key={message.id}
                  className={`cw-chat-item ${message.own ? 'own' : ''}`}
                >
                  <div className="cw-chat-item-head">
                    <strong>{message.username}</strong>
                    <span>{new Date(message.timestamp).toLocaleTimeString()}</span>
                  </div>
                  <div className="cw-chat-item-text">{message.text}</div>
                </div>
              ))}
            </div>
            <div className="cw-chat-compose">
              <input
                value={chatDraft}
                onChange={(event) => setChatDraft(event.target.value)}
                onKeyDown={(event) => {
                  if (event.key === 'Enter') {
                    event.preventDefault();
                    handleSendChat();
                  }
                }}
                placeholder={connected ? 'Send a message...' : 'Connect to chat'}
                disabled={!connected}
              />
              <button className="cw-btn-primary" onClick={handleSendChat} disabled={!connected || !chatDraft.trim()}>
                Send
              </button>
            </div>
          </div>
        </aside>

        <main className="cw-editor-main">
          <div className="cw-editor-pane">
            <CodeEditor
              language={currentFile?.language === 'python' ? 'python' : 'cpp'}
              code={code}
              onChange={handleCodeChange}
              onCursorChange={handleCursorChange}
              remoteCursors={remoteCursors}
              onCompile={handleCompile}
              onExecute={handleExecute}
              compiling={compiling}
              executing={executing}
            />
          </div>
          <OutputPanel
            stdout={stdout}
            stderr={stderr}
            compileOutput={compileOutput}
            execTime={execTime}
            input={stdin}
            onInputChange={setStdin}
          />
        </main>
      </div>
    </div>
  );
};

export default EditorPage;
