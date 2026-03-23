import { useEffect } from 'react';
import { Navigate, Route, Routes } from 'react-router-dom';
import { Toaster } from 'react-hot-toast';
import { useAuthStore } from './features/auth/store/authStore';
import Navbar from './shared/components/Navbar';
import LoginPage from './pages/LoginPage';
import SignupPage from './pages/SignupPage';
import DashboardPage from './pages/DashboardPage';
import EditorPage from './pages/EditorPage';
import LandingPage from './pages/LandingPage';
import ContestPage from './pages/ContestPage';
import './App.css';

function App() {
  const { user, loadUser, initializing } = useAuthStore();

  useEffect(() => {
    loadUser().catch(() => undefined);
  }, [loadUser]);

  if (initializing) {
    return (
      <div className="cw-loading-screen">
        <div className="cw-loader-card">
          <h1>CodeWeave</h1>
          <p>Preparing your workspace...</p>
        </div>
      </div>
    );
  }

  return (
    <div className="cw-app-shell">
      <Toaster position="top-right" />
      {user ? <Navbar /> : null}
      <Routes>
        <Route path="/" element={<LandingPage />} />
        <Route path="/login" element={user ? <Navigate to="/dashboard" replace /> : <LoginPage />} />
        <Route path="/signup" element={user ? <Navigate to="/dashboard" replace /> : <SignupPage />} />
        <Route path="/dashboard" element={user ? <DashboardPage /> : <Navigate to="/login" replace />} />
        <Route path="/contest" element={user ? <ContestPage /> : <Navigate to="/login" replace />} />
        <Route
          path="/editor/:sessionId"
          element={user ? <EditorPage /> : <Navigate to="/login" replace />}
        />
        <Route path="*" element={<Navigate to={user ? '/dashboard' : '/'} replace />} />
      </Routes>
    </div>
  );
}

export default App;
