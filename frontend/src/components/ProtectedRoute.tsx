import { Navigate } from 'react-router-dom';
import { useAuth } from '../hooks/useAuth';

interface Props {
  children: React.ReactNode;
  requiredRole?: string;
}

/**
 * Redirects unauthenticated users to /login.
 * Redirects users with the wrong role to their own dashboard (Requirement 2.4).
 */
export function ProtectedRoute({ children, requiredRole }: Props) {
  const { accessToken, role } = useAuth();

  if (!accessToken) {
    return <Navigate to="/login" replace />;
  }

  if (requiredRole && role !== requiredRole) {
    const ownDashboard = role === 'student' ? '/dashboard/student' : '/dashboard/professional';
    return <Navigate to={ownDashboard} replace />;
  }

  return <>{children}</>;
}
