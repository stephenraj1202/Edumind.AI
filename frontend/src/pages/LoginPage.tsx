import { useState } from 'react';
import { Link } from 'react-router-dom';
import '../App.css';

export default function LoginPage() {
  const [role, setRole] = useState<'student' | 'professional'>('student');

  return (
    <div className="login-page">
      {/* Background orbs */}
      <div className="login-bg-orb" style={{ width: 500, height: 500, background: 'rgba(124,58,237,0.25)', top: -150, left: -150 }} />
      <div className="login-bg-orb" style={{ width: 400, height: 400, background: 'rgba(236,72,153,0.2)', bottom: -100, right: -100 }} />

      <div className="login-card">
        {/* Logo */}
        <div className="login-logo">
          <div className="login-logo-icon">🎓</div>
          <span className="login-logo-text">EduMind AI</span>
        </div>

        <h1 className="login-title">Welcome Back!</h1>
        <p className="login-subtitle">Sign in to continue your learning journey</p>

        {/* Role selector */}
        <div className="login-role-selector">
          <button
            className={`login-role-btn ${role === 'student' ? 'active' : ''}`}
            onClick={() => setRole('student')}
            type="button"
          >
            🎓 Student
          </button>
          <button
            className={`login-role-btn ${role === 'professional' ? 'active' : ''}`}
            onClick={() => setRole('professional')}
            type="button"
          >
            💼 Professional
          </button>
        </div>

        {/* Google Sign In */}
        <a href={`/auth/google?role=${role}`} className="btn-google">
          <svg viewBox="0 0 24 24" xmlns="http://www.w3.org/2000/svg">
            <path d="M22.56 12.25c0-.78-.07-1.53-.2-2.25H12v4.26h5.92c-.26 1.37-1.04 2.53-2.21 3.31v2.77h3.57c2.08-1.92 3.28-4.74 3.28-8.09z" fill="#4285F4"/>
            <path d="M12 23c2.97 0 5.46-.98 7.28-2.66l-3.57-2.77c-.98.66-2.23 1.06-3.71 1.06-2.86 0-5.29-1.93-6.16-4.53H2.18v2.84C3.99 20.53 7.7 23 12 23z" fill="#34A853"/>
            <path d="M5.84 14.09c-.22-.66-.35-1.36-.35-2.09s.13-1.43.35-2.09V7.07H2.18C1.43 8.55 1 10.22 1 12s.43 3.45 1.18 4.93l2.85-2.22.81-.62z" fill="#FBBC05"/>
            <path d="M12 5.38c1.62 0 3.06.56 4.21 1.64l3.15-3.15C17.45 2.09 14.97 1 12 1 7.7 1 3.99 3.47 2.18 7.07l3.66 2.84c.87-2.6 3.3-4.53 6.16-4.53z" fill="#EA4335"/>
          </svg>
          Continue with Google as {role === 'student' ? 'Student' : 'Professional'}
        </a>

        <div className="login-divider">
          <span>Why Google Sign In?</span>
        </div>

        {/* Feature highlights */}
        <div className="login-features">
          <div className="login-feature">
            <span className="login-feature-icon">🔒</span>
            <span>Secure OAuth2 — no passwords stored</span>
          </div>
          <div className="login-feature">
            <span className="login-feature-icon">⚡</span>
            <span>One click to access your dashboard</span>
          </div>
          <div className="login-feature">
            <span className="login-feature-icon">🎓</span>
            <span>New? We'll create your account automatically</span>
          </div>
        </div>

        <Link to="/" className="login-back">
          ← Back to home
        </Link>
      </div>
    </div>
  );
}
