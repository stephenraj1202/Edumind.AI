# EduMind.AI — AI-Powered Education Platform

A full-stack education platform for Tamil Nadu school students (Std 1–12) and professionals, featuring AI tutoring, curriculum management, mock tests, spoken English practice, and a complete digital library of TN Samacheer Kalvi textbooks.

![TN Textbooks](https://img.shields.io/badge/TN%20Books-Std%201--12-blue)
![Go](https://img.shields.io/badge/Go-1.25-00ADD8?logo=go)
![React](https://img.shields.io/badge/React-18-61DAFB?logo=react)
![License](https://img.shields.io/badge/license-MIT-green)

---

## Features

- **TN Samacheer Kalvi Library** — Std 1–12 textbooks (Tamil & English Medium) served as PDFs with an in-app viewer, bookshelf UI, and download support
- **AI Tutor** — Chat-based tutoring powered by Gemini / Claude / OpenAI with multi-language support (English, Hindi, Tamil)
- **Curriculum Engine** — Chapter-by-chapter learning with AI-generated explanations, adaptive difficulty, and practice questions
- **Mock Tests** — Timed MCQ/written tests with auto-grading, weak-area detection, and AI-generated reports
- **Spoken English** — Audio submission with AI scoring for pronunciation, grammar, and fluency
- **Gamification** — XP points, badges, streaks, daily goals, and leaderboard
- **Analytics** — Study time tracking, accuracy trends, subject-wise performance breakdown
- **Career Tools** — Resume analysis, skill gap detection, salary insights, company prep (for professionals)
- **Bookmarks & Notes** — Save chapters, questions, and personal notes with tag-based search
- **Google OAuth** — Sign in with Google alongside email/password auth
- **Daily Reminders** — Scheduled push notifications at 20:00 UTC

---

## Tech Stack

| Layer | Technology |
|---|---|
| Backend | Go 1.25, Gin, GORM |
| Database | MySQL (prod) / SQLite (dev) |
| Frontend | React 18, TypeScript, Vite |
| AI Providers | Google Gemini, Anthropic Claude, OpenAI |
| Auth | JWT (access + refresh tokens), Google OAuth2 |
| PDF Viewer | @react-pdf-viewer/core + pdfjs-dist |

---

## Project Structure

```
EduMind.AI/
├── cmd/server/          # Go entry point (main.go)
├── config/              # Config loader (config.ini)
├── internal/
│   ├── ai/              # AI engine — Gemini, Claude, OpenAI providers
│   ├── analytics/       # Study activity tracking & trends
│   ├── auth/            # JWT auth, Google OAuth, password hashing
│   ├── bookmarks/       # Bookmarks & notes CRUD
│   ├── books/           # TN textbook PDF serving & list API
│   ├── career/          # Career tools for professionals
│   ├── chat/            # AI tutor chat sessions
│   ├── curriculum/      # Chapter engine, adaptive difficulty, seeding
│   ├── dashboard/       # Student & professional dashboard data
│   ├── db/              # GORM models & migrations
│   ├── gamification/    # XP, badges, streaks, leaderboard
│   ├── middleware/       # JWT auth, rate limiter, input sanitizer
│   ├── mocktest/        # Test creation, sessions, grading
│   ├── notifications/   # Push notifications & daily reminders
│   └── spoken/          # Spoken English audio scoring
├── frontend/
│   └── src/
│       ├── api/         # Typed API client (axios)
│       ├── components/
│       │   └── views/   # All page views (Curriculum, TNBooks, AI Tutor…)
│       ├── hooks/       # useAuth, useTheme, useTestGuard
│       └── pages/       # StudentDashboard, ProfessionalDashboard, Login…
├── books/               # TN Samacheer Kalvi PDFs (Std 1–12, TM & EM)
├── config.ini           # App configuration
├── run.bat              # One-click start script (Windows)
└── download_12th.py     # Utility: download 12th std books from Google Drive
```

---

## Prerequisites

- **Go** 1.21+
- **Node.js** 18+
- **MySQL** 8.0+ (or SQLite for quick start)
- **Python** 3.9+ with `gdown` (`pip install gdown`) — only needed to download books
- **Git**

---

## Quick Start

### 1. Clone

```bash
git clone https://github.com/<your-username>/EduMind.AI.git
cd EduMind.AI
```

### 2. Configure

Copy and edit `config.ini`:

```ini
[server]
port = 8080
frontend_origin = http://localhost:5173

[database]
dsn = root:<password>@tcp(localhost:3306)/ai_education?parseTime=true

[ai]
provider = gemini          # gemini | claude | openai
gemini_api_key = YOUR_KEY

[auth]
jwt_secret = <random-64-char-hex>

[google]
client_id     = YOUR_GOOGLE_CLIENT_ID
client_secret = YOUR_GOOGLE_CLIENT_SECRET
redirect_url  = http://localhost:8080/auth/google/callback
```

### 3. Run (Windows)

```bat
run.bat
```

This builds the Go server, starts it on `:8080`, and launches the Vite dev server on `:5173`.

### 4. Run (manual)

```bash
# Backend
go build -o server.exe ./cmd/server
./server.exe

# Frontend (separate terminal)
cd frontend
npm install
npm run dev
```

Open **http://localhost:5173**

---

## TN Textbooks Setup

The `books/` folder holds PDF files named `std<N>_<term>_<EM|TM>_<subject>.pdf`.

**Std 1–10** are extracted from zip files:

```powershell
# Place zip files from tntextbooks.in into D:\downloads\books\
# then run the extraction (already done if books/ folder is populated)
```

**Std 11 & 12** are downloaded from Google Drive:

```bash
pip install gdown
python download_11th_remaining.py   # 11th std
python download_12th.py             # 12th std
```

The backend auto-discovers all PDFs in `books/` — no restart needed after adding files.

---

## API Overview

| Method | Endpoint | Description |
|---|---|---|
| POST | `/auth/register` | Register with email/password |
| POST | `/auth/login` | Login, returns JWT pair |
| GET | `/auth/google` | Google OAuth redirect |
| GET | `/dashboard/student` | Student dashboard data |
| GET | `/curriculum/chapters` | List chapters (filter by board/class/subject) |
| GET | `/curriculum/chapter/:id` | Chapter content + AI explanation + questions |
| POST | `/curriculum/chapter/:id/complete` | Record chapter completion |
| GET | `/api/books` | List TN textbook PDFs (filter by std/term/medium) |
| GET | `/books/:file.pdf` | Serve PDF file |
| POST | `/chat/message` | Send message to AI tutor |
| POST | `/tests/start` | Start a mock test session |
| POST | `/tests/submit` | Submit answers, get graded result |
| POST | `/spoken/submit` | Submit audio for spoken English scoring |
| GET | `/gamification/leaderboard` | Top users by XP |
| GET | `/analytics/dashboard` | Study stats & weak areas |

All endpoints except auth require `Authorization: Bearer <token>`.

---

## Environment Variables (alternative to config.ini)

The app reads from `config.ini` by default. You can override by editing the file directly — no env var support yet.

---

## Running Tests

```bash
go test ./...
```

---

## Contributing

1. Fork the repo
2. Create a feature branch (`git checkout -b feat/my-feature`)
3. Commit your changes (`git commit -m "feat: add my feature"`)
4. Push and open a Pull Request

---

## License

MIT © 2025 EduMind.AI
