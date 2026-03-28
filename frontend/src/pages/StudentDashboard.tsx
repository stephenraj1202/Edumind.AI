import { useEffect, useState, useCallback } from 'react';
import { apiClient } from '../api/client';
import { gamification, notifications } from '../api/index';
import type { Notification } from '../api/index';
import { useAuth } from '../hooks/useAuth';
import { useTheme } from '../hooks/useTheme';
import SettingsPanel from '../components/SettingsPanel';
import LeaderboardView from '../components/views/LeaderboardView';
import AnalyticsView from '../components/views/AnalyticsView';
import BookmarksView from '../components/views/BookmarksView';
import AiTutorView from '../components/views/AiTutorView';
import CurriculumView from '../components/views/CurriculumView';
import MockTestsView from '../components/views/MockTestsView';
import SpokenEnglishView from '../components/views/SpokenEnglishView';
import TNBooksView from '../components/views/TNBooksView';
import '../App.css';

type View = 'dashboard' | 'curriculum' | 'tn-books' | 'ai-tutor' | 'mock-tests' | 'spoken' | 'leaderboard' | 'analytics' | 'bookmarks';

interface DailyProgress { completed_today: number; goal: number; }
interface SubjectPerformance { subject: string; accuracy: number; }
interface StudentDashboardData {
  daily_progress: DailyProgress;
  subject_performance: SubjectPerformance[];
  ai_recommendations: string[];
  streak: number;
}

interface LiveStats { totalXP: number; badges: number; rank: number; }

const SUBJECT_META: Record<string, { icon: string; from: string; to: string; bg: string }> = {
  Mathematics:     { icon: '🔢', from: '#7c3aed', to: '#a78bfa', bg: 'rgba(124,58,237,0.15)' },
  Science:         { icon: '🔬', from: '#10b981', to: '#34d399', bg: 'rgba(16,185,129,0.15)' },
  English:         { icon: '📖', from: '#3b82f6', to: '#60a5fa', bg: 'rgba(59,130,246,0.15)' },
  'Social Science':{ icon: '🌍', from: '#f97316', to: '#fb923c', bg: 'rgba(249,115,22,0.15)' },
};
const DEFAULT_META = { icon: '📚', from: '#ec4899', to: '#f472b6', bg: 'rgba(236,72,153,0.15)' };

const RECO_ICONS  = ['💡', '🎯', '📈', '⚡', '🌟'];
const RECO_COLORS = [
  { bg: 'rgba(124,58,237,0.15)', color: '#a78bfa' },
  { bg: 'rgba(236,72,153,0.15)', color: '#f472b6' },
  { bg: 'rgba(249,115,22,0.15)', color: '#fb923c' },
  { bg: 'rgba(16,185,129,0.15)', color: '#34d399' },
  { bg: 'rgba(6,182,212,0.15)',  color: '#22d3ee' },
];

const NAV_ITEMS: { icon: string; label: string; view: View }[] = [
  { icon: '🏠', label: 'Dashboard',     view: 'dashboard'   },
  { icon: '📚', label: 'Curriculum',    view: 'curriculum'  },
  { icon: '📖', label: 'TN Books 1–12', view: 'tn-books'    },
  { icon: '🧠', label: 'AI Tutor',      view: 'ai-tutor'    },
  { icon: '🎯', label: 'Mock Tests',    view: 'mock-tests'  },
  { icon: '🎤', label: 'Spoken English',view: 'spoken'      },
  { icon: '🏆', label: 'Leaderboard',   view: 'leaderboard' },
  { icon: '📊', label: 'Analytics',     view: 'analytics'   },
  { icon: '🔖', label: 'Bookmarks',     view: 'bookmarks'   },
];

export default function StudentDashboard() {
  const { logout, name, email } = useAuth();
  const { theme, toggle: toggleTheme } = useTheme();
  const [activeView, setActiveView] = useState<View>('dashboard');
  const [showSettings, setShowSettings] = useState(false);

  // Hide URL path — replace with clean app URL on mount
  useEffect(() => {
    window.history.replaceState(null, '', '/edumind.ai');
  }, []);

  // Also hide URL whenever view changes
  const navigate = (view: View) => {
    setActiveView(view);
    window.history.replaceState(null, '', '/edumind.ai');
  };

  const getGreeting = () => {
    const h = new Date().getHours();
    if (h < 12) return 'Good morning';
    if (h < 17) return 'Good afternoon';
    if (h < 21) return 'Good evening';
    return 'Good night';
  };
  const [data, setData] = useState<StudentDashboardData | null>(null);
  const [liveStats, setLiveStats] = useState<LiveStats>({ totalXP: 0, badges: 0, rank: 0 });
  const [notifs, setNotifs] = useState<Notification[]>([]);
  const [showNotifs, setShowNotifs] = useState(false);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const fetchDashboard = useCallback(async () => {
    try {
      const res = await apiClient.get<StudentDashboardData>('/dashboard/student');
      setData(res.data);
      setError(null);
    } catch {
      setError('Failed to load dashboard data.');
    } finally {
      setLoading(false);
    }
  }, []);

  const fetchLiveStats = useCallback(async () => {
    try {
      const [lb, badges] = await Promise.all([
        gamification.getLeaderboard(100),
        gamification.getBadges(),
      ]);
      const goal = await gamification.getDailyGoal();
      const myEntry = lb.data.leaderboard.find(e => e.rank > 0);
      setLiveStats({
        totalXP: myEntry?.total_xp ?? 0,
        badges: badges.data.badges?.length ?? 0,
        rank: myEntry?.rank ?? 0,
      });
    } catch { /* stats are non-critical */ }
  }, []);

  const fetchNotifs = useCallback(async () => {
    try {
      const res = await notifications.getNotifications();
      setNotifs(res.data.notifications ?? []);
    } catch { /* non-critical */ }
  }, []);

  useEffect(() => {
    fetchDashboard();
    fetchLiveStats();
    fetchNotifs();
    const id = setInterval(fetchDashboard, 30_000);
    return () => clearInterval(id);
  }, [fetchDashboard, fetchLiveStats, fetchNotifs]);

  const markNotifRead = async (id: number) => {
    try {
      await notifications.markRead(id);
      setNotifs(prev => prev.map(n => n.id === id ? { ...n, read: true } : n));
    } catch { /* ignore */ }
  };

  const unreadCount = notifs.filter(n => !n.read).length;

  const progress = data?.daily_progress;
  const pct = progress ? Math.round((progress.completed_today / progress.goal) * 100) : 0;

  const statCards = [
    { key: 'xp',    icon: '⭐', label: 'Total XP',        value: liveStats.totalXP > 0 ? liveStats.totalXP.toLocaleString() : '—', change: 'Gamification XP',  color: '#fbbf24', bg: 'linear-gradient(135deg,rgba(251,191,36,0.15),rgba(249,115,22,0.1))',   border: 'rgba(251,191,36,0.3)' },
    { key: 'badge', icon: '🏅', label: 'Badges Earned',   value: liveStats.badges > 0 ? String(liveStats.badges) : '—',           change: 'Earned badges',    color: '#a78bfa', bg: 'linear-gradient(135deg,rgba(124,58,237,0.15),rgba(167,139,250,0.1))', border: 'rgba(124,58,237,0.3)' },
    { key: 'tests', icon: '📝', label: 'Tests Taken',     value: '—',                                                              change: 'Take a mock test', color: '#34d399', bg: 'linear-gradient(135deg,rgba(16,185,129,0.15),rgba(52,211,153,0.1))',   border: 'rgba(16,185,129,0.3)', onClick: () => navigate('mock-tests') },
    { key: 'rank',  icon: '🥇', label: 'Leaderboard Rank',value: liveStats.rank > 0 ? `#${liveStats.rank}` : '—',                  change: 'View leaderboard', color: '#f472b6', bg: 'linear-gradient(135deg,rgba(236,72,153,0.15),rgba(244,114,182,0.1))', border: 'rgba(236,72,153,0.3)', onClick: () => navigate('leaderboard') },
  ];

  const renderView = () => {
    switch (activeView) {
      case 'curriculum':  return <CurriculumView />;
      case 'tn-books':    return <TNBooksView />;
      case 'ai-tutor':    return <AiTutorView />;
      case 'mock-tests':  return <MockTestsView />;
      case 'spoken':      return <SpokenEnglishView />;
      case 'leaderboard': return <LeaderboardView />;
      case 'analytics':   return <AnalyticsView />;
      case 'bookmarks':   return <BookmarksView />;
      default:            return renderDashboard();
    }
  };

  const renderDashboard = () => {
    if (loading) return (
      <div className="page-loading">
        <div className="spinner" />
        <p style={{ color: 'var(--text-muted)' }}>Loading your dashboard...</p>
      </div>
    );
    if (error) return (
      <div className="page-error">
        <span style={{ fontSize: 48 }}>😕</span>
        <p>{error}</p>
        <button className="retry-btn" onClick={fetchDashboard}>Try Again</button>
      </div>
    );

    return (
      <>
        {/* Stat Cards */}
        <div className="stats-row">
          {statCards.map((s, i) => (
            <div key={s.key} className="dash-stat-card"
              onClick={s.onClick}
              style={{
                background: s.bg, border: `1px solid ${s.border}`,
                animationDelay: `${i * 0.1}s`,
                '--card-color': s.color,
                cursor: s.onClick ? 'pointer' : 'default',
              } as React.CSSProperties}>
              <span className="dash-stat-icon">{s.icon}</span>
              <div className="dash-stat-value" style={{ color: s.color }}>{s.value}</div>
              <div className="dash-stat-label">{s.label}</div>
              <div className="dash-stat-change change-up">{s.change}</div>
            </div>
          ))}
        </div>

        {/* Streak + Daily Progress */}
        <div className="two-col">
          <div className="streak-widget">
            <div className="streak-flame">🔥</div>
            <div className="streak-info">
              <h3>{data?.streak ?? 0} Days</h3>
              <p>Study Streak — Keep it up!</p>
              <div style={{ marginTop: 8, fontSize: 13, color: 'var(--text-muted)' }}>
                {(data?.streak ?? 0) >= 7 ? '🏅 Week warrior!' : 'Study daily to grow your streak'}
              </div>
            </div>
          </div>

          <div className="progress-card" style={{ margin: 0 }}>
            <div className="progress-card-header">
              <span className="progress-card-title">📅 Daily Goal</span>
              <span className="progress-card-badge" style={{ background: 'rgba(124,58,237,0.2)', color: '#a78bfa' }}>
                {pct}% done
              </span>
            </div>
            <div className="progress-bar-wrap">
              <div className="progress-bar-label">
                <span>Activities completed</span>
                <span>{progress?.completed_today ?? 0} / {progress?.goal ?? 5}</span>
              </div>
              <div className="progress-bar-track">
                <div className="progress-bar-fill"
                  style={{ width: `${pct}%`, '--from': '#7c3aed', '--to': '#ec4899' } as React.CSSProperties} />
              </div>
            </div>
            <p style={{ fontSize: 13, color: 'var(--text-muted)' }}>
              {pct >= 100 ? '🎉 Goal complete! Amazing work!' : `${(progress?.goal ?? 5) - (progress?.completed_today ?? 0)} more to hit your daily goal`}
            </p>
          </div>
        </div>

        {/* Quick Actions */}
        <div className="card-box one-col">
          <div className="card-box-title">⚡ Quick Actions</div>
          <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fill, minmax(140px, 1fr))', gap: 12 }}>
            {NAV_ITEMS.filter(n => n.view !== 'dashboard').map(item => (
              <button key={item.view} onClick={() => navigate(item.view)}
                style={{ padding: '16px 12px', borderRadius: 14, background: 'rgba(124,58,237,0.1)', border: '1px solid rgba(124,58,237,0.25)', color: '#fff', cursor: 'pointer', fontSize: 14, fontWeight: 600, display: 'flex', flexDirection: 'column', alignItems: 'center', gap: 8, transition: 'all 0.2s' }}
                onMouseEnter={e => (e.currentTarget.style.background = 'rgba(124,58,237,0.25)')}
                onMouseLeave={e => (e.currentTarget.style.background = 'rgba(124,58,237,0.1)')}>
                <span style={{ fontSize: 24 }}>{item.icon}</span>
                {item.label}
              </button>
            ))}
          </div>
        </div>

        {/* Subject Performance */}
        <div className="card-box one-col">
          <div className="card-box-title">📚 Subject Performance</div>
          {!data?.subject_performance?.length ? (
            <div style={{ textAlign: 'center', padding: '20px 0' }}>
              <p style={{ color: 'var(--text-muted)', fontSize: 15, marginBottom: 16 }}>Start studying to see your subject stats here!</p>
              <button className="btn-primary" onClick={() => navigate('curriculum')}>📚 Go to Curriculum</button>
            </div>
          ) : (
            <div className="subjects-grid">
              {data.subject_performance.map((s, i) => {
                const meta = SUBJECT_META[s.subject] ?? DEFAULT_META;
                return (
                  <div key={s.subject} className="subject-card"
                    onClick={() => navigate('curriculum')}
                    style={{ background: meta.bg, border: `1px solid ${meta.from}40`, animationDelay: `${i * 0.1}s`, cursor: 'pointer' }}>
                    <span className="subject-card-icon">{meta.icon}</span>
                    <div className="subject-card-name">{s.subject}</div>
                    <div className="subject-card-progress" style={{ color: meta.from }}>{s.accuracy}% accuracy</div>
                    <div className="subject-card-bar">
                      <div className="subject-card-bar-fill"
                        style={{ width: `${s.accuracy}%`, background: `linear-gradient(90deg, ${meta.from}, ${meta.to})` }} />
                    </div>
                  </div>
                );
              })}
            </div>
          )}
        </div>

        {/* AI Recommendations */}
        <div className="card-box one-col">
          <div className="card-box-title">🤖 AI Recommendations</div>
          {!data?.ai_recommendations?.length ? (
            <div style={{ textAlign: 'center', padding: '20px 0' }}>
              <p style={{ color: 'var(--text-muted)', fontSize: 15, marginBottom: 16 }}>Complete some activities to get personalized recommendations.</p>
              <button className="btn-primary" onClick={() => navigate('ai-tutor')}>🧠 Ask AI Tutor</button>
            </div>
          ) : (
            <div className="reco-list">
              {data.ai_recommendations.map((rec, i) => {
                const c = RECO_COLORS[i % RECO_COLORS.length];
                return (
                  <div key={i} className="reco-item">
                    <div className="reco-icon" style={{ background: c.bg, color: c.color }}>{RECO_ICONS[i % RECO_ICONS.length]}</div>
                    <div className="reco-text">{rec}</div>
                  </div>
                );
              })}
            </div>
          )}
        </div>
      </>
    );
  };

  return (
    <>
    <div className="dashboard-layout">
      {/* Sidebar */}
      <aside className="sidebar">
        <div className="sidebar-logo">
          <div className="sidebar-logo-icon">🎓</div>
          <span className="sidebar-logo-text">EduMind AI</span>
        </div>
        <nav className="sidebar-nav">
          <div className="sidebar-section-label">Main Menu</div>
          {NAV_ITEMS.map((item) => (
            <button key={item.view} className={`sidebar-item ${activeView === item.view ? 'active' : ''}`}
              onClick={() => navigate(item.view)}>
              <span className="sidebar-item-icon">{item.icon}</span>
              {item.label}
            </button>
          ))}
        </nav>
        <div className="sidebar-footer">
          <div className="sidebar-user">
            <div className="sidebar-avatar" style={{ fontSize: 16 }}>
              {(name || email || 'S')[0].toUpperCase()}
            </div>
            <div className="sidebar-user-info">
              <div className="sidebar-user-name" title={email || ''}>
                {name || email?.split('@')[0] || 'Student'}
              </div>
              <div className="sidebar-user-role">⭐ {liveStats.totalXP > 0 ? `${liveStats.totalXP} XP` : 'Level 1'}</div>
            </div>
            <button className="sidebar-logout" onClick={logout} title="Logout">⏻</button>
          </div>
        </div>
      </aside>

      {/* Main */}
      <main className="dashboard-main">
        {/* Topbar */}
        <div className="dashboard-topbar">
          <div className="dashboard-greeting">
            <h1>{activeView === 'dashboard' ? `${getGreeting()}, ${name?.split(' ')[0] || 'there'}! 👋` : NAV_ITEMS.find(n => n.view === activeView)?.icon + ' ' + NAV_ITEMS.find(n => n.view === activeView)?.label}</h1>
            <p>{activeView === 'dashboard' ? 'Ready to crush your goals today?' : 'EduMind AI'}</p>
          </div>
          <div className="topbar-actions" style={{ position: 'relative' }}>
            <button className="topbar-btn" title={`Switch to ${theme === 'dark' ? 'light' : 'dark'} mode`} onClick={toggleTheme}>
              {theme === 'dark' ? '☀️' : '🌙'}
            </button>
            <button className="topbar-btn" title="Notifications" onClick={() => setShowNotifs(p => !p)} style={{ position: 'relative' }}>
              🔔
              {unreadCount > 0 && (
                <span style={{ position: 'absolute', top: 4, right: 4, width: 16, height: 16, borderRadius: '50%', background: '#ef4444', color: '#fff', fontSize: 10, fontWeight: 700, display: 'flex', alignItems: 'center', justifyContent: 'center' }}>{unreadCount}</span>
              )}
            </button>
            <button className="topbar-btn" title="Settings" onClick={() => setShowSettings(true)}>⚙️</button>

            {/* Notifications dropdown */}
            {showNotifs && (
              <div style={{ position: 'absolute', top: 52, right: 0, width: 320, background: 'var(--surface)', border: '1px solid var(--border)', borderRadius: 16, zIndex: 100, boxShadow: '0 20px 60px rgba(0,0,0,0.5)', overflow: 'hidden' }}>
                <div style={{ padding: '16px 20px', borderBottom: '1px solid var(--border)', fontWeight: 700, color: '#fff', fontSize: 15 }}>🔔 Notifications</div>
                {notifs.length === 0 ? (
                  <div style={{ padding: 20, color: 'var(--text-muted)', fontSize: 14 }}>No notifications yet.</div>
                ) : (
                  <div style={{ maxHeight: 300, overflowY: 'auto' }}>
                    {notifs.map(n => (
                      <div key={n.id} onClick={() => markNotifRead(n.id)}
                        style={{ padding: '12px 20px', borderBottom: '1px solid rgba(255,255,255,0.05)', cursor: 'pointer', background: n.read ? 'transparent' : 'rgba(124,58,237,0.1)', transition: 'background 0.2s' }}>
                        <p style={{ color: n.read ? 'var(--text-muted)' : '#fff', fontSize: 13, lineHeight: 1.5 }}>{n.message}</p>
                        <span style={{ fontSize: 11, color: 'var(--text-muted)' }}>{new Date(n.created_at).toLocaleDateString()}</span>
                      </div>
                    ))}
                  </div>
                )}
              </div>
            )}
          </div>
        </div>

        {renderView()}
      </main>
    </div>
    {showSettings && <SettingsPanel onClose={() => setShowSettings(false)} />}
    </>
  );
}
