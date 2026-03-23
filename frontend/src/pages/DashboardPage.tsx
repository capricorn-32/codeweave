import React, { useState, useEffect } from 'react';
import { useNavigate } from 'react-router-dom';
import { dashboardService } from '../features/dashboard/services/dashboard';
import { Session, SessionPresence } from '../features/dashboard/types';
import { contestService } from '../features/contest/services/contest';
import { ContestSummary } from '../features/contest/types';
import { getApiErrorMessage } from '../shared/utils/apiError';

const DashboardPage: React.FC = () => {
  const navigate = useNavigate();
  const [sessions, setSessions] = useState<Session[]>([]);
  const [loading, setLoading] = useState(true);
  const [showModal, setShowModal] = useState(false);
  const [presenceBySession, setPresenceBySession] = useState<Record<string, SessionPresence>>({});
  const [title, setTitle] = useState('');
  const [description, setDescription] = useState('');
  const [isPublic, setIsPublic] = useState(false);
  const [error, setError] = useState('');
  const [creating, setCreating] = useState(false);
  const [upcomingContests, setUpcomingContests] = useState<ContestSummary[]>([]);
  const [ongoingContests, setOngoingContests] = useState<ContestSummary[]>([]);

  useEffect(() => {
    loadSessions().catch(() => undefined);
    loadContests().catch(() => undefined);
  }, []);

  const loadContests = async () => {
    try {
      const [upcomingResponse, ongoingResponse] = await Promise.all([
        contestService.listUpcoming(),
        contestService.listOngoing(),
      ]);

      setUpcomingContests(Array.isArray(upcomingResponse.data) ? upcomingResponse.data : []);
      setOngoingContests(Array.isArray(ongoingResponse.data) ? ongoingResponse.data : []);
    } catch {
      setUpcomingContests([]);
      setOngoingContests([]);
    }
  };

  const loadSessions = async () => {
    try {
      setLoading(true);
      setError('');
      const response = await dashboardService.listSessions();
      setSessions(Array.isArray(response.data) ? response.data : []);

      try {
        const presenceResponse = await dashboardService.listSessionPresence();
        setPresenceBySession(presenceResponse.data || {});
      } catch {
        setPresenceBySession({});
      }
    } catch (err: any) {
      setError(getApiErrorMessage(err, 'Failed to load sessions'));
      setSessions([]);
    } finally {
      setLoading(false);
    }
  };

  const handleCreateSession = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!title.trim()) {
      setError('Session name is required');
      return;
    }

    try {
      setCreating(true);
      setError('');
      const response = await dashboardService.createSession(title, description, isPublic);
      setTitle('');
      setDescription('');
      setIsPublic(false);
      setShowModal(false);
      navigate(`/editor/${response.data.id}`);
    } catch (err: any) {
      setError(getApiErrorMessage(err, 'Failed to create session'));
    } finally {
      setCreating(false);
    }
  };

  const handleDeleteSession = async (id: string) => {
    try {
      await dashboardService.deleteSession(id);
      await loadSessions();
    } catch (err: any) {
      setError(getApiErrorMessage(err, 'Failed to delete session'));
    }
  };

  const formatDate = (iso: string) => {
    return new Date(iso).toLocaleString();
  };

  const safeSessions = Array.isArray(sessions) ? sessions : [];
  const totalPublic = safeSessions.filter((session) => session.is_public).length;

  return (
    <div className="cw-dashboard">
      <div className="cw-dashboard-inner">
        <div className="cw-dashboard-hero cw-reveal">
          <div className="cw-page-hero">
            <div>
              <p className="cw-kicker">Workspace Control</p>
              <h1>Live Sessions</h1>
              <p>Create and manage collaborative coding rooms.</p>
            </div>
            <div className="cw-inline-actions">
              <button
                onClick={() => setShowModal(true)}
                className="cw-btn-success"
              >
                New Session
              </button>
            </div>
          </div>

          <div className="cw-dashboard-metrics">
            <div className="cw-metric-pill">
              <span>Total</span>
              <strong>{safeSessions.length}</strong>
            </div>
            <div className="cw-metric-pill">
              <span>Public</span>
              <strong>{totalPublic}</strong>
            </div>
            <div className="cw-metric-pill">
              <span>Private</span>
              <strong>{safeSessions.length - totalPublic}</strong>
            </div>
          </div>
        </div>

        {error ? <div className="cw-alert-error">{error}</div> : null}

        {ongoingContests.length > 0 ? (
          <div className="cw-dashboard-hero cw-reveal">
            <div className="cw-page-hero">
              <div>
                <p className="cw-kicker">Contest Arena</p>
                <h1>Ongoing Contests</h1>
                <p>Jump into a live contest right now.</p>
              </div>
            </div>

            <div className="cw-session-grid">
              {ongoingContests.map((contest) => (
                <article key={contest.id} className="cw-session-card">
                  <h3>{contest.title}</h3>
                  <p>{contest.description || 'No description provided.'}</p>
                  <div className="cw-session-meta">
                    <span>Ends</span>
                    <span>{formatDate(contest.ends_at)}</span>
                  </div>
                  <div className="cw-session-actions">
                    <button className="cw-btn-primary" onClick={() => navigate(`/contest?contestId=${contest.id}`)}>
                      Open Contest
                    </button>
                  </div>
                </article>
              ))}
            </div>
          </div>
        ) : null}

        {upcomingContests.length > 0 ? (
          <div className="cw-dashboard-hero cw-reveal">
            <div className="cw-page-hero">
              <div>
                <p className="cw-kicker">Contest Calendar</p>
                <h1>Upcoming Contests</h1>
                <p>Plan and prepare before contests go live.</p>
              </div>
            </div>

            <div className="cw-session-grid">
              {upcomingContests.map((contest) => (
                <article key={contest.id} className="cw-session-card">
                  <h3>{contest.title}</h3>
                  <p>{contest.description || 'No description provided.'}</p>
                  <div className="cw-session-meta">
                    <span>Starts</span>
                    <span>{formatDate(contest.starts_at)}</span>
                  </div>
                  <div className="cw-session-actions">
                    <button className="cw-btn-primary" onClick={() => navigate(`/contest?contestId=${contest.id}`)}>
                      Open Contest
                    </button>
                  </div>
                </article>
              ))}
            </div>
          </div>
        ) : null}

        {loading ? (
          <div className="cw-empty">Loading sessions...</div>
        ) : safeSessions.length === 0 ? (
          <div className="cw-empty">No sessions yet. Create one to get started.</div>
        ) : (
          <div className="cw-session-grid">
            {safeSessions.map((session, index) => (
              <article
                key={session.id}
                className="cw-session-card cw-reveal"
                style={{ animationDelay: `${index * 80}ms` }}
              >
                <h3>{session.name}</h3>
                <p>{session.description || 'No description provided.'}</p>
                <div className="cw-session-meta">
                  <span>{session.is_public ? 'Public' : 'Private'}</span>
                  <span>{presenceBySession[session.id]?.connected_count || 0} connected</span>
                </div>
                <div className="cw-session-meta">
                  <span>{formatDate(session.created_at)}</span>
                </div>
                <div className="cw-session-actions">
                  <button className="cw-btn-primary" onClick={() => navigate(`/editor/${session.id}`)}>
                    Open Editor
                  </button>
                  <button className="cw-btn-ghost" onClick={() => handleDeleteSession(session.id)}>
                    Delete
                  </button>
                </div>
              </article>
            ))}
          </div>
        )}
      </div>

      {showModal && (
        <div className="cw-modal-backdrop" onClick={() => setShowModal(false)}>
          <div className="cw-modal" onClick={(e) => e.stopPropagation()}>
            <h2>Create Session</h2>
            <form className="cw-form" onSubmit={handleCreateSession}>
              <label>
                Session name
                <input
                  type="text"
                  placeholder="Backend Interview Prep"
                  value={title}
                  onChange={(e) => setTitle(e.target.value)}
                  required
                />
              </label>
              <label>
                Description
                <textarea
                  placeholder="What are you building together?"
                  value={description}
                  onChange={(e) => setDescription(e.target.value)}
                  rows={3}
                />
              </label>

              <div>
                <p>Visibility</p>
                <div className="cw-inline-actions">
                  <button
                    type="button"
                    className={isPublic ? 'cw-btn-primary' : 'cw-btn-ghost'}
                    onClick={() => setIsPublic(true)}
                  >
                    Public
                  </button>
                  <button
                    type="button"
                    className={!isPublic ? 'cw-btn-primary' : 'cw-btn-ghost'}
                    onClick={() => setIsPublic(false)}
                  >
                    Private
                  </button>
                </div>
              </div>

              <div className="cw-inline-actions">
                <button className="cw-btn-success" type="submit" disabled={creating}>
                  {creating ? 'Creating...' : 'Create'}
                </button>
                <button type="button" className="cw-btn-ghost" onClick={() => setShowModal(false)}>
                  Cancel
                </button>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  );
};

export default DashboardPage;
