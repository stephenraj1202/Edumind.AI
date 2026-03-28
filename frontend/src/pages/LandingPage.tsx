import { useEffect, useRef } from 'react';
import { Link } from 'react-router-dom';
import '../App.css';

const FEATURES = [
  { icon: '🧠', title: 'AI Chat Tutor', desc: 'Ask anything, get instant AI-powered explanations tailored to your level.', color: '#7c3aed', bg: 'rgba(124,58,237,0.15)' },
  { icon: '📚', title: 'Smart Curriculum', desc: 'CBSE & Matriculation boards, Class 1–12, with adaptive difficulty.', color: '#ec4899', bg: 'rgba(236,72,153,0.15)' },
  { icon: '🎯', title: 'Mock Tests', desc: 'Timed MCQ, written & coding tests with AI evaluation and reports.', color: '#f97316', bg: 'rgba(249,115,22,0.15)' },
  { icon: '🎤', title: 'Spoken English', desc: 'Record your voice, get AI feedback on pronunciation and fluency.', color: '#10b981', bg: 'rgba(16,185,129,0.15)' },
  { icon: '🏆', title: 'Gamification', desc: 'Earn XP, unlock badges, climb leaderboards and keep your streak alive.', color: '#fbbf24', bg: 'rgba(251,191,36,0.15)' },
  { icon: '📊', title: 'Analytics', desc: 'Track your progress, spot weak areas and see improvement trends.', color: '#06b6d4', bg: 'rgba(6,182,212,0.15)' },
];

const FLOAT_CARDS = [
  { icon: '🔥', text: '42-day streak!', color: '#f97316', delay: '0s', dur: '3s' },
  { icon: '⭐', text: '2,400 XP earned', color: '#fbbf24', delay: '0.5s', dur: '4s' },
  { icon: '🎯', text: '94% accuracy', color: '#10b981', delay: '1s', dur: '3.5s' },
  { icon: '🏅', text: 'Gold badge unlocked', color: '#a78bfa', delay: '1.5s', dur: '4.5s' },
];

export default function LandingPage() {
  const starsRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!starsRef.current) return;
    const container = starsRef.current;
    for (let i = 0; i < 80; i++) {
      const star = document.createElement('div');
      const size = Math.random() * 3 + 1;
      star.className = 'star';
      star.style.cssText = `
        width:${size}px; height:${size}px;
        left:${Math.random() * 100}%; top:${Math.random() * 100}%;
        --dur:${2 + Math.random() * 4}s; --delay:${Math.random() * 4}s;
      `;
      container.appendChild(star);
    }
  }, []);

  return (
    <div className="landing">
      <div className="stars-bg" ref={starsRef} />

      {/* Orbs */}
      <div className="hero-orb orb-1" />
      <div className="hero-orb orb-2" />
      <div className="hero-orb orb-3" />

      {/* Nav */}
      <nav className="nav">
        <a href="/" className="nav-logo">
          <div className="nav-logo-icon">🎓</div>
          <span>EduMind AI</span>
        </a>
        <div className="nav-links">
          <a href="#features">Features</a>
          <a href="#stats">Stats</a>
          <Link to="/login" className="btn-primary" style={{ padding: '10px 24px', fontSize: '14px' }}>
            <span>Get Started</span>
          </Link>
        </div>
      </nav>

      {/* Hero */}
      <section className="hero-section">
        <div className="hero-badge animate-fadeInUp">
          <span>✨</span> AI-Powered Education Platform
        </div>
        <h1 className="hero-title">
          <span className="gradient-text">Learn Smarter,</span>
          <br />
          Achieve More
        </h1>
        <p className="hero-subtitle animate-fadeInUp delay-200">
          Your personal AI tutor for CBSE & Matriculation boards. Master every subject with adaptive learning, mock tests, and real-time feedback.
        </p>
        <div className="hero-cta">
          <Link to="/login" className="btn-primary">
            <span>🚀 Start Learning Free</span>
          </Link>
        </div>

        <div className="hero-float-cards">
          {FLOAT_CARDS.map((c) => (
            <div
              key={c.text}
              className="float-card"
              style={{ '--dur': c.dur, '--delay': c.delay, color: c.color } as React.CSSProperties}
            >
              <span className="float-card-icon">{c.icon}</span>
              {c.text}
            </div>
          ))}
        </div>
      </section>

      {/* Stats */}
      <section className="stats-section" id="stats">
        <div className="stats-grid">
          {[
            { num: '50K+', label: 'Active Students' },
            { num: '1,200+', label: 'Practice Questions' },
            { num: '12', label: 'Classes Covered' },
            { num: '98%', label: 'Satisfaction Rate' },
          ].map((s) => (
            <div key={s.label} className="stat-card animate-fadeInUp">
              <div className="stat-number">{s.num}</div>
              <div className="stat-label">{s.label}</div>
            </div>
          ))}
        </div>
      </section>

      {/* Features */}
      <section className="features-section" id="features">
        <div className="section-header">
          <div className="section-tag">Everything You Need</div>
          <h2 className="section-title">Built for <span className="gradient-text">Student Success</span></h2>
          <p className="section-subtitle">From Class 1 to competitive exams — we've got every step covered.</p>
        </div>
        <div className="features-grid">
          {FEATURES.map((f, i) => (
            <div
              key={f.title}
              className="feature-card animate-fadeInUp"
              style={{ animationDelay: `${i * 0.1}s` }}
            >
              <div className="feature-icon" style={{ background: f.bg, color: f.color }}>
                {f.icon}
              </div>
              <div className="feature-title">{f.title}</div>
              <div className="feature-desc">{f.desc}</div>
            </div>
          ))}
        </div>
      </section>

      {/* CTA Banner */}
      <section style={{ padding: '80px 40px', position: 'relative', zIndex: 1, textAlign: 'center' }}>
        <div style={{
          maxWidth: 700, margin: '0 auto', padding: '60px 40px', borderRadius: 32,
          background: 'linear-gradient(135deg, rgba(124,58,237,0.3), rgba(236,72,153,0.2))',
          border: '1px solid rgba(124,58,237,0.4)',
        }}>
          <h2 className="section-title" style={{ marginBottom: 16 }}>Ready to <span className="gradient-text">Level Up?</span></h2>
          <p style={{ color: 'var(--text-muted)', marginBottom: 32, fontSize: 18 }}>
            Join thousands of students already learning smarter with EduMind AI.
          </p>
          <Link to="/login" className="btn-primary" style={{ fontSize: 18, padding: '16px 40px' }}>
            <span>🎓 Start Your Journey</span>
          </Link>
        </div>
      </section>

      {/* Footer */}
      <footer style={{
        padding: '32px 40px', borderTop: '1px solid var(--border)',
        textAlign: 'center', color: 'var(--text-muted)', fontSize: 14,
        position: 'relative', zIndex: 1,
      }}>
        © 2026 EduMind AI · Built with ❤️ for students everywhere
      </footer>
    </div>
  );
}
