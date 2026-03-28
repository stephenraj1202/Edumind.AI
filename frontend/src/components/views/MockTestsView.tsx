import { useState, useEffect } from 'react';
import { mocktest } from '../../api/index';
import type { StartTestResponse, TestResult } from '../../api/index';

type Phase = 'setup' | 'active' | 'result';

interface TestMeta { id: number; title: string; type: string; time_limit_sec: number; }

export default function MockTestsView() {
  const [phase, setPhase] = useState<Phase>('setup');
  const [availableTests, setAvailableTests] = useState<TestMeta[]>([]);
  const [session, setSession] = useState<StartTestResponse | null>(null);
  const [answers, setAnswers] = useState<Record<number, string>>({});
  const [result, setResult] = useState<TestResult | null>(null);
  const [loading, setLoading] = useState(false);
  const [loadingTests, setLoadingTests] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [testConfig, setTestConfig] = useState({ title: 'Practice Test', type: 'mcq', time_limit_sec: 1800, subject_id: '' });
  const [activeTestTitle, setActiveTestTitle] = useState('Practice Test');

  useEffect(() => {
    mocktest.listTests()
      .then(r => setAvailableTests(r.data.tests))
      .catch(() => {/* non-critical */})
      .finally(() => setLoadingTests(false));
  }, []);

  const startExistingTest = async (testId: number, title: string) => {
    setLoading(true); setError(null);
    try {
      const started = await mocktest.startTest(testId);
      setSession(started.data);
      setActiveTestTitle(title);
      setAnswers({});
      setPhase('active');
    } catch (err: any) {
      const msg = err?.response?.data?.message || err?.message || 'Failed to start test.';
      setError(`Error: ${msg}`);
    } finally {
      setLoading(false);
    }
  };

  const createAndStart = async () => {
    setLoading(true); setError(null);
    try {
      const payload = {
        title: testConfig.title,
        type: testConfig.type,
        time_limit_sec: testConfig.time_limit_sec,
        ...(testConfig.subject_id ? { subject_id: testConfig.subject_id } : {}),
      };
      const created = await mocktest.createTest(payload);
      const started = await mocktest.startTest(created.data.id);
      setSession(started.data);
      setActiveTestTitle(testConfig.title);
      setAnswers({});
      setPhase('active');
      mocktest.listTests().then(r => setAvailableTests(r.data.tests)).catch(() => {});
    } catch (err: any) {
      const msg = err?.response?.data?.message || err?.response?.statusText || err?.message || 'Failed to start test. Check server logs.';
      setError(`Error: ${msg}`);
    } finally {
      setLoading(false);
    }
  };

  const submitTest = async () => {
    if (!session) return;
    setLoading(true); setError(null);
    try {
      const answerList = Object.entries(answers).map(([qid, ans]) => ({ question_id: Number(qid), answer: ans }));
      const res = await mocktest.submitTest(session.session_id, answerList);
      setResult(res.data);
      setPhase('result');
    } catch {
      setError('Failed to submit test.');
    } finally {
      setLoading(false);
    }
  };

  if (phase === 'setup') return (
    <div className="view-container">
      <div className="view-header"><h2>🎯 Mock Tests</h2><p>Test your knowledge</p></div>
      {error && <div className="view-error" style={{ marginBottom: 16 }}>{error}</div>}

      {/* Available tests */}
      {!loadingTests && availableTests.length > 0 && (
        <div className="card-box one-col" style={{ marginBottom: 24 }}>
          <div className="card-box-title">📋 Available Tests</div>
          <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
            {availableTests.map(t => (
              <div key={t.id} style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', padding: '12px 16px', borderRadius: 12, background: 'rgba(255,255,255,0.04)', border: '1px solid var(--border)' }}>
                <div>
                  <div style={{ color: '#fff', fontWeight: 600, fontSize: 14 }}>{t.title}</div>
                  <div style={{ color: 'var(--text-muted)', fontSize: 12 }}>{t.type.toUpperCase()} · {Math.round(t.time_limit_sec / 60)} min</div>
                </div>
                <button className="btn-primary" onClick={() => startExistingTest(t.id, t.title)} disabled={loading}
                  style={{ padding: '8px 18px', fontSize: 13 }}>
                  Start →
                </button>
              </div>
            ))}
          </div>
        </div>
      )}

      {/* Create new test */}
      <div className="card-box one-col" style={{ maxWidth: 480 }}>
        <div className="card-box-title">⚙️ Create Custom Test</div>
        <div style={{ display: 'flex', flexDirection: 'column', gap: 14 }}>
          <div>
            <label style={{ color: 'var(--text-muted)', fontSize: 13, fontWeight: 600, display: 'block', marginBottom: 6 }}>Test Title</label>
            <input className="question-input" value={testConfig.title}
              onChange={e => setTestConfig(p => ({ ...p, title: e.target.value }))} />
          </div>
          <div>
            <label style={{ color: 'var(--text-muted)', fontSize: 13, fontWeight: 600, display: 'block', marginBottom: 6 }}>Subject (optional)</label>
            <select className="question-input" value={testConfig.subject_id}
              onChange={e => setTestConfig(p => ({ ...p, subject_id: e.target.value }))} style={{ cursor: 'pointer' }}>
              <option value="">All Subjects (Random Mix)</option>
              <option value="math">Mathematics</option>
              <option value="science">Science</option>
              <option value="english">English</option>
              <option value="social">Social Science</option>
            </select>
          </div>
          <div>
            <label style={{ color: 'var(--text-muted)', fontSize: 13, fontWeight: 600, display: 'block', marginBottom: 6 }}>Type</label>
            <select className="question-input" value={testConfig.type}
              onChange={e => setTestConfig(p => ({ ...p, type: e.target.value }))} style={{ cursor: 'pointer' }}>
              <option value="mcq">MCQ</option>
              <option value="written">Written</option>
              <option value="coding">Coding</option>
            </select>
          </div>
          <div>
            <label style={{ color: 'var(--text-muted)', fontSize: 13, fontWeight: 600, display: 'block', marginBottom: 6 }}>Time Limit</label>
            <select className="question-input" value={testConfig.time_limit_sec}
              onChange={e => setTestConfig(p => ({ ...p, time_limit_sec: Number(e.target.value) }))} style={{ cursor: 'pointer' }}>
              <option value={900}>15 minutes</option>
              <option value={1800}>30 minutes</option>
              <option value={3600}>60 minutes</option>
            </select>
          </div>
          <button className="btn-primary" onClick={createAndStart} disabled={loading} style={{ marginTop: 8 }}>
            {loading ? '⏳ Starting...' : '🚀 Create & Start Test'}
          </button>
        </div>
      </div>
    </div>
  );

  if (phase === 'active' && session) return (
    <div className="view-container">
      <div className="view-header">
        <h2>🎯 {activeTestTitle}</h2>
        <p>{session.questions.length} questions · Session #{session.session_id}</p>
      </div>
      {error && <div className="view-error" style={{ marginBottom: 16 }}>{error}</div>}
      {session.questions.length === 0 ? (
        <div className="card-box one-col">
          <p style={{ color: 'var(--text-muted)' }}>No questions available for this test yet.</p>
          <button className="retry-btn" onClick={() => setPhase('setup')} style={{ marginTop: 16 }}>← Back</button>
        </div>
      ) : (
        <>
          {session.questions.map((q, i) => {
            let options: string[] = [];
            try { options = JSON.parse(q.options || '[]'); } catch { options = []; }
            return (
              <div key={q.id} className="question-card">
                <div className="question-label">Q{i + 1}. {q.body}</div>
                {options.length > 0 ? (
                  <div style={{ display: 'flex', flexDirection: 'column', gap: 8, marginTop: 12 }}>
                    {options.map((opt, oi) => (
                      <label key={oi} style={{
                        display: 'flex', alignItems: 'center', gap: 12, padding: '10px 14px',
                        borderRadius: 10, cursor: 'pointer', transition: 'all 0.2s',
                        background: answers[q.id] === opt ? 'rgba(124,58,237,0.2)' : 'rgba(255,255,255,0.04)',
                        border: `1px solid ${answers[q.id] === opt ? 'rgba(124,58,237,0.5)' : 'var(--border)'}`,
                      }}>
                        <input type="radio" name={`q-${q.id}`} value={opt}
                          checked={answers[q.id] === opt}
                          onChange={() => setAnswers(p => ({ ...p, [q.id]: opt }))}
                          style={{ accentColor: '#7c3aed' }} />
                        <span style={{ color: 'var(--text)', fontSize: 14 }}>{opt}</span>
                      </label>
                    ))}
                  </div>
                ) : (
                  <input className="question-input" value={answers[q.id] ?? ''}
                    onChange={e => setAnswers(p => ({ ...p, [q.id]: e.target.value }))}
                    placeholder="Your answer..." />
                )}
              </div>
            );
          })}
          <div style={{ display: 'flex', gap: 12, marginTop: 8 }}>
            <button className="btn-primary" onClick={submitTest} disabled={loading}>
              {loading ? '⏳ Submitting...' : '✅ Submit Test'}
            </button>
            <button className="retry-btn" onClick={() => setPhase('setup')} style={{ background: 'rgba(239,68,68,0.15)', boxShadow: 'none', color: '#f87171' }}>
              Abandon
            </button>
          </div>
        </>
      )}
    </div>
  );

  if (phase === 'result' && result) {
    const scorePct = result.score <= 1 ? Math.round(result.score * 100) : Math.round(result.score);
    return (
    <div className="view-container">
      <div className="view-header"><h2>📊 Test Result</h2><p>Session #{result.session_id}</p></div>
      <div className="card-box one-col" style={{ textAlign: 'center' }}>
        <div style={{ fontSize: 64, marginBottom: 16 }}>{scorePct >= 80 ? '🏆' : scorePct >= 60 ? '👍' : '📚'}</div>
        <div style={{ fontSize: 48, fontWeight: 800, color: scorePct >= 80 ? '#34d399' : scorePct >= 60 ? '#fbbf24' : '#f87171', fontFamily: 'var(--font-head)' }}>
          {scorePct}%
        </div>
        <p style={{ color: 'var(--text-muted)', marginTop: 8 }}>Time taken: {Math.round(result.time_taken_sec / 60)} minutes</p>
        {result.weak_areas && result.weak_areas !== '[]' && result.weak_areas !== 'null' && (
          <p style={{ color: '#f87171', marginTop: 8, fontSize: 14 }}>Weak areas identified — review them in Analytics</p>
        )}
        <button className="btn-primary" onClick={() => { setPhase('setup'); setResult(null); }} style={{ marginTop: 24 }}>
          🔄 Take Another Test
        </button>
      </div>
    </div>
  );
  }

  return null;
}
