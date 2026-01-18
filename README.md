# EduTutor Tracker

A learning companion web app that creates personalized tests from your ai-editutor knowledge base.

## Features

- **Auto-import knowledge** from ai-editutor JSON files
- **Weighted test generation** - prioritizes topics you haven't reviewed
- **Progressive difficulty** - questions evolve as you master topics
- **Expansion questions** - learn related concepts beyond your knowledge base
- **Detailed grading** with feedback, explanations, and suggestions
- **Gamification** - XP, levels, and progress tracking

## Quick Start

### 1. Setup

```bash
# Copy env file
cp .env.example .env

# Add your Gemini API key
echo "GEMINI_API_KEY=your_key_here" >> .env
```

### 2. Link Knowledge Base

Create a symlink to your ai-editutor knowledge:

```bash
# Linux/Mac
ln -s ~/.local/share/nvim/editutor/knowledge/* ./knowledge/

# Or mount in docker-compose.yml (already configured)
```

### 3. Run with Docker

```bash
docker-compose up -d
```

- Frontend: http://localhost:3000
- Backend: http://localhost:8080

### 4. Development (without Docker)

Backend:
```bash
cd backend
go mod tidy
go run .
```

Frontend:
```bash
cd frontend
npm install
npm run dev
```

## How It Works

### Test Generation

1. You choose N questions from knowledge + M expansion questions
2. System selects knowledge items using weighted random (less-tested = higher priority)
3. LLM generates questions with variation based on `times_asked`:
   - 0 times: Direct, obvious questions
   - 1-2 times: Slightly rephrased
   - 3-5 times: Scenario-based, practical
   - 5+ times: Advanced, edge cases

### Grading & XP

- Each answer is graded 0-100% with detailed feedback
- XP calculation:
  - Base: 100 XP per question
  - First time: 1.0x multiplier
  - Repeat (5x): 0.5x multiplier
  - Expansion: 1.5x bonus

### Level Thresholds

| Level | XP Required |
|-------|-------------|
| 1 | 0 |
| 2 | 500 |
| 3 | 1,500 |
| 4 | 3,500 |
| 5 | 7,000 |
| 6 | 12,000 |
| 7 | 20,000 |

## API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/knowledge` | List knowledge items |
| GET | `/api/knowledge/stats` | Knowledge statistics |
| POST | `/api/test/generate` | Generate new test |
| POST | `/api/test/submit` | Submit answers for grading |
| GET | `/api/test/:id` | Get test details |
| GET | `/api/test/history` | List past tests |
| GET | `/api/progress` | User progress/XP/level |

## Project Structure

```
editutor-tracker/
├── backend/           # Go + Gin
│   ├── internal/
│   │   ├── config/
│   │   ├── database/
│   │   ├── handlers/
│   │   ├── llm/
│   │   ├── services/
│   │   └── watcher/
│   └── main.go
├── frontend/          # React + Vite
│   └── src/
│       ├── components/
│       └── services/
├── knowledge/         # ai-editutor JSON files (mounted)
└── docker-compose.yml
```

## License

MIT
