import { useEffect, useState } from 'react';
import { gamification } from '../../api/index';
import type { LeaderboardEntry } from '../../api/index';

export default function LeaderboardView() {
  const [entries, setEntries] = useState<LeaderboardEntry[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    gamification.getLeaderboard(20)
      .then(r => setEntries(r.data.leaderboard))
      .catch(() => setError('Failed to load leaderboard.'))
      .finally(() => setLoading(false));
  }, []);

  if (loading) return <div className="view-loading"><div className="spinner" /></div>;
  if (error) return <div className="view-error">{error}</div>;

  return (
    <div className="view-container">
      <div className="view-header">
        <h2>🏆 Leaderboard</h2>
        <p>Top learners this week</p>
      </div>
      <div className="card-box one-col">
        {entries.length === 0 ? (
          <p style={{ color: 'var(--text-muted)' }}>No entries yet. Start studying to appear here!</p>
        ) : (
          <div className="leaderboard-list">
            {entries.map((e) => (
              <div key={e.user_id} className={`leaderboard-row ${e.rank <= 3 ? 'top-rank' : ''}`}>
                <div className="lb-rank">
                  {e.rank === 1 ? '🥇' : e.rank === 2 ? '🥈' : e.rank === 3 ? '🥉' : `#${e.rank}`}
                </div>
                <div className="lb-avatar">{e.name?.[0]?.toUpperCase() ?? '?'}</div>
                <div className="lb-name">{e.name}</div>
                <div className="lb-xp">⭐ {e.total_xp.toLocaleString()} XP</div>
              </div>
            ))}
          </div>
        )}
      </div>
    </div>
  );
}
