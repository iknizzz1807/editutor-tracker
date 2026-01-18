const API_URL = import.meta.env.VITE_API_URL || ''

export interface Knowledge {
  id: string
  question: string
  answer: string
  language?: string
  filepath?: string
  times_asked: number
  created_at: string
}

export interface TestQuestion {
  index: number
  knowledge_id?: string
  is_expansion: boolean
  type: 'multiple_choice' | 'essay'
  question: string
  options?: string[]
  times_asked: number
}

export interface TestAnswer {
  index: number
  answer: string
}

export interface QuestionResult {
  index: number
  score: number
  is_correct: boolean
  feedback: string
  explanation?: string
  suggestions?: string[]
  xp_earned: number
}

export interface TestResults {
  questions: QuestionResult[]
  summary: string
  total_xp: number
}

export interface Test {
  id: string
  questions: TestQuestion[]
  answers?: TestAnswer[]
  results?: TestResults
  status: 'pending' | 'graded'
  total_score: number
  xp_earned: number
  created_at: string
}

export interface Progress {
  total_xp: number
  level: number
  tests_completed: number
  current_level_xp: number
  next_level_xp: number
  xp_in_level: number
  xp_to_next_level: number
}

export interface KnowledgeStats {
  total: number
  never_asked: number
  asked_once: number
  asked_multiple: number
  by_language: Record<string, number>
}

async function request<T>(path: string, options?: RequestInit): Promise<T> {
  const res = await fetch(`${API_URL}${path}`, {
    ...options,
    headers: {
      'Content-Type': 'application/json',
      ...options?.headers,
    },
  })

  if (!res.ok) {
    const error = await res.json().catch(() => ({ error: 'Unknown error' }))
    throw new Error(error.error || `HTTP ${res.status}`)
  }

  return res.json()
}

export const api = {
  // Knowledge
  getKnowledge: (limit = 50, offset = 0) =>
    request<Knowledge[]>(`/api/knowledge?limit=${limit}&offset=${offset}`),

  getKnowledgeStats: () =>
    request<KnowledgeStats>('/api/knowledge/stats'),

  // Tests
  generateTest: (numQuestions: number, numExpansion: number) =>
    request<Test>('/api/test/generate', {
      method: 'POST',
      body: JSON.stringify({ num_questions: numQuestions, num_expansion: numExpansion }),
    }),

  submitTest: (testId: string, answers: TestAnswer[]) =>
    request<Test>('/api/test/submit', {
      method: 'POST',
      body: JSON.stringify({ test_id: testId, answers }),
    }),

  getTest: (id: string) =>
    request<Test>(`/api/test/${id}`),

  getTestHistory: (limit = 20) =>
    request<Test[]>(`/api/test/history?limit=${limit}`),

  // Progress
  getProgress: () =>
    request<Progress>('/api/progress'),
}
