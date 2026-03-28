import { useState, useEffect, useRef } from 'react';
import { curriculum } from '../../api/index';
import type { ChapterResponse, Chapter } from '../../api/index';
import { ShelfBook, BookShelf, SUBJECT_META, DEFAULT_BOOK_META } from './TNBooksView';

const BOARDS = [
  { key: 'cbse',          label: 'CBSE NCERT'        },
  { key: 'matriculation', label: 'TN Samacheer Kalvi' },
];
const CLASSES = Array.from({ length: 12 }, (_, i) => i + 1);
const SUBJECTS_BY_BOARD: Record<string, { key: string; label: string }[]> = {
  cbse: [
    { key: '', label: 'All Subjects' }, { key: 'math', label: 'Mathematics' },
    { key: 'science', label: 'Science' }, { key: 'english', label: 'English' },
    { key: 'social', label: 'Social Science' },
  ],
  matriculation: [
    { key: '', label: 'All Subjects' }, { key: 'tamil', label: 'Tamil' },
    { key: 'english', label: 'English' }, { key: 'math', label: 'Mathematics' },
    { key: 'science', label: 'Science' }, { key: 'social', label: 'Social Science' },
  ],
};
const SUBJECT_ORDER = ['tamil', 'english', 'math', 'maths', 'science', 'evs', 'social', 'hindi'];

// ── Dark dropdown ─────────────────────────────────────────────────────────────
function DarkSelect({ value, onChange, options, style }: {
  value: string | number; onChange: (v: string) => void;
  options: { value: string | number; label: string }[]; style?: React.CSSProperties;
}) {
  const [open, setOpen] = useState(false);
  const ref = useRef<HTMLDivElement>(null);
  const selected = options.find(o => String(o.value) === String(value));
  useEffect(() => {
    const h = (e: MouseEvent) => { if (ref.current && !ref.current.contains(e.target as Node)) setOpen(false); };
    document.addEventListener('mousedown', h);
    return () => document.removeEventListener('mousedown', h);
  }, []);
  return (
    <div ref={ref} style={{ position: 'relative', ...style }}>
      <button onClick={() => setOpen(p => !p)} style={{
        width: '100%', padding: '10px 16px', borderRadius: 10, cursor: 'pointer',
        background: 'rgba(255,255,255,0.05)', border: '1px solid var(--border)',
        color: 'var(--text)', fontSize: 14, fontWeight: 600, fontFamily: 'var(--font)',
        display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8,
      }}>
        <span>{selected?.label ?? '—'}</span>
        <span style={{ fontSize: 10, opacity: 0.6, transform: open ? 'rotate(180deg)' : 'none', transition: 'transform 0.2s' }}>▼</span>
      </button>
      {open && (
        <div style={{
          position: 'absolute', top: 'calc(100% + 6px)', left: 0, right: 0, zIndex: 9999,
          background: '#1a1035', border: '1px solid var(--border)', borderRadius: 12,
          boxShadow: '0 16px 40px rgba(0,0,0,0.7)', overflow: 'hidden', maxHeight: 260, overflowY: 'auto',
        }}>
          {options.map(opt => (
            <button key={opt.value} onClick={() => { onChange(String(opt.value)); setOpen(false); }}
              style={{
                width: '100%', padding: '10px 16px', border: 'none', cursor: 'pointer', textAlign: 'left',
                background: String(opt.value) === String(value) ? 'rgba(124,58,237,0.25)' : 'transparent',
                color: String(opt.value) === String(value) ? '#a78bfa' : 'var(--text)',
                fontSize: 14, fontWeight: 600, fontFamily: 'var(--font)',
              }}
              onMouseEnter={e => { if (String(opt.value) !== String(value)) (e.currentTarget as HTMLElement).style.background = 'rgba(124,58,237,0.12)'; }}
              onMouseLeave={e => { if (String(opt.value) !== String(value)) (e.currentTarget as HTMLElement).style.background = 'transparent'; }}
            >{opt.label}</button>
          ))}
        </div>
      )}
    </div>
  );
}

// ── Chapter Detail ────────────────────────────────────────────────────────────
function ChapterDetail({ chapterId, onBack }: { chapterId: string; onBack: () => void }) {
  const [data, setData] = useState<ChapterResponse | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [answer, setAnswer] = useState('');
  const [qIndex, setQIndex] = useState(0);
  const [feedback, setFeedback] = useState<string | null>(null);

  useEffect(() => {
    setLoading(true); setError(null);
    curriculum.getChapter(chapterId)
      .then(r => setData(r.data))
      .catch((e: any) => setError(e?.response?.data?.message || 'Failed to load chapter.'))
      .finally(() => setLoading(false));
  }, [chapterId]);

  const submitAnswer = () => {
    if (!data || !answer.trim()) return;
    const q = data.questions[qIndex];
    const ok = answer.trim().toLowerCase() === q.answer.trim().toLowerCase();
    setFeedback(ok ? '✅ Correct!' : `❌ Incorrect. Answer: ${q.answer}`);
    if (ok && qIndex < data.questions.length - 1)
      setTimeout(() => { setQIndex(i => i + 1); setAnswer(''); setFeedback(null); }, 1200);
  };

  const markComplete = async () => {
    try { await curriculum.recordCompletion(chapterId, 0.8); setFeedback('🎉 Chapter complete! +50 XP'); }
    catch { setFeedback('Failed to record completion.'); }
  };

  const m = data ? (SUBJECT_META[data.chapter.subject] ?? DEFAULT_BOOK_META) : DEFAULT_BOOK_META;

  return (
    <div className="view-container">
      <button className="retry-btn" onClick={onBack}
        style={{ marginBottom: 20, background: 'rgba(124,58,237,0.2)', boxShadow: 'none' }}>
        ← Back to Library
      </button>
      {loading && <div className="view-loading"><div className="spinner" /></div>}
      {error && <div className="view-error">{error}</div>}
      {data && (<>
        <div style={{
          borderRadius: 20, padding: '28px 32px', marginBottom: 24,
          background: m.gradient, boxShadow: `0 8px 32px ${m.glow}`,
          position: 'relative', overflow: 'hidden',
        }}>
          <div style={{ position: 'absolute', top: -30, right: -30, width: 160, height: 160, borderRadius: '50%', background: 'rgba(255,255,255,0.07)' }} />
          <div style={{ position: 'absolute', bottom: -20, left: -20, width: 100, height: 100, borderRadius: '50%', background: 'rgba(255,255,255,0.05)' }} />
          <div style={{ position: 'relative', zIndex: 1 }}>
            <span style={{ fontSize: 46 }}>{m.icon}</span>
            <h2 style={{ color: '#fff', fontFamily: 'var(--font-head)', fontSize: 22, fontWeight: 800, margin: '8px 0 6px' }}>{data.chapter.title}</h2>
            <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap' }}>
              <span style={{ fontSize: 12, background: 'rgba(0,0,0,0.28)', color: '#fff', padding: '4px 12px', borderRadius: 20, fontWeight: 700 }}>{m.label}</span>
              <span style={{ fontSize: 12, background: 'rgba(0,0,0,0.28)', color: '#fff', padding: '4px 12px', borderRadius: 20, fontWeight: 700 }}>Chapter {data.chapter.order_index}</span>
              <span style={{ fontSize: 12, background: 'rgba(0,0,0,0.28)', color: '#fff', padding: '4px 12px', borderRadius: 20, fontWeight: 700 }}>Class {data.chapter.class}</span>
            </div>
          </div>
        </div>

        <div className="card-box one-col">
          <div className="card-box-title">📖 Lesson Content</div>
          <p style={{ color: 'var(--text-muted)', lineHeight: 1.9, fontSize: 15, whiteSpace: 'pre-line' }}>
            {data.chapter.content || 'Content loading…'}
          </p>
        </div>

        {data.ai_explanation && data.ai_explanation !== data.chapter.content && (
          <div className="card-box one-col" style={{ background: 'rgba(124,58,237,0.08)', borderColor: 'rgba(124,58,237,0.3)' }}>
            <div className="card-box-title">🧠 AI Explanation</div>
            <p style={{ color: '#e2e8f0', lineHeight: 1.9, fontSize: 15 }}>{data.ai_explanation}</p>
          </div>
        )}

        {data.questions?.length > 0 ? (
          <div className="card-box one-col">
            <div className="card-box-title">❓ Practice ({qIndex + 1} / {data.questions.length})</div>
            <div className="question-card" style={{ marginBottom: 16 }}>
              <div className="question-label">Q{qIndex + 1}. {data.questions[qIndex].body}</div>
              {(() => {
                const q = data.questions[qIndex];
                let opts: string[] = [];
                try { opts = JSON.parse(q.options || '[]'); } catch { /**/ }
                if (opts.length > 0) return (
                  <div style={{ display: 'flex', flexDirection: 'column', gap: 10, marginTop: 14 }}>
                    {opts.map((opt, i) => (
                      <label key={i} style={{
                        display: 'flex', alignItems: 'center', gap: 12, padding: '10px 14px',
                        borderRadius: 10, cursor: 'pointer',
                        background: answer === opt ? 'rgba(124,58,237,0.2)' : 'rgba(255,255,255,0.04)',
                        border: `1px solid ${answer === opt ? 'rgba(124,58,237,0.5)' : 'var(--border)'}`,
                      }}>
                        <input type="radio" name={`q-${qIndex}`} value={opt} checked={answer === opt}
                          onChange={() => setAnswer(opt)} style={{ accentColor: '#7c3aed' }} />
                        <span style={{ color: 'var(--text)', fontSize: 14 }}>{opt}</span>
                      </label>
                    ))}
                  </div>
                );
                return (
                  <input className="question-input" value={answer}
                    onChange={e => setAnswer(e.target.value)} placeholder="Your answer…"
                    onKeyDown={e => e.key === 'Enter' && submitAnswer()} />
                );
              })()}
            </div>
            {feedback && (
              <p style={{ color: feedback.startsWith('✅') || feedback.startsWith('🎉') ? '#34d399' : '#f87171', fontWeight: 600, marginBottom: 12 }}>
                {feedback}
              </p>
            )}
            <div style={{ display: 'flex', gap: 12 }}>
              <button className="btn-primary" onClick={submitAnswer} disabled={!answer}>Submit Answer</button>
              <button className="retry-btn" onClick={markComplete} style={{ background: 'rgba(16,185,129,0.2)', boxShadow: 'none' }}>✅ Mark Complete</button>
            </div>
          </div>
        ) : (
          <div className="card-box one-col">
            <p style={{ color: 'var(--text-muted)', marginBottom: 16 }}>No practice questions yet.</p>
            <button className="retry-btn" onClick={markComplete} style={{ background: 'rgba(16,185,129,0.2)', boxShadow: 'none' }}>✅ Mark Complete</button>
            {feedback && <p style={{ color: '#34d399', fontWeight: 600, marginTop: 12 }}>{feedback}</p>}
          </div>
        )}
      </>)}
    </div>
  );
}

// ── Main Library View ─────────────────────────────────────────────────────────
export default function CurriculumView() {
  const [chapters, setChapters] = useState<Chapter[]>([]);
  const [loadingList, setLoadingList] = useState(true);
  const [filters, setFilters] = useState({ board: 'cbse', class: 8, subject: '' });
  const [selected, setSelected] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    setLoadingList(true); setError(null);
    curriculum.listChapters(filters.board, filters.class, filters.subject || undefined)
      .then(r => setChapters(r.data.chapters ?? []))
      .catch(() => setError('Failed to load chapters.'))
      .finally(() => setLoadingList(false));
  }, [filters.board, filters.class, filters.subject]);

  if (selected) return <ChapterDetail chapterId={selected} onBack={() => setSelected(null)} />;

  // Group by subject in display order
  const grouped: Record<string, Chapter[]> = {};
  for (const ch of chapters) {
    if (!grouped[ch.subject]) grouped[ch.subject] = [];
    grouped[ch.subject].push(ch);
  }
  const subjectKeys = SUBJECT_ORDER.filter(s => grouped[s]);
  for (const s of Object.keys(grouped)) { if (!subjectKeys.includes(s)) subjectKeys.push(s); }

  return (
    <div className="view-container">
      <div className="view-header">
        <h2>📚 Curriculum Library</h2>
        <p>{filters.board === 'matriculation' ? 'TN Samacheer Kalvi' : 'CBSE NCERT'} — Class {filters.class}</p>
      </div>

      {/* Filters */}
      <div style={{ display: 'flex', gap: 12, marginBottom: 36, flexWrap: 'wrap', alignItems: 'center' }}>
        {BOARDS.map(b => (
          <button key={b.key} onClick={() => setFilters(p => ({ ...p, board: b.key, subject: '' }))}
            style={{
              padding: '10px 20px', borderRadius: 50, fontWeight: 700, fontSize: 14,
              cursor: 'pointer', transition: 'all 0.2s',
              border: `2px solid ${filters.board === b.key ? '#7c3aed' : 'var(--border)'}`,
              background: filters.board === b.key ? 'rgba(124,58,237,0.2)' : 'transparent',
              color: filters.board === b.key ? '#a78bfa' : 'var(--text-muted)',
            }}>{b.label}</button>
        ))}
        <DarkSelect
          value={filters.class}
          onChange={v => setFilters(p => ({ ...p, class: Number(v) }))}
          options={CLASSES.map(c => ({ value: c, label: `Class ${c}` }))}
          style={{ width: 130 }}
        />
        <DarkSelect
          value={filters.subject}
          onChange={v => setFilters(p => ({ ...p, subject: v }))}
          options={(SUBJECTS_BY_BOARD[filters.board] || []).map(s => ({ value: s.key, label: s.label }))}
          style={{ minWidth: 170 }}
        />
      </div>

      {error && <div className="view-error" style={{ marginBottom: 20 }}>{error}</div>}

      {loadingList ? (
        <div className="view-loading"><div className="spinner" /></div>
      ) : chapters.length === 0 ? (
        <div className="card-box one-col" style={{ textAlign: 'center', padding: 48 }}>
          <div style={{ fontSize: 56, marginBottom: 16 }}>📭</div>
          <p style={{ color: 'var(--text-muted)', fontSize: 16 }}>No chapters found. Try different filters.</p>
        </div>
      ) : (
        subjectKeys.map(subj => {
          const meta = SUBJECT_META[subj] ?? DEFAULT_BOOK_META;
          const chs = grouped[subj];
          return (
            <BookShelf
              key={subj}
              label={`${meta.label} — ${chs.length} chapter${chs.length > 1 ? 's' : ''}`}
              icon={meta.icon}
              accent={meta.accent}
              glow={meta.glow}
            >
              {chs.map((ch, idx) => (
                <ShelfBook
                  key={ch.id}
                  title={ch.title.replace(/^Class \d+[^:]*:\s*/, '')}
                  subject={ch.subject}
                  subtitle={`Ch.${ch.order_index}`}
                  height={205 + (idx % 5) * 10}
                  onClick={() => setSelected(ch.id)}
                />
              ))}
            </BookShelf>
          );
        })
      )}
    </div>
  );
}
