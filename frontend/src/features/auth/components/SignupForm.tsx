import React, { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { useAuthStore } from '../store/authStore';
import { getApiErrorMessage } from '../../../shared/utils/apiError';

const SignupForm: React.FC = () => {
  const navigate = useNavigate();
  const { signup } = useAuthStore();
  const [email, setEmail] = useState('');
  const [username, setUsername] = useState('');
  const [password, setPassword] = useState('');
  const [confirmPassword, setConfirmPassword] = useState('');
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);

  const handleSignup = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');

    if (password !== confirmPassword) {
      setError('Passwords do not match');
      return;
    }

    try {
      setLoading(true);
      await signup(email, password, username);
      navigate('/dashboard');
    } catch (err: any) {
      setError(getApiErrorMessage(err, 'Signup failed'));
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="cw-auth-shell">
      <div className="cw-auth-art alt" />
      <div className="cw-auth-card">
        <h1>Create Account</h1>
        <p>Set up your workspace to build with your team in real-time.</p>

        <form onSubmit={handleSignup} className="cw-form">
          {error ? <div className="cw-alert-error">{error}</div> : null}

          <label>
            Username
            <input
              type="text"
              value={username}
              onChange={(e) => setUsername(e.target.value)}
              placeholder="code_ninja"
              required
            />
          </label>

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

          <label>
            Confirm Password
            <input
              type="password"
              value={confirmPassword}
              onChange={(e) => setConfirmPassword(e.target.value)}
              placeholder="Repeat password"
              required
            />
          </label>

          <button type="submit" disabled={loading} className="cw-btn-success full">
            {loading ? 'Creating account...' : 'Create Account'}
          </button>
        </form>

        <div className="cw-auth-footnote">
          Already have access?
          <button onClick={() => navigate('/login')}>Sign in now</button>
        </div>
      </div>
    </div>
  );
};

export default SignupForm;
