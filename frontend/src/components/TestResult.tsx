import { Link } from 'react-router-dom'
import { Test } from '../services/api'

interface Props {
  test: Test
}

export default function TestResult({ test }: Props) {
  if (!test.results) return null

  const avgScore = test.total_score * 100

  return (
    <div>
      <h1 style={{ marginBottom: '2rem' }}>Test Results</h1>

      {/* Summary Card */}
      <div className="card" style={{ 
        background: 'linear-gradient(135deg, #1e3a5f 0%, #1e293b 100%)',
        marginBottom: '2rem'
      }}>
        <div style={{ display: 'flex', justifyContent: 'space-around', textAlign: 'center' }}>
          <div>
            <h2 style={{ fontSize: '3rem', color: getScoreColor(avgScore) }}>
              {avgScore.toFixed(0)}%
            </h2>
            <p style={{ color: '#94a3b8' }}>Average Score</p>
          </div>
          <div>
            <h2 style={{ fontSize: '3rem', color: '#3b82f6' }}>
              +{test.xp_earned}
            </h2>
            <p style={{ color: '#94a3b8' }}>XP Earned</p>
          </div>
        </div>

        {test.results.summary && (
          <p style={{ 
            marginTop: '1.5rem', 
            padding: '1rem', 
            background: 'rgba(0,0,0,0.2)', 
            borderRadius: '8px',
            color: '#e2e8f0'
          }}>
            {test.results.summary}
          </p>
        )}
      </div>

      {/* Individual Questions */}
      {test.questions.map((q, i) => {
        const result = test.results?.questions[i]
        if (!result) return null

        return (
          <div key={i} className="card" style={{ marginBottom: '1rem' }}>
            <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: '1rem' }}>
              <h3>Question {i + 1}</h3>
              <div style={{ display: 'flex', gap: '0.5rem', alignItems: 'center' }}>
                {q.is_expansion && (
                  <span className="badge badge-success">Expansion</span>
                )}
                <span className={`badge ${result.is_correct ? 'badge-success' : 'badge-error'}`}>
                  {(result.score * 100).toFixed(0)}%
                </span>
                <span style={{ color: '#94a3b8' }}>
                  +{result.xp_earned} XP
                </span>
              </div>
            </div>

            <p style={{ marginBottom: '1rem', color: '#e2e8f0' }}>{q.question}</p>

            {/* User's answer */}
            <div style={{ 
              padding: '1rem', 
              background: '#0f172a', 
              borderRadius: '8px',
              marginBottom: '1rem',
              borderLeft: `3px solid ${result.is_correct ? '#22c55e' : '#ef4444'}`
            }}>
              <p style={{ fontSize: '0.875rem', color: '#94a3b8', marginBottom: '0.5rem' }}>
                Your Answer:
              </p>
              <p>{test.answers?.[i]?.answer || '(No answer)'}</p>
            </div>

            {/* Feedback */}
            <div style={{ 
              padding: '1rem', 
              background: 'rgba(59, 130, 246, 0.1)', 
              borderRadius: '8px',
              marginBottom: '1rem'
            }}>
              <p style={{ fontSize: '0.875rem', color: '#3b82f6', marginBottom: '0.5rem' }}>
                Feedback:
              </p>
              <p>{result.feedback}</p>
            </div>

            {/* Explanation */}
            {result.explanation && (
              <div style={{ 
                padding: '1rem', 
                background: '#1a2332', 
                borderRadius: '8px',
                marginBottom: '1rem'
              }}>
                <p style={{ fontSize: '0.875rem', color: '#94a3b8', marginBottom: '0.5rem' }}>
                  Explanation:
                </p>
                <p style={{ color: '#e2e8f0' }}>{result.explanation}</p>
              </div>
            )}

            {/* Suggestions */}
            {result.suggestions && result.suggestions.length > 0 && (
              <div>
                <p style={{ fontSize: '0.875rem', color: '#f59e0b', marginBottom: '0.5rem' }}>
                  Suggestions for improvement:
                </p>
                <ul style={{ paddingLeft: '1.5rem', color: '#94a3b8' }}>
                  {result.suggestions.map((s, j) => (
                    <li key={j}>{s}</li>
                  ))}
                </ul>
              </div>
            )}
          </div>
        )
      })}

      <div style={{ display: 'flex', gap: '1rem', justifyContent: 'center', marginTop: '2rem' }}>
        <Link to="/test">
          <button className="btn btn-primary">Take Another Test</button>
        </Link>
        <Link to="/">
          <button className="btn btn-secondary">Back to Dashboard</button>
        </Link>
      </div>
    </div>
  )
}

function getScoreColor(score: number): string {
  if (score >= 80) return '#22c55e'
  if (score >= 60) return '#f59e0b'
  return '#ef4444'
}
