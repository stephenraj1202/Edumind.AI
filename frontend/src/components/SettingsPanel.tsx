import { useTheme } from '../hooks/useTheme';
import { useAuth } from '../hooks/useAuth';

interface Props {
  onClose: () => void;
}

export default function SettingsPanel({ onClose }: Props) {
  const { theme, toggle } = useTheme();
  const { logout } = useAuth();
  const isDark = theme === 'dark';

  return (
    <div style={{
      position: 'fixed', inset: 0, zIndex: 200,
      background: 'rgba(0,0,0,0.5)', backdropFilter: 'blur(6px)',
      display: 'flex', alignItems: 'center', justifyContent: 'center',
    }} onClick={onClose}>
      <div style={{
        background: 'var(--surface)', border: '1px solid var(--border)',
        borderRadius: 24, padding: '32px 36px', width: 380, maxWidth: '90vw',
        boxShadow: 'var(--shadow)',
      }} onClick={e => e.stopPropagation()}>

        {/* Header */}
        <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 28 }}>
          <div style={{ fontFamily: 'var(--font-head)', fontSize: 20, fontWeight: 800, color: 'var(--text)' }}>
            ⚙️ Settings
          </div>
          <button onClick={onClose} style={{ background: 'none', border: 'none', cursor: 'pointer', color: 'var(--text-muted)', fontSize: 22, lineHeight: 1 }}>×</button>
        </div>

        {/* Theme toggle */}
        <div style={{ marginBottom: 20 }}>
          <div style={{ fontSize: 12, fontWeight: 700, letterSpacing: 1, textTransform: 'uppercase', color: 'var(--text-muted)', marginBottom: 12 }}>Appearance</div>
          <div style={{ display: 'flex', gap: 10 }}>
            <button onClick={() => !isDark || toggle()}
              style={{
                flex: 1, padding: '12px 0', borderRadius: 12, cursor: 'pointer', fontWeight: 700, fontSize: 14,
                border: `2px solid ${!isDark ? 'var(--purple)' : 'var(--border)'}`,
                background: !isDark ? 'rgba(124,58,237,0.15)' : 'transparent',
                color: !isDark ? 'var(--purple-light)' : 'var(--text-muted)',
                transition: 'all 0.2s',
              }}>
              ☀️ Light
            </button>
            <button onClick={() => isDark || toggle()}
              style={{
                flex: 1, padding: '12px 0', borderRadius: 12, cursor: 'pointer', fontWeight: 700, fontSize: 14,
                border: `2px solid ${isDark ? 'var(--purple)' : 'var(--border)'}`,
                background: isDark ? 'rgba(124,58,237,0.15)' : 'transparent',
                color: isDark ? 'var(--purple-light)' : 'var(--text-muted)',
                transition: 'all 0.2s',
              }}>
              🌙 Dark
            </button>
          </div>
        </div>

        {/* About */}
        <div style={{ marginBottom: 20 }}>
          <div style={{ fontSize: 12, fontWeight: 700, letterSpacing: 1, textTransform: 'uppercase', color: 'var(--text-muted)', marginBottom: 12 }}>About</div>
          <div style={{ padding: '14px 16px', borderRadius: 12, background: 'rgba(124,58,237,0.08)', border: '1px solid var(--border)' }}>
            <div style={{ fontWeight: 700, color: 'var(--text)', fontSize: 15, marginBottom: 4 }}>🎓 EduMind AI</div>
            <div style={{ color: 'var(--text-muted)', fontSize: 13, lineHeight: 1.6 }}>
              AI-powered education platform for CBSE & Matriculation students.<br />
              Version 1.0.0
            </div>
          </div>
        </div>

        {/* Links */}
        <div style={{ marginBottom: 24 }}>
          <div style={{ fontSize: 12, fontWeight: 700, letterSpacing: 1, textTransform: 'uppercase', color: 'var(--text-muted)', marginBottom: 12 }}>Quick Links</div>
          <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
            {[
              { icon: '📚', label: 'Curriculum Guide', desc: 'CBSE & Matriculation Class 1–12' },
              { icon: '🎯', label: 'Mock Test Tips', desc: 'How to ace your practice tests' },
              { icon: '🧠', label: 'AI Tutor Guide', desc: 'Get the most from your AI tutor' },
            ].map(item => (
              <div key={item.label} style={{ display: 'flex', alignItems: 'center', gap: 12, padding: '10px 14px', borderRadius: 10, background: 'rgba(255,255,255,0.04)', border: '1px solid var(--border)' }}>
                <span style={{ fontSize: 20 }}>{item.icon}</span>
                <div>
                  <div style={{ color: 'var(--text)', fontWeight: 600, fontSize: 13 }}>{item.label}</div>
                  <div style={{ color: 'var(--text-muted)', fontSize: 12 }}>{item.desc}</div>
                </div>
              </div>
            ))}
          </div>
        </div>

        {/* Logout */}
        <button onClick={() => { logout(); onClose(); }}
          style={{
            width: '100%', padding: '12px', borderRadius: 12, cursor: 'pointer',
            background: 'rgba(239,68,68,0.1)', border: '1px solid rgba(239,68,68,0.3)',
            color: '#f87171', fontWeight: 700, fontSize: 14, fontFamily: 'var(--font)',
            transition: 'all 0.2s',
          }}
          onMouseEnter={e => (e.currentTarget.style.background = 'rgba(239,68,68,0.2)')}
          onMouseLeave={e => (e.currentTarget.style.background = 'rgba(239,68,68,0.1)')}>
          ⏻ Sign Out
        </button>
      </div>
    </div>
  );
}
