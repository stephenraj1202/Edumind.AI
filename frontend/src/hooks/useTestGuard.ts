import { useEffect } from 'react';
import { useBlocker } from 'react-router-dom';

interface TestGuard {
  showPrompt: boolean;
  confirmNavigation: () => void;
  cancelNavigation: () => void;
}

/**
 * Guards against accidental navigation during an active test session.
 * - Intercepts browser tab close / refresh via `beforeunload`.
 * - Intercepts React Router navigation via `useBlocker`.
 *
 * Returns helpers to render a custom confirmation dialog when `showPrompt` is true.
 */
export function useTestGuard(isTestActive: boolean): TestGuard {
  // 1. Native browser warning (tab close / hard refresh)
  useEffect(() => {
    if (!isTestActive) return;

    const handleBeforeUnload = (e: BeforeUnloadEvent) => {
      e.preventDefault();
      // Modern browsers ignore the custom message but still show a dialog
      e.returnValue = '';
    };

    window.addEventListener('beforeunload', handleBeforeUnload);
    return () => window.removeEventListener('beforeunload', handleBeforeUnload);
  }, [isTestActive]);

  // 2. React Router navigation blocker
  const blocker = useBlocker(isTestActive);

  const confirmNavigation = () => {
    if (blocker.state === 'blocked') {
      blocker.proceed();
    }
  };

  const cancelNavigation = () => {
    if (blocker.state === 'blocked') {
      blocker.reset();
    }
  };

  return {
    showPrompt: blocker.state === 'blocked',
    confirmNavigation,
    cancelNavigation,
  };
}
