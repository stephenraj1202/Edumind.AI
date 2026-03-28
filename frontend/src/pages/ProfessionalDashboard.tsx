import { useEffect, useState, useCallback } from 'react';
import { apiClient } from '../api/client';
import { useAuth } from '../hooks/useAuth';

interface QuestionBank {
  total_questions: number;
  categories: string[];
}

interface ProfessionalDashboardData {
  question_bank: QuestionBank;
  evaluation_tools: string[];
  career_shortcuts: string[];
}

const TOOL_LABELS: Record<string, string> = {
  resume_analyzer: 'Resume Analyzer',
  skill_gap: 'Skill Gap Analysis',
  roadmap: 'Career Roadmap',
};

const SHORTCUT_LABELS: Record<string, string> = {
  daily_questions: 'Daily Interview Questions',
  company_prep: 'Company-Specific Prep',
  salary_insights: 'Salary Insights',
};

export default function ProfessionalDashboard() {
  const { logout } = useAuth();
  const [data, setData] = useState<ProfessionalDashboardData | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const fetchData = useCallback(async () => {
    try {
      const res = await apiClient.get<ProfessionalDashboardData>('/dashboard/professional');
      setData(res.data);
      setError(null);
    } catch {
      setError('Failed to load dashboard data. Please try again.');
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    fetchData();
    const interval = setInterval(fetchData, 30_000);
    return () => clearInterval(interval);
  }, [fetchData]);

  if (loading) {
    return <div className="dashboard-loading">Loading your dashboard...</div>;
  }

  if (error) {
    return (
      <div className="dashboard-error">
        <p>{error}</p>
        <button onClick={fetchData}>Retry</button>
      </div>
    );
  }

  return (
    <div className="dashboard professional-dashboard">
      <header className="dashboard-header">
        <h1>Professional Dashboard</h1>
        <button onClick={logout}>Logout</button>
      </header>

      <section className="dashboard-card">
        <h2>Question Bank</h2>
        <p>{data?.question_bank.total_questions} questions available</p>
        {data?.question_bank.categories.length === 0 ? (
          <p>No categories yet.</p>
        ) : (
          <ul>
            {data?.question_bank.categories.map((cat) => (
              <li key={cat}>{cat}</li>
            ))}
          </ul>
        )}
      </section>

      <section className="dashboard-card">
        <h2>Evaluation Tools</h2>
        <ul>
          {data?.evaluation_tools.map((tool) => (
            <li key={tool}>{TOOL_LABELS[tool] ?? tool}</li>
          ))}
        </ul>
      </section>

      <section className="dashboard-card">
        <h2>Career Shortcuts</h2>
        <ul>
          {data?.career_shortcuts.map((shortcut) => (
            <li key={shortcut}>{SHORTCUT_LABELS[shortcut] ?? shortcut}</li>
          ))}
        </ul>
      </section>
    </div>
  );
}
