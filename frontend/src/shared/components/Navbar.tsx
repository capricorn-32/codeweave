import React from 'react';
import { useNavigate } from 'react-router-dom';
import { useAuthStore } from '../../features/auth/store/authStore';

const Navbar: React.FC = () => {
  const navigate = useNavigate();
  const { user, logout } = useAuthStore();

  const handleLogout = async () => {
    await logout();
    navigate('/login');
  };

  return (
    <nav className="cw-navbar">
      <div className="cw-navbar-inner">
        <button className="cw-brand" onClick={() => navigate('/dashboard')}>
          <span className="cw-brand-dot" />
          <span>CodeWeave</span>
        </button>
        <div className="cw-nav-actions">
          <button className="cw-nav-ghost" onClick={() => navigate('/dashboard')}>
            Sessions
          </button>
          <div className="cw-user-pill">
            <strong>{user?.username}</strong>
            <span>{user?.email}</span>
          </div>
          <button onClick={handleLogout} className="cw-nav-danger">
            Sign out
          </button>
        </div>
      </div>
    </nav>
  );
};

export default Navbar;
