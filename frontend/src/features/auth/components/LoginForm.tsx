import React, { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { useAuthStore } from '../store/authStore';
import { getApiErrorMessage } from '../../../shared/utils/apiError';

const LoginForm: React.FC = () => {
  const navigate = useNavigate();
  const { signin } = useAuthStore();
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);

  const handleLogin = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    try {
      setLoading(true);
      await signin(email, password);
      navigate('/dashboard');
    } catch (err: any) {
      setError(getApiErrorMessage(err, 'Login failed'));
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="cw-auth-shell">
      <div className="cw-auth-art" />
      <div className="cw-auth-card">
        <h1>Welcome Back</h1>
        <p>Continue your collaborative coding sessions.</p>

        <form onSubmit={handleLogin} className="cw-form">
          {error ? <div className="cw-alert-error">{error}</div> : null}

          <label>
            Email
            <input
              type="email"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              placeholder="you@example.com"
              required
            />
          </label>

          <label>
            Password
            <input
              type="password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              placeholder="Minimum 8 characters"
              required
            />
          </label>

          <button type="submit" disabled={loading} className="cw-btn-primary full">
            {loading ? 'Signing in...' : 'Sign In'}
          </button>
        </form>

        <div className="cw-auth-footnote">
          New to CodeWeave?
          <button onClick={() => navigate('/signup')}>Create an account</button>
        </div>
      </div>
    </div>
  );
};

export default LoginForm;
