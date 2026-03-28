import { useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { jwtDecode } from 'jwt-decode';
import { useAuth } from '../hooks/useAuth';

interface TokenClaims {
  role: string;
  name?: string;
  email?: string;
}

export default function AuthCallbackPage() {
  const navigate = useNavigate();
  const { setTokens } = useAuth();
  const [redirectTo, setRedirectTo] = useState<string | null>(null);

  useEffect(() => {
    const hash = window.location.hash.substring(1);
    const params = new URLSearchParams(hash);
    const accessToken = params.get('access_token');
    const refreshToken = params.get('refresh_token');

    if (!accessToken || !refreshToken) {
      navigate('/login');
      return;
    }

    try {
      const claims = jwtDecode<TokenClaims>(accessToken);
      setTokens(accessToken, refreshToken, claims.role, claims.name, claims.email);
      setRedirectTo(claims.role === 'student' ? '/dashboard/student' : '/dashboard/professional');
    } catch {
      navigate('/login');
    }
  }, [navigate, setTokens]);

  // Navigate in a separate effect so Zustand state is committed first
  useEffect(() => {
    if (redirectTo) {
      navigate(redirectTo, { replace: true });
    }
  }, [redirectTo, navigate]);

  return (
    <div style={{
      minHeight: '100vh', display: 'flex', alignItems: 'center',
      justifyContent: 'center', flexDirection: 'column', gap: 20,
      background: 'var(--bg)',
    }}>
      <div className="spinner" />
      <p style={{ color: 'var(--text-muted)', fontFamily: 'var(--font)' }}>
        Signing you in...
      </p>
    </div>
  );
}
