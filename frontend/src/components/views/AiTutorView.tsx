import { useState, useRef, useEffect } from 'react';
import { chat } from '../../api/index';

interface Message { role: 'user' | 'assistant'; content: string; }

export default function AiTutorView() {
  const [messages, setMessages] = useState<Message[]>([
    { role: 'assistant', content: 'Hi! I\'m your AI tutor. Ask me anything about your subjects — I\'m here to help you learn! 🎓' }
  ]);
  const [input, setInput] = useState('');
  const [sessionId, setSessionId] = useState(0);
  const [sending, setSending] = useState(false);
  const bottomRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    bottomRef.current?.scrollIntoView({ behavior: 'smooth' });
  }, [messages]);

  const send = async () => {
    const text = input.trim();
    if (!text || sending) return;
    setInput('');
    setMessages(prev => [...prev, { role: 'user', content: text }]);
    setSending(true);
    try {
      const res = await chat.sendMessage(text, sessionId);
      setSessionId(res.data.session_id);
      setMessages(prev => [...prev, { role: 'assistant', content: res.data.message.content }]);
    } catch (err: any) {
      const msg = err?.response?.data?.message;
      const isAiDown = err?.response?.status === 503;
      setMessages(prev => [...prev, {
        role: 'assistant',
        content: isAiDown
          ? '⚠️ AI Tutor is temporarily unavailable (API key not configured). Please enable the Gemini API in your Google Cloud Console or switch to Claude/OpenAI in config.ini.'
          : `⚠️ ${msg ?? 'Could not respond. Please try again.'}`
      }]);
    } finally {
      setSending(false);
    }
  };

  const handleKey = (e: React.KeyboardEvent) => {
    if (e.key === 'Enter' && !e.shiftKey) { e.preventDefault(); send(); }
  };

  return (
    <div className="view-container" style={{ display: 'flex', flexDirection: 'column', height: 'calc(100vh - 120px)' }}>
      <div className="view-header">
        <h2>🧠 AI Tutor</h2>
        <p>Ask anything — get instant explanations</p>
      </div>

      <div className="chat-messages">
        {messages.map((m, i) => (
          <div key={i} className={`chat-bubble ${m.role}`}>
            {m.role === 'assistant' && <div className="chat-avatar">🧠</div>}
            <div className="chat-text">{m.content}</div>
            {m.role === 'user' && <div className="chat-avatar user-avatar">You</div>}
          </div>
        ))}
        {sending && (
          <div className="chat-bubble assistant">
            <div className="chat-avatar">🧠</div>
            <div className="chat-text typing"><span /><span /><span /></div>
          </div>
        )}
        <div ref={bottomRef} />
      </div>

      <div className="chat-input-row">
        <textarea
          className="chat-input"
          placeholder="Ask your tutor anything... (Enter to send)"
          value={input}
          onChange={e => setInput(e.target.value)}
          onKeyDown={handleKey}
          rows={2}
          disabled={sending}
        />
        <button className="chat-send-btn" onClick={send} disabled={sending || !input.trim()}>
          {sending ? '⏳' : '➤'}
        </button>
      </div>
    </div>
  );
}
