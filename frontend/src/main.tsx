import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import './index.css'
import App from './App.tsx'
import { applyTheme } from './hooks/useTheme'

// Apply saved theme before first render to avoid flash
const saved = (localStorage.getItem('edumind-theme') as 'dark' | 'light') || 'dark'
applyTheme(saved)

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <App />
  </StrictMode>,
)
