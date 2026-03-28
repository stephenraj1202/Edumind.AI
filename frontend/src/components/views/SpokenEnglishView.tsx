import { useState, useRef } from 'react';
import { spoken } from '../../api/index';
import type { SpokenResult } from '../../api/index';

type Phase = 'idle' | 'recording' | 'processing' | 'result';

export default function SpokenEnglishView() {
  const [phase, setPhase] = useState<Phase>('idle');
  const [result, setResult] = useState<SpokenResult | null>(null);
  const [error, setError] = useState<string | null>(null);
  const mediaRef = useRef<MediaRecorder | null>(null);
  const chunksRef = useRef<Blob[]>([]);

  const startRecording = async () => {
    setError(null); setResult(null);
    try {
      const stream = await navigator.mediaDevices.getUserMedia({ audio: true });
      const mr = new MediaRecorder(stream);
      chunksRef.current = [];
      mr.ondataavailable = e => chunksRef.current.push(e.data);
      mr.onstop = async () => {
        stream.getTracks().forEach(t => t.stop());
        setPhase('processing');
        try {
          const blob = new Blob(chunksRef.current, { type: 'audio/webm' });
          const res = await spoken.submitAudio(blob, 'audio/webm');
          setResult(res.data);
          setPhase('result');
        } catch {
          setError('Failed to process audio. Please try again.');
          setPhase('idle');
        }
      };
      mr.start();
      mediaRef.current = mr;
      setPhase('recording');
    } catch {
      setError('Microphone access denied. Please allow microphone access.');
    }
  };

  const stopRecording = () => {
    mediaRef.current?.stop();
  };

  const ScoreBar = ({ label, value }: { label: string; value: number }) => (
    <div style={{ marginBottom: 16 }}>
      <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 6, fontSize: 14 }}>
        <span style={{ color: '#fff', fontWeight: 600 }}>{label}</span>
        <span style={{ color: value >= 70 ? '#34d399' : value >= 50 ? '#fbbf24' : '#f87171', fontWeight: 700 }}>{value}/100</span>
      </div>
      <div className="progress-bar-track">
        <div className="progress-bar-fill" style={{
          width: `${value}%`,
          '--from': value >= 70 ? '#10b981' : value >= 50 ? '#f59e0b' : '#ef4444',
          '--to': value >= 70 ? '#34d399' : value >= 50 ? '#fbbf24' : '#f87171',
        } as React.CSSProperties} />
      </div>
    </div>
  );

  return (
    <div className="view-container">
      <div className="view-header">
        <h2>🎤 Spoken English</h2>
        <p>Practice your pronunciation and fluency</p>
      </div>

      {error && <div className="view-error" style={{ marginBottom: 16 }}>{error}</div>}

      <div className="card-box one-col" style={{ textAlign: 'center' }}>
        {phase === 'idle' && (
          <>
            <div style={{ fontSize: 72, marginBottom: 20 }}>🎙️</div>
            <p style={{ color: 'var(--text-muted)', marginBottom: 24, fontSize: 15 }}>
              Click the button below and speak clearly. We'll analyze your pronunciation, grammar, and fluency.
            </p>
            <button className="btn-primary" onClick={startRecording} style={{ fontSize: 16, padding: '14px 32px' }}>
              🔴 Start Recording
            </button>
          </>
        )}

        {phase === 'recording' && (
          <>
            <div style={{ fontSize: 72, marginBottom: 20, animation: 'pulse-glow 1s ease-in-out infinite' }}>🔴</div>
            <p style={{ color: '#f87171', fontWeight: 700, marginBottom: 8 }}>Recording...</p>
            <p style={{ color: 'var(--text-muted)', marginBottom: 24, fontSize: 14 }}>Speak clearly into your microphone</p>
            <button className="retry-btn" onClick={stopRecording} style={{ background: 'rgba(239,68,68,0.2)', boxShadow: 'none', color: '#f87171' }}>
              ⏹️ Stop Recording
            </button>
          </>
        )}

        {phase === 'processing' && (
          <>
            <div className="spinner" style={{ margin: '0 auto 20px' }} />
            <p style={{ color: 'var(--text-muted)' }}>Analyzing your speech...</p>
          </>
        )}

        {phase === 'result' && result && (
          <div style={{ textAlign: 'left' }}>
            <div className="card-box-title" style={{ marginBottom: 20 }}>📊 Your Results</div>

            {result.transcription && (
              <div style={{ padding: 16, borderRadius: 12, background: 'rgba(255,255,255,0.04)', border: '1px solid var(--border)', marginBottom: 20 }}>
                <div style={{ fontSize: 12, color: 'var(--text-muted)', fontWeight: 600, marginBottom: 6 }}>TRANSCRIPTION</div>
                <p style={{ color: '#fff', fontSize: 15, lineHeight: 1.6 }}>"{result.transcription}"</p>
              </div>
            )}

            <ScoreBar label="Pronunciation" value={result.scores.pronunciation} />
            <ScoreBar label="Grammar" value={result.scores.grammar} />
            <ScoreBar label="Fluency" value={result.scores.fluency} />

            {result.suggestions?.length > 0 && (
              <div style={{ marginTop: 20 }}>
                <div style={{ fontWeight: 700, color: '#fff', marginBottom: 10 }}>💡 Suggestions</div>
                {result.suggestions.map((s, i) => (
                  <div key={i} className="reco-item">
                    <div className="reco-icon" style={{ background: 'rgba(59,130,246,0.15)', color: '#60a5fa' }}>💬</div>
                    <div className="reco-text">{s}</div>
                  </div>
                ))}
              </div>
            )}

            <button className="btn-primary" onClick={() => { setPhase('idle'); setResult(null); }} style={{ marginTop: 20, width: '100%', justifyContent: 'center' }}>
              🔄 Try Again
            </button>
          </div>
        )}
      </div>
    </div>
  );
}
