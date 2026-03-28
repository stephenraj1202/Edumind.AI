import { useEffect, useState } from 'react';
import { bookmarks } from '../../api/index';
import type { Note, Bookmark } from '../../api/index';

export default function BookmarksView() {
  const [notes, setNotes] = useState<Note[]>([]);
  const [bmarks, setBmarks] = useState<Bookmark[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [newNote, setNewNote] = useState({ chapter_id: '', body: '', tags: '' });
  const [saving, setSaving] = useState(false);

  const load = () => {
    bookmarks.getRevisionSheet('general')
      .then(r => { setNotes(r.data.notes); setBmarks(r.data.bookmarks); })
      .catch(() => setError('Failed to load bookmarks.'))
      .finally(() => setLoading(false));
  };

  useEffect(() => { load(); }, []);

  const handleAddNote = async () => {
    if (!newNote.body.trim()) return;
    setSaving(true);
    try {
      const tags = newNote.tags.split(',').map(t => t.trim()).filter(Boolean);
      await bookmarks.createNote(newNote.chapter_id || 'general', newNote.body, tags);
      setNewNote({ chapter_id: '', body: '', tags: '' });
      load();
    } catch {
      setError('Failed to save note.');
    } finally {
      setSaving(false);
    }
  };

  const handleDelete = async (id: number) => {
    try {
      await bookmarks.deleteNote(id);
      setNotes(prev => prev.filter(n => n.id !== id));
    } catch {
      setError('Failed to delete note.');
    }
  };

  if (loading) return <div className="view-loading"><div className="spinner" /></div>;

  return (
    <div className="view-container">
      <div className="view-header">
        <h2>🔖 Bookmarks & Notes</h2>
        <p>Your saved content and study notes</p>
      </div>

      {error && <div className="view-error" style={{ marginBottom: 16 }}>{error}</div>}

      {/* Add Note */}
      <div className="card-box one-col">
        <div className="card-box-title">✏️ Add Note</div>
        <textarea
          className="note-textarea"
          placeholder="Write your note..."
          value={newNote.body}
          onChange={e => setNewNote(p => ({ ...p, body: e.target.value }))}
          rows={3}
        />
        <div style={{ display: 'flex', gap: 12, marginTop: 12 }}>
          <input className="question-input" placeholder="Chapter ID (optional)" value={newNote.chapter_id}
            onChange={e => setNewNote(p => ({ ...p, chapter_id: e.target.value }))} style={{ flex: 1 }} />
          <input className="question-input" placeholder="Tags (comma separated)" value={newNote.tags}
            onChange={e => setNewNote(p => ({ ...p, tags: e.target.value }))} style={{ flex: 1 }} />
        </div>
        <button className="btn-primary" onClick={handleAddNote} disabled={saving} style={{ marginTop: 12 }}>
          {saving ? '⏳ Saving...' : '💾 Save Note'}
        </button>
      </div>

      {/* Notes */}
      <div className="card-box one-col">
        <div className="card-box-title">📝 My Notes ({notes.length})</div>
        {notes.length === 0 ? (
          <p style={{ color: 'var(--text-muted)' }}>No notes yet. Add one above!</p>
        ) : (
          <div style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
            {notes.map(n => (
              <div key={n.id} className="note-card">
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start' }}>
                  <p style={{ color: '#fff', fontSize: 14, lineHeight: 1.6, flex: 1 }}>{n.body}</p>
                  <button onClick={() => handleDelete(n.id)} className="note-delete-btn" title="Delete">🗑️</button>
                </div>
                {n.tags?.length > 0 && (
                  <div style={{ display: 'flex', gap: 6, flexWrap: 'wrap', marginTop: 8 }}>
                    {n.tags.map(tag => (
                      <span key={tag} style={{ padding: '2px 10px', borderRadius: 20, background: 'rgba(124,58,237,0.2)', color: '#a78bfa', fontSize: 12 }}>{tag}</span>
                    ))}
                  </div>
                )}
                <div style={{ fontSize: 11, color: 'var(--text-muted)', marginTop: 6 }}>
                  {n.chapter_id} · {new Date(n.created_at).toLocaleDateString()}
                </div>
              </div>
            ))}
          </div>
        )}
      </div>

      {/* Bookmarks */}
      {bmarks.length > 0 && (
        <div className="card-box one-col">
          <div className="card-box-title">🔖 Saved Bookmarks ({bmarks.length})</div>
          <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
            {bmarks.map(b => (
              <div key={b.id} className="note-card">
                <span style={{ color: '#a78bfa', fontWeight: 600, fontSize: 13 }}>{b.content_type}</span>
                <span style={{ color: 'var(--text-muted)', fontSize: 13, marginLeft: 8 }}>#{b.content_id}</span>
              </div>
            ))}
          </div>
        </div>
      )}
    </div>
  );
}
