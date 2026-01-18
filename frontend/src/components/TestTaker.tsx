import { useState, useEffect } from 'react'
import { useParams, useNavigate } from 'react-router-dom'
import { api, Test, TestQuestion } from '../services/api'
import TestResult from './TestResult'

export default function TestTaker() {
  const { id } = useParams<{ id: string }>()
  const navigate = useNavigate()
  const [test, setTest] = useState<Test | null>(null)
  const [answers, setAnswers] = useState<Record<number, string>>({})
  const [loading, setLoading] = useState(true)
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState('')

  useEffect(() => {
    if (!id) return
    
    api.getTest(id).then(t => {
      setTest(t)
      setLoading(false)
    }).catch(err => {
      setError(err.message)
      setLoading(false)
    })
  }, [id])

  const handleSubmit = async () => {
    if (!test) return
    
    setSubmitting(true)
    setError('')
    
    try {
      const answerList = test.questions.map((_, i) => ({
        index: i,
        answer: answers[i] || '',
      }))
      
      const result = await api.submitTest(test.id, answerList)
      setTest(result)
    } catch (err: any) {
      setError(err.message || 'Failed to submit test')
    } finally {
      setSubmitting(false)
    }
  }

  if (loading) {
    return <div className="card">Loading test...</div>
  }

  if (error) {
    return (
      <div className="card" style={{ color: '#ef4444' }}>
        Error: {error}
      </div>
    )
  }

  if (!test) {
    return <div className="card">Test not found</div>
  }

  // Show results if test is graded
  if (test.status === 'graded' && test.results) {
    return <TestResult test={test} />
  }

  return (
    <div>
      <h1 style={{ marginBottom: '2rem' }}>Test</h1>

      {test.questions.map((q, i) => (
        <QuestionCard
          key={i}
          question={q}
          index={i}
          answer={answers[i] || ''}
          onAnswer={(value) => setAnswers({ ...answers, [i]: value })}
        />
      ))}

      {error && (
        <div style={{ 
          padding: '1rem', 
          background: 'rgba(239, 68, 68, 0.1)', 
          borderRadius: '8px',
          color: '#ef4444',
          marginBottom: '1rem'
        }}>
          {error}
        </div>
      )}

      <div style={{ display: 'flex', gap: '1rem', justifyContent: 'flex-end' }}>
        <button 
          className="btn btn-secondary"
          onClick={() => navigate('/test')}
        >
          Cancel
        </button>
        <button 
          className="btn btn-primary"
          onClick={handleSubmit}
          disabled={submitting}
        >
          {submitting ? 'Submitting...' : 'Submit Test'}
        </button>
      </div>
    </div>
  )
}

function QuestionCard({ 
  question, 
  index, 
  answer, 
  onAnswer 
}: { 
  question: TestQuestion
  index: number
  answer: string
  onAnswer: (value: string) => void
}) {
  return (
    <div className="card" style={{ marginBottom: '1.5rem' }}>
      <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: '1rem' }}>
        <h3>Question {index + 1}</h3>
        <div style={{ display: 'flex', gap: '0.5rem' }}>
          {question.is_expansion && (
            <span className="badge badge-success">Expansion (+1.5x XP)</span>
          )}
          <span className="badge" style={{ background: '#334155' }}>
            {question.type === 'essay' ? 'Essay' : 'Multiple Choice'}
          </span>
        </div>
      </div>

      <p style={{ marginBottom: '1rem', fontSize: '1.1rem' }}>{question.question}</p>

      {question.type === 'multiple_choice' && question.options ? (
        <div style={{ display: 'flex', flexDirection: 'column', gap: '0.5rem' }}>
          {question.options.map((option, i) => (
            <label 
              key={i}
              style={{
                display: 'flex',
                alignItems: 'center',
                padding: '0.75rem 1rem',
                background: answer === option ? 'rgba(59, 130, 246, 0.2)' : '#1e293b',
                borderRadius: '8px',
                cursor: 'pointer',
                border: answer === option ? '1px solid #3b82f6' : '1px solid transparent',
              }}
            >
              <input
                type="radio"
                name={`question-${index}`}
                value={option}
                checked={answer === option}
                onChange={() => onAnswer(option)}
                style={{ marginRight: '0.75rem' }}
              />
              {option}
            </label>
          ))}
        </div>
      ) : (
        <textarea
          value={answer}
          onChange={(e) => onAnswer(e.target.value)}
          placeholder="Type your answer here..."
          rows={6}
          style={{ resize: 'vertical' }}
        />
      )}
    </div>
  )
}
