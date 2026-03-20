import React, { useCallback, useEffect, useState } from 'react';
import { useNavigate, useParams } from 'react-router-dom';
import { apiService, File, Collaborator } from '../services/api';
import { useWebSocket } from '../hooks/useWebSocket';
import { useAuthStore } from '../store/auth';
import { getApiErrorMessage } from '../services/api';
import CodeEditor from '../components/CodeEditor';
import OutputPanel from '../components/OutputPanel';
import CollaboratorList from '../components/CollaboratorList';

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
  const [execTime, setExecTime] = useState(0);
  const [statusMessage, setStatusMessage] = useState('');
  const [invalidAccessMessage, setInvalidAccessMessage] = useState('');
  const [loading, setLoading] = useState(true);
  const [compiling, setCompiling] = useState(false);
  const [executing, setExecuting] = useState(false);

  const { connected, send } = useWebSocket(sessionId || '', accessToken, user?.username);

  const loadFile = useCallback(async () => {
    try {
      setLoading(true);
      const response = await apiService.listFiles(sessionId || '');
      // Get the single file for this session
      if (response.data && response.data.length > 0) {
        const file = response.data[0];
        setCurrentFile(file);
        setCode(file.content);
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
      const response = await apiService.getCollaborators(sessionId || '');
      setCollaborators(response.data);
    } catch (err: any) {
      console.error('Error loading collaborators:', err);
      // Don't set status message for collaborator load failure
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
    }
  }, [sessionId, loadFile, loadCollaborators]);

  useEffect(() => {
    setStatusMessage(connected ? 'Live collaboration connected' : 'Offline mode');
  }, [connected]);

  const handleCodeChange = (newCode: string) => {
    setCode(newCode);
    if (!currentFile) return;
    
    setCurrentFile({ ...currentFile, content: newCode });

    // Broadcast edit to collaborators
    if (connected && user?.id) {
      try {
        send({
          type: 'code_update',
          session_id: sessionId,
          user_id: user.id,
          file_id: currentFile.id,
          username: user.username,
          timestamp: new Date().toISOString(),
          data: { content: newCode },
        });
      } catch (err) {
        console.error('Failed to send code update via WebSocket:', err);
      }
    }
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
      const response = await apiService.compile(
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
      const response = await apiService.compile(
        sessionId || '',
        fileToExecute.language as 'cpp' | 'python',
        codeToExecute,
      );
      if (response.data.success) {
        setStdout(response.data.output || 'Execution completed successfully');
        setStatusMessage('Execution successful');
      } else {
        setStderr(response.data.error || 'Execution failed');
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

  const handleSaveFile = async () => {
    if (!currentFile) {
      setStatusMessage('Please load file first');
      return;
    }
    
    try {
      const response = await apiService.updateFile(sessionId || '', currentFile.id, code);
      setCurrentFile(response.data);
      setStatusMessage('Saved successfully');
      console.log('File saved:', response.data);
    } catch (err: any) {
      if (err?.response?.status === 403) {
        setInvalidAccessMessage('Your access to this session has been revoked.');
        setCurrentFile(null);
        return;
      }

      const errorMsg = getApiErrorMessage(err, 'Failed to save file');
      console.error('Save failed:', err);
      setStatusMessage(errorMsg);
    }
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
          <h1>{currentFile?.name || 'Editor'}</h1>
          <p>{statusMessage || 'Ready'}</p>
        </div>
        <div className="cw-inline-actions">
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
          {currentFile && (
            <div className="cw-file-card">
              <div className="cw-section-title">Session File</div>
              <div className="cw-file-info">
                <div><strong>{currentFile.name}</strong></div>
                <div className="cw-muted">{currentFile.language.toUpperCase()}</div>
              </div>
            </div>
          )}
          <CollaboratorList collaborators={collaborators} />
        </aside>

        <main className="cw-editor-main">
          <div className="cw-editor-pane">
            <CodeEditor
              language={currentFile?.language === 'python' ? 'python' : 'cpp'}
              code={code}
              onChange={handleCodeChange}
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
          />
        </main>
      </div>
    </div>
  );
};

export default EditorPage;
