import { useEffect, useState } from 'react';
import { analytics } from '../../api/index';
import type { AnalyticsDashboard, TrendPoint } from '../../api/index';

export default function AnalyticsView() {
  const [dash, setDash] = useState<AnalyticsDashboard | null>(null);
  const [trends, setTrends] = useState<TrendPoint[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    Promise.all([analytics.getDashboard(), analytics.getTrends(7)])
      .then(([d, t]) => { setDash(d.data); setTrends(t.data); })
      .catch(() => setError('Failed to load analytics.'))
      .finally(() => setLoading(false));
  }, []);

  if (loading) return <div className="view-loading"><div className="spinner" /></div>;
  if (error) return <div className="view-error">{error}</div>;

  const totalMin = Math.round((dash?.daily_duration_sec ?? 0) / 60);
  const subjects = Object.entries(dash?.study_time_by_subject ?? {});
  const topics = Object.entries(dash?.accuracy_by_topic ?? {});

  return (
    <div className="view-container">
      <div className="view-header">
        <h2>📊 Analytics</h2>
        <p>Your learning insights</p>
      </div>

      <div className="stats-row" style={{ marginBottom: 24 }}>
        <div className="dash-stat-card" style={{ background: 'linear-gradient(135deg,rgba(59,130,246,0.15),rgba(96,165,250,0.1))', border: '1px solid rgba(59,130,246,0.3)' }}>
          <span className="dash-stat-icon">⏱️</span>
          <div className="dash-stat-value" style={{ color: '#60a5fa' }}>{totalMin}m</div>
          <div className="dash-stat-label">Study Time Today</div>
        </div>
        <div className="dash-stat-card" style={{ background: 'linear-gradient(135deg,rgba(16,185,129,0.15),rgba(52,211,153,0.1))', border: '1px solid rgba(16,185,129,0.3)' }}>
          <span className="dash-stat-icon">🎯</span>
          <div className="dash-stat-value" style={{ color: '#34d399' }}>{topics.length}</div>
          <div className="dash-stat-label">Topics Practiced</div>
        </div>
        <div className="dash-stat-card" style={{ background: 'linear-gradient(135deg,rgba(239,68,68,0.15),rgba(248,113,113,0.1))', border: '1px solid rgba(239,68,68,0.3)' }}>
          <span className="dash-stat-icon">⚠️</span>
          <div className="dash-stat-value" style={{ color: '#f87171' }}>{dash?.weak_areas?.length ?? 0}</div>
          <div className="dash-stat-label">Weak Areas</div>
        </div>
      </div>

      {subjects.length > 0 && (
        <div className="card-box one-col">
          <div className="card-box-title">📚 Study Time by Subject</div>
          {subjects.map(([subj, sec]) => (
            <div key={subj} style={{ marginBottom: 14 }}>
              <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 6, fontSize: 14, color: '#fff' }}>
                <span>{subj}</span><span style={{ color: 'var(--text-muted)' }}>{Math.round(Number(sec) / 60)}m</span>
              </div>
              <div className="progress-bar-track">
                <div className="progress-bar-fill" style={{ width: `${Math.min(100, (Number(sec) / 3600) * 100)}%`, '--from': '#7c3aed', '--to': '#ec4899' } as React.CSSProperties} />
              </div>
            </div>
          ))}
        </div>
      )}

      {dash?.weak_areas && dash.weak_areas.length > 0 && (
        <div className="card-box one-col">
          <div className="card-box-title">⚠️ Weak Areas</div>
          <div style={{ display: 'flex', flexWrap: 'wrap', gap: 10 }}>
            {dash.weak_areas.map(area => (
              <span key={area} style={{ padding: '6px 14px', borderRadius: 20, background: 'rgba(239,68,68,0.15)', border: '1px solid rgba(239,68,68,0.3)', color: '#f87171', fontSize: 13, fontWeight: 600 }}>{area}</span>
            ))}
          </div>
        </div>
      )}

      {trends.length > 0 && (
        <div className="card-box one-col">
          <div className="card-box-title">📈 7-Day Trend</div>
          <div style={{ display: 'flex', gap: 8, alignItems: 'flex-end', height: 80 }}>
            {trends.map((t, i) => {
              const maxSec = Math.max(...trends.map(x => x.duration_sec), 1);
              const h = Math.max(8, (t.duration_sec / maxSec) * 72);
              return (
                <div key={i} style={{ flex: 1, display: 'flex', flexDirection: 'column', alignItems: 'center', gap: 4 }}>
                  <div style={{ width: '100%', height: h, borderRadius: 6, background: 'linear-gradient(180deg,#7c3aed,#ec4899)' }} title={`${Math.round(t.duration_sec / 60)}m`} />
                  <span style={{ fontSize: 10, color: 'var(--text-muted)' }}>{t.date.slice(5)}</span>
                </div>
              );
            })}
          </div>
        </div>
      )}
    </div>
  );
}
