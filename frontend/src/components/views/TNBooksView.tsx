import { useState, useEffect } from 'react';
import { Worker, Viewer } from '@react-pdf-viewer/core';
import { defaultLayoutPlugin } from '@react-pdf-viewer/default-layout';
import '@react-pdf-viewer/core/lib/styles/index.css';
import '@react-pdf-viewer/default-layout/lib/styles/index.css';
import { tnbooks, type BookEntry } from '../../api/index';

// ── Shared metadata (exported for CurriculumView) ─────────────────────────────
export const SUBJECT_META: Record<string, {
  icon: string; label: string; gradient: string; spine: string; accent: string; glow: string;
}> = {
  tamil:   { icon: '🔤', label: 'Tamil',       gradient: 'linear-gradient(160deg,#831843,#db2777,#fbcfe8)', spine: '#831843', accent: '#f472b6', glow: 'rgba(219,39,119,0.55)' },
  english: { icon: '📖', label: 'English',     gradient: 'linear-gradient(160deg,#7c2d12,#ea580c,#fed7aa)', spine: '#7c2d12', accent: '#fb923c', glow: 'rgba(234,88,12,0.55)'  },
  maths:   { icon: '🔢', label: 'Maths',       gradient: 'linear-gradient(160deg,#1e3a8a,#3b82f6,#93c5fd)', spine: '#1e3a8a', accent: '#60a5fa', glow: 'rgba(59,130,246,0.55)' },
  math:    { icon: '🔢', label: 'Mathematics', gradient: 'linear-gradient(160deg,#1e3a8a,#3b82f6,#93c5fd)', spine: '#1e3a8a', accent: '#60a5fa', glow: 'rgba(59,130,246,0.55)' },
  science: { icon: '🔬', label: 'Science',     gradient: 'linear-gradient(160deg,#14532d,#16a34a,#86efac)', spine: '#14532d', accent: '#34d399', glow: 'rgba(22,163,74,0.55)'  },
  evs:     { icon: '🌿', label: 'EVS',         gradient: 'linear-gradient(160deg,#064e3b,#0d9488,#99f6e4)', spine: '#064e3b', accent: '#2dd4bf', glow: 'rgba(13,148,136,0.55)' },
  social:  { icon: '🌍', label: 'Social Science', gradient: 'linear-gradient(160deg,#4a1d96,#7c3aed,#c4b5fd)', spine: '#4a1d96', accent: '#a78bfa', glow: 'rgba(124,58,237,0.55)' },
  hindi:   { icon: '🅗',  label: 'Hindi',       gradient: 'linear-gradient(160deg,#78350f,#d97706,#fde68a)', spine: '#78350f', accent: '#fbbf24', glow: 'rgba(217,119,6,0.55)'  },
};
export const DEFAULT_BOOK_META = {
  icon: '📚', label: 'Book',
  gradient: 'linear-gradient(160deg,#1e1b4b,#4338ca,#a5b4fc)',
  spine: '#1e1b4b', accent: '#818cf8', glow: 'rgba(99,102,241,0.55)',
};

const TERM_LABELS: Record<string, string> = {
  termI: 'Term I', termII: 'Term II', termIII: 'Term III', termAll: 'Full Year',
};
const TERM_COLORS: Record<string, string> = {
  termI: '#34d399', termII: '#60a5fa', termIII: '#f472b6', termAll: '#fbbf24',
};

// Subject display order on each shelf
const SUBJECT_ORDER = ['tamil', 'english', 'maths', 'math', 'science', 'evs', 'social', 'hindi'];

// ── Upright Book on Shelf ─────────────────────────────────────────────────────
export function ShelfBook({
  title, subject, subtitle, subtitleColor, height = 220, onClick,
}: {
  title: string; subject: string; subtitle?: string;
  subtitleColor?: string; height?: number; onClick: () => void;
}) {
  const meta = SUBJECT_META[subject] ?? DEFAULT_BOOK_META;
  const w = Math.round(height * 0.46);

  return (
    <div
      onClick={onClick}
      title={title}
      style={{
        cursor: 'pointer', display: 'flex', flexDirection: 'column',
        alignItems: 'center', width: w, flexShrink: 0,
        position: 'relative', transition: 'transform 0.22s ease',
      }}
      onMouseEnter={e => { (e.currentTarget as HTMLElement).style.transform = 'translateY(-20px) rotate(-1.5deg)'; }}
      onMouseLeave={e => { (e.currentTarget as HTMLElement).style.transform = 'none'; }}
    >
      {/* Pages — right edge */}
      <div style={{ position: 'absolute', right: -5, top: 3, width: 9, height: height - 6, zIndex: 0, overflow: 'hidden', borderRadius: '0 2px 2px 0' }}>
        {[...Array(20)].map((_, i) => (
          <div key={i} style={{ position: 'absolute', left: i * 0.38, top: 0, width: '100%', height: '100%', background: i % 2 === 0 ? '#f0ebe0' : '#e5dfd0' }} />
        ))}
        <div style={{ position: 'absolute', inset: 0, background: 'linear-gradient(90deg,rgba(0,0,0,0.28),transparent 55%,rgba(0,0,0,0.12))' }} />
      </div>

      {/* Pages — bottom edge */}
      <div style={{ position: 'absolute', bottom: 8, left: 12, right: 3, height: 9, zIndex: 0 }}>
        {[...Array(12)].map((_, i) => (
          <div key={i} style={{ position: 'absolute', top: i * 0.55, left: 0, right: 0, height: '100%', background: i % 2 === 0 ? '#f0ebe0' : '#e5dfd0' }} />
        ))}
        <div style={{ position: 'absolute', inset: 0, background: 'linear-gradient(180deg,rgba(0,0,0,0.04),rgba(0,0,0,0.38))' }} />
      </div>

      {/* Book cover */}
      <div style={{
        width: '100%', height, display: 'flex',
        borderRadius: '2px 5px 5px 2px',
        boxShadow: `4px 6px 20px rgba(0,0,0,0.75), -1px 0 4px rgba(0,0,0,0.45), 0 0 0 1px rgba(255,255,255,0.05)`,
        overflow: 'hidden', position: 'relative', zIndex: 1,
      }}>
        {/* Spine */}
        <div style={{
          width: 17, flexShrink: 0,
          background: `linear-gradient(180deg,${meta.spine} 0%,rgba(0,0,0,0.65) 100%)`,
          borderRight: '1px solid rgba(255,255,255,0.13)',
          display: 'flex', alignItems: 'center', justifyContent: 'center',
        }}>
          <span style={{
            writingMode: 'vertical-rl', transform: 'rotate(180deg)',
            fontSize: 7, fontWeight: 900, color: 'rgba(255,255,255,0.88)',
            letterSpacing: 2.5, textTransform: 'uppercase',
            overflow: 'hidden', maxHeight: '86%', textOverflow: 'ellipsis', whiteSpace: 'nowrap',
          }}>{meta.label}</span>
        </div>

        {/* Front cover */}
        <div style={{
          flex: 1, background: meta.gradient, position: 'relative',
          display: 'flex', flexDirection: 'column', padding: '10px 8px',
          justifyContent: 'space-between', overflow: 'hidden',
        }}>
          <div style={{ position: 'absolute', inset: 0, backgroundImage: 'repeating-linear-gradient(0deg,transparent,transparent 3px,rgba(255,255,255,0.022) 3px,rgba(255,255,255,0.022) 4px)', pointerEvents: 'none' }} />
          <div style={{ position: 'absolute', top: 0, left: 0, width: '28%', height: '100%', background: 'linear-gradient(90deg,rgba(255,255,255,0.16),transparent)', pointerEvents: 'none' }} />
          <div style={{ position: 'absolute', top: 0, right: 0, width: 0, height: 0, borderStyle: 'solid', borderWidth: '0 13px 13px 0', borderColor: 'transparent rgba(0,0,0,0.38) transparent transparent', zIndex: 2 }} />

          <div style={{ position: 'relative', zIndex: 1 }}>
            <div style={{ fontSize: 22, marginBottom: 5 }}>{meta.icon}</div>
            {subtitle && (
              <div style={{
                fontSize: 8, fontWeight: 900, letterSpacing: 1,
                color: subtitleColor ?? 'rgba(255,255,255,0.95)',
                background: 'rgba(0,0,0,0.32)', padding: '2px 5px',
                borderRadius: 3, display: 'inline-block', marginBottom: 3,
              }}>{subtitle}</div>
            )}
          </div>
          <div style={{ position: 'relative', zIndex: 1 }}>
            <div style={{ fontSize: 8, fontWeight: 700, color: 'rgba(255,255,255,0.6)', textTransform: 'uppercase', letterSpacing: 1, marginBottom: 3 }}>{meta.label}</div>
            <div style={{ fontSize: 9, fontWeight: 800, color: '#fff', lineHeight: 1.35, display: '-webkit-box', WebkitLineClamp: 4, WebkitBoxOrient: 'vertical', overflow: 'hidden', textShadow: '0 1px 4px rgba(0,0,0,0.65)' }}>{title}</div>
          </div>
        </div>
      </div>

      {/* Floor shadow */}
      <div style={{ width: '62%', height: 5, background: 'radial-gradient(ellipse,rgba(0,0,0,0.6) 0%,transparent 70%)', borderRadius: '50%', marginTop: 2, zIndex: 1 }} />
    </div>
  );
}

// ── Wooden Shelf Rack ─────────────────────────────────────────────────────────
export function BookShelf({ label, icon, accent, children }: {
  label: string; icon: string; accent: string; glow?: string; children: React.ReactNode;
}) {
  return (
    <div style={{ marginBottom: 56 }}>
      {/* Shelf label row */}
      <div style={{ display: 'flex', alignItems: 'center', gap: 12, marginBottom: 22 }}>
        <div style={{
          width: 44, height: 44, borderRadius: 14,
          background: `linear-gradient(135deg,${accent}55,${accent}22)`,
          border: `1px solid ${accent}44`,
          display: 'flex', alignItems: 'center', justifyContent: 'center', fontSize: 22,
          boxShadow: `0 4px 16px ${accent}33`,
        }}>{icon}</div>
        <div style={{ color: '#fff', fontWeight: 800, fontSize: 18 }}>{label}</div>
        <div style={{ flex: 1, height: 2, background: `linear-gradient(90deg,${accent}55,transparent)`, marginLeft: 6, borderRadius: 2 }} />
      </div>

      {/* Books area */}
      <div style={{
        background: 'rgba(255,255,255,0.012)',
        borderRadius: '16px 16px 0 0',
        padding: '30px 26px 4px',
        border: '1px solid rgba(255,255,255,0.055)',
        borderBottom: 'none',
        minHeight: 90,
      }}>
        <div style={{ display: 'flex', flexWrap: 'wrap', gap: 16, alignItems: 'flex-end' }}>
          {children}
        </div>
      </div>

      {/* Wooden shelf plank */}
      <div style={{
        height: 22,
        background: 'linear-gradient(180deg,#b8894a 0%,#8a6020 30%,#5c3d10 100%)',
        borderRadius: '0 0 10px 10px',
        boxShadow: '0 10px 28px rgba(0,0,0,0.7), inset 0 1px 0 rgba(255,255,255,0.22), inset 0 -2px 0 rgba(0,0,0,0.45)',
        border: '1px solid rgba(255,255,255,0.07)', borderTop: 'none',
      }}>
        <div style={{ height: '100%', backgroundImage: 'repeating-linear-gradient(90deg,transparent,transparent 42px,rgba(0,0,0,0.06) 42px,rgba(0,0,0,0.06) 43px)', borderRadius: '0 0 10px 10px' }} />
      </div>
    </div>
  );
}

// ── PDF Viewer Modal ──────────────────────────────────────────────────────────
function PDFModal({ book, onClose }: { book: BookEntry; onClose: () => void }) {
  const layoutPlugin = defaultLayoutPlugin();
  const meta = SUBJECT_META[book.subject] ?? DEFAULT_BOOK_META;
  const termLabel = TERM_LABELS[book.term] ?? book.term;
  const mediumLabel = book.medium === 'EM' ? 'English Medium' : 'Tamil Medium';
  const title = `Std ${book.std} · ${meta.label} · ${termLabel} · ${mediumLabel}`;
  const pdfUrl = `${window.location.origin}${book.url}`;

  return (
    <div style={{ position: 'fixed', inset: 0, zIndex: 9999, background: 'rgba(0,0,0,0.97)', display: 'flex', flexDirection: 'column' }}>
      {/* Header */}
      <div style={{
        display: 'flex', alignItems: 'center', gap: 12,
        padding: '10px 18px', background: '#0c0818',
        borderBottom: '1px solid rgba(255,255,255,0.1)', flexShrink: 0,
      }}>
        <button onClick={onClose} style={{
          background: 'rgba(239,68,68,0.18)', border: '1px solid rgba(239,68,68,0.45)',
          color: '#f87171', borderRadius: 8, padding: '6px 16px',
          cursor: 'pointer', fontWeight: 700, fontSize: 13,
        }}>✕ Close</button>
        <span style={{ fontSize: 20 }}>{meta.icon}</span>
        <span style={{ color: '#fff', fontWeight: 700, fontSize: 14, flex: 1, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>{title}</span>
        <span style={{ fontSize: 12, fontWeight: 700, color: TERM_COLORS[book.term] ?? '#a78bfa', background: 'rgba(255,255,255,0.07)', padding: '4px 10px', borderRadius: 6 }}>{termLabel}</span>
        <a href={pdfUrl} download style={{
          background: 'rgba(124,58,237,0.2)', border: '1px solid rgba(124,58,237,0.4)',
          color: '#a78bfa', borderRadius: 8, padding: '6px 16px',
          fontWeight: 700, fontSize: 13, textDecoration: 'none',
        }}>⬇ Download</a>
      </div>

      {/* PDF Viewer */}
      <div style={{ flex: 1, overflow: 'hidden' }}>
        <Worker workerUrl="/pdf.worker.min.js">
          <Viewer fileUrl={pdfUrl} plugins={[layoutPlugin]} defaultScale={1.2} theme="dark" />
        </Worker>
      </div>
    </div>
  );
}

// ── Main Component ────────────────────────────────────────────────────────────
export default function TNBooksView() {
  const [books, setBooks] = useState<BookEntry[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [selectedStd, setSelectedStd] = useState('1');
  const [selectedMedium, setSelectedMedium] = useState<'EM' | 'TM'>('EM');
  const [openBook, setOpenBook] = useState<BookEntry | null>(null);

  useEffect(() => {
    setLoading(true); setError(null);
    tnbooks.list({ std: selectedStd, medium: selectedMedium })
      .then(r => setBooks(r.data.books ?? []))
      .catch(() => setError('Failed to load books. Make sure the server is running.'))
      .finally(() => setLoading(false));
  }, [selectedStd, selectedMedium]);

  // Group by subject → each subject gets one shelf, books on it are the terms
  const bySubject: Record<string, BookEntry[]> = {};
  for (const b of books) {
    if (!bySubject[b.subject]) bySubject[b.subject] = [];
    bySubject[b.subject].push(b);
  }
  // Sort subjects in display order
  const subjectKeys = SUBJECT_ORDER.filter(s => bySubject[s]);
  // Add any unknown subjects at the end
  for (const s of Object.keys(bySubject)) {
    if (!subjectKeys.includes(s)) subjectKeys.push(s);
  }

  return (
    <div className="view-container">
      {openBook && <PDFModal book={openBook} onClose={() => setOpenBook(null)} />}

      <div className="view-header">
        <h2>📚 TN Samacheer Kalvi Books</h2>
        <p>Standards 1–12 · Tamil Nadu Textbooks · All Terms</p>
      </div>

      {/* Filters */}
      <div style={{ display: 'flex', gap: 10, marginBottom: 36, flexWrap: 'wrap', alignItems: 'center' }}>
        {/* Std buttons */}
        <div style={{ display: 'flex', gap: 7, flexWrap: 'wrap' }}>
          {['1','2','3','4','5','6','7','8','9','10','11','12'].map(s => (
            <button key={s} onClick={() => setSelectedStd(s)} style={{
              padding: '7px 15px', borderRadius: 50, fontWeight: 700, fontSize: 13,
              cursor: 'pointer', transition: 'all 0.18s',
              border: `2px solid ${selectedStd === s ? '#7c3aed' : 'var(--border)'}`,
              background: selectedStd === s ? 'rgba(124,58,237,0.22)' : 'transparent',
              color: selectedStd === s ? '#a78bfa' : 'var(--text-muted)',
            }}>Std {s}</button>
          ))}
        </div>
        <div style={{ width: 1, height: 30, background: 'var(--border)', margin: '0 4px' }} />
        {/* Medium buttons */}
        {(['EM', 'TM'] as const).map(m => (
          <button key={m} onClick={() => setSelectedMedium(m)} style={{
            padding: '7px 18px', borderRadius: 50, fontWeight: 700, fontSize: 13,
            cursor: 'pointer', transition: 'all 0.18s',
            border: `2px solid ${selectedMedium === m ? '#db2777' : 'var(--border)'}`,
            background: selectedMedium === m ? 'rgba(219,39,119,0.18)' : 'transparent',
            color: selectedMedium === m ? '#f9a8d4' : 'var(--text-muted)',
          }}>{m === 'EM' ? '🇬🇧 English Medium' : '🔤 Tamil Medium'}</button>
        ))}
      </div>

      {error && <div className="view-error" style={{ marginBottom: 20 }}>{error}</div>}

      {loading ? (
        <div className="view-loading"><div className="spinner" /></div>
      ) : books.length === 0 ? (
        <div className="card-box one-col" style={{ textAlign: 'center', padding: 48 }}>
          <div style={{ fontSize: 56, marginBottom: 16 }}>📭</div>
          <p style={{ color: 'var(--text-muted)' }}>No books found for this selection.</p>
        </div>
      ) : (
        subjectKeys.map(subj => {
          const meta = SUBJECT_META[subj] ?? DEFAULT_BOOK_META;
          const subjectBooks = bySubject[subj];
          return (
            <BookShelf
              key={subj}
              label={`${meta.label} — ${subjectBooks.length} book${subjectBooks.length > 1 ? 's' : ''}`}
              icon={meta.icon}
              accent={meta.accent}
              glow={meta.glow}
            >
              {subjectBooks.map(b => {
                const termLabel = TERM_LABELS[b.term] ?? b.term;
                const termColor = TERM_COLORS[b.term] ?? '#fff';
                // Vary height slightly per term for visual depth
                const termHeights: Record<string, number> = { termI: 215, termII: 230, termIII: 220, termAll: 225 };
                const h = termHeights[b.term] ?? 220;
                return (
                  <ShelfBook
                    key={b.url}
                    title={`Std ${b.std} · ${meta.label}`}
                    subject={subj}
                    subtitle={termLabel}
                    subtitleColor={termColor}
                    height={h}
                    onClick={() => setOpenBook(b)}
                  />
                );
              })}
            </BookShelf>
          );
        })
      )}
    </div>
  );
}
