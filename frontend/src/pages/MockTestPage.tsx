import { useState } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import { apiClient } from '../api/client';
import { useTestGuard } from '../hooks/useTestGuard';
import '../App.css';

interface Question { id: number; text: string; }

const PLACEHOLDER_QUESTIONS: Question[] = [
  { id: 1, text: 'Question 1' },
  { id: 2, text: 'Question 2' },
  { id: 3, text: 'Question 3' },
];

export default function MockTestPage() {
  const { sessionId } = useParams<{ sessionId: string }>();
  const navigate = useNavigate();
  const [answers, setAnswers] = useState<Record<number, string>>({});
  const [isTestActive, setIsTestActive] = useState(true);
  const [submitting, setSubmitting] = useState(false);
  const [submitError, setSubmitError] = useState<string | null>(null);
  const { showPrompt, confirmNavigation, cancelNavigation } = useTestGuard(isTestActive);

  const handleSubmit = async () => {
    setSubmitting(true);
    setSubmitError(null);
    try {
      await apiClient.post('/tests/submit', { session_id: sessionId, answers });
      setIsTestActive(false);
      navigate('/dashboard/student');
    } catch {
      setSubmitError('Failed to submit test. Please try again.');
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <div style={{ minHeight: '100vh', background: 'var(--bg)', padding: '40px 20px' }}>
      <div className="test-page">
        <div className="test-header">
          <h1>🎯 Mock Test</h1>
          <p style={{ color: 'var(--text-muted)', marginTop: 8 }}>Session: {sessionId}</p>
        </div>

        {PLACEHOLDER_QUESTIONS.map((q) => (
          <div key={q.id} className="question-card">
            <div className="question-label">Q{q.id}. {q.text}</div>
            <input
              className="question-input"
              type="text"
              value={answers[q.id] ?? ''}
              onChange={(e) => setAnswers((p) => ({ ...p, [q.id]: e.target.value }))}
              placeholder="Your answer..."
            />
          </div>
        ))}

        {submitError && (
          <p style={{ color: '#ef4444', marginBottom: 16, fontSize: 14 }}>{submitError}</p>
        )}

        <button className="btn-primary" onClick={handleSubmit} disabled={submitting} style={{ width: '100%', justifyContent: 'center' }}>
          <span>{submitting ? '⏳ Submitting…' : '✅ Submit Test'}</span>
        </button>
      </div>

      {showPrompt && (
        <div className="nav-guard-overlay" role="dialog" aria-modal="true" aria-labelledby="nav-guard-title">
          <div className="nav-guard-dialog">
            <h2 id="nav-guard-title">⚠️ Leave test?</h2>
            <p>Your answers will be lost if you leave now.</p>
            <div className="nav-guard-actions">
              <button onClick={confirmNavigation} className="btn-leave">Leave</button>
              <button onClick={cancelNavigation} className="btn-stay">Stay & Continue</button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
