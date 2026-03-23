import React, { useEffect, useRef, useState } from 'react';
import { IoSettingsSharp } from 'react-icons/io5';
import { useNavigate } from 'react-router-dom';
import { useAuthStore } from '../../features/auth/store/authStore';

const SettingsIcon = IoSettingsSharp as React.FC<React.SVGProps<SVGSVGElement>>;

const Navbar: React.FC = () => {
  const navigate = useNavigate();
  const { user, logout } = useAuthStore();
  const [menuOpen, setMenuOpen] = useState(false);
  const menuRef = useRef<HTMLDivElement | null>(null);

  useEffect(() => {
    const handleDocumentClick = (event: MouseEvent) => {
      if (!menuRef.current) return;
      if (!menuRef.current.contains(event.target as Node)) {
        setMenuOpen(false);
      }
    };

    const handleEscape = (event: KeyboardEvent) => {
      if (event.key === 'Escape') {
        setMenuOpen(false);
      }
    };

    document.addEventListener('mousedown', handleDocumentClick);
    document.addEventListener('keydown', handleEscape);

    return () => {
      document.removeEventListener('mousedown', handleDocumentClick);
      document.removeEventListener('keydown', handleEscape);
    };
  }, []);

  const handleLogout = async () => {
    setMenuOpen(false);
    await logout();
    navigate('/login');
  };

  const handleCreateContent = () => {
    setMenuOpen(false);
    navigate('/contest?mode=create');
  };

  const handleOpenContest = () => {
    setMenuOpen(false);
    navigate('/contest?mode=create');
  };

  return (
    <nav className="cw-navbar">
      <div className="cw-navbar-inner">
        <button className="cw-brand" onClick={() => navigate('/dashboard')}>
          <span className="cw-brand-dot" />
          <span>CodeWeave</span>
        </button>
        <div className="cw-nav-actions">
          <div className="cw-settings" ref={menuRef}>
            <button
              type="button"
              className="cw-settings-trigger"
              onClick={() => setMenuOpen((previous) => !previous)}
              aria-label="Open settings"
              aria-haspopup="menu"
              aria-expanded={menuOpen}
            >
              <SettingsIcon aria-hidden="true" focusable="false" />
            </button>

            {menuOpen ? (
              <div className="cw-settings-menu" role="menu" aria-label="Settings menu">
                <button type="button" role="menuitem" className="cw-settings-item" onClick={handleCreateContent}>
                  Create Content
                </button>
                <button type="button" role="menuitem" className="cw-settings-item" onClick={handleOpenContest}>
                  Contest Arena
                </button>
                <button type="button" role="menuitem" className="cw-settings-item" onClick={handleLogout}>
                  Sign out
                </button>
                <div className="cw-settings-user" role="note" aria-label="User info">
                  <strong>{user?.username || 'Unknown user'}</strong>
                  <span>{user?.email || 'No email available'}</span>
                </div>
              </div>
            ) : null}
          </div>
        </div>
      </div>
    </nav>
  );
};

export default Navbar;
