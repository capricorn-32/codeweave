import React from 'react';
import { useNavigate } from 'react-router-dom';
import { useAuthStore } from '../features/auth/store/authStore';

const LandingPage: React.FC = () => {
  const navigate = useNavigate();
  const { user } = useAuthStore();

  return (
    <div className="cw-landing">
      <div className="cw-landing-noise" />
      <section className="cw-landing-hero">
        <div className="cw-landing-copy">
          <p className="cw-kicker cw-reveal">Realtime Pair Programming</p>
          <h1 className="cw-reveal">Code rooms that feel like a live studio.</h1>
          <p className="cw-landing-subtitle cw-reveal">
            Build, debug, and ship together with collaborative sessions, fast execution loops, and
            clean developer ergonomics.
          </p>
          <div className="cw-landing-cta cw-reveal">
            {user ? (
              <button className="cw-btn-primary" onClick={() => navigate('/dashboard')}>
                Open Dashboard
              </button>
            ) : (
              <>
                <button className="cw-btn-primary" onClick={() => navigate('/signup')}>
                  Start Free
                </button>
                <button className="cw-btn-ghost" onClick={() => navigate('/login')}>
                  Sign In
                </button>
              </>
            )}
          </div>
        </div>

        <div className="cw-landing-stage cw-reveal">
          <div className="cw-stage-topbar">
            <span className="cw-stage-dot" />
            <span className="cw-stage-dot" />
            <span className="cw-stage-dot" />
            <p>Session: architecture-review</p>
          </div>
          <div className="cw-stage-code">
            <div>
              <span className="cw-code-line-no">01</span>
              <span className="cw-code-line">
                <span className="cw-code-kw">func</span>{' '}
                <span className="cw-code-fn">broadcast</span>
                (<span className="cw-code-var">room</span>{' '}
                <span className="cw-code-type">string</span>, <span className="cw-code-var">payload</span>{' '}
                <span className="cw-code-type">[]byte</span>){' '}
                <span className="cw-code-type">error</span>{' '}
                <span className="cw-code-op">{'{'}</span>
              </span>
            </div>
            <div>
              <span className="cw-code-line-no">02</span>
              <span className="cw-code-line">
                {'  '}<span className="cw-code-kw">if</span>{' '}
                <span className="cw-code-call">len</span>(<span className="cw-code-var">payload</span>){' '}
                <span className="cw-code-op">==</span>{' '}
                <span className="cw-code-num">0</span>{' '}
                <span className="cw-code-op">{'{'}</span>
              </span>
            </div>
            <div>
              <span className="cw-code-line-no">03</span>
              <span className="cw-code-line">
                {'    '}<span className="cw-code-kw">return</span>{' '}
                <span className="cw-code-err">ErrEmptyPayload</span>
              </span>
            </div>
            <div>
              <span className="cw-code-line-no">04</span>
              <span className="cw-code-line">
                {'  '}<span className="cw-code-op">{'}'}</span>
              </span>
            </div>
            <div>
              <span className="cw-code-line-no">05</span>
              <span className="cw-code-line">
                {'  '}<span className="cw-code-kw">return</span>{' '}
                <span className="cw-code-var">hub</span>.
                <span className="cw-code-call">Publish</span>
                (<span className="cw-code-var">room</span>, <span className="cw-code-var">payload</span>)
              </span>
            </div>
            <div>
              <span className="cw-code-line-no">06</span>
              <span className="cw-code-line"><span className="cw-code-op">{'}'}</span></span>
            </div>
            <div>
              <span className="cw-code-line-no">07</span>
              <span className="cw-code-line">
                <span className="cw-code-kw">var</span>{' '}
                <span className="cw-code-var">publishErr</span>{' '}
                <span className="cw-code-type">error</span>
              </span>
            </div>
            <div>
              <span className="cw-code-line-no">08</span>
              <span className="cw-code-line">
                <span className="cw-code-var">_</span>{' '}
                <span className="cw-code-op">=</span>{' '}
                <span className="cw-code-var">publishErr</span>
              </span>
            </div>
          </div>
          <div className="cw-stage-foot">
            <span className="cw-chip live">3 collaborators online</span>
            <span className="cw-chip">Build 41ms</span>
          </div>
        </div>
      </section>

      <section className="cw-feature-band">
        <article className="cw-feature-card cw-reveal">
          <h3>Single-source sessions</h3>
          <p>Shared files, synchronized presence, and focused execution in one workspace.</p>
        </article>
        <article className="cw-feature-card cw-reveal">
          <h3>Immediate feedback loop</h3>
          <p>Compile and run from the editor without breaking your collaboration flow.</p>
        </article>
        <article className="cw-feature-card cw-reveal">
          <h3>Built for teams</h3>
          <p>Track sessions by context and keep projects discoverable from your dashboard.</p>
        </article>
      </section>
    </div>
  );
};

export default LandingPage;