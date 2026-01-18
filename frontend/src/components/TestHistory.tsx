import { useState, useEffect } from 'react'
import { Link } from 'react-router-dom'
import { api, Test } from '../services/api'

export default function TestHistory() {
  const [tests, setTests] = useState<Test[]>([])
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    api.getTestHistory().then(t => {
      setTests(t)
      setLoading(false)
    }).catch(err => {
      console.error(err)
      setLoading(false)
    })
  }, [])

  if (loading) {
    return <div className="card">Loading...</div>
  }

  return (
    <div>
      <h1 style={{ marginBottom: '2rem' }}>Test History</h1>

      {tests.length === 0 ? (
        <div className="card" style={{ textAlign: 'center' }}>
          <p style={{ color: '#94a3b8', marginBottom: '1rem' }}>No tests taken yet</p>
          <Link to="/test">
            <button className="btn btn-primary">Take Your First Test</button>
          </Link>
        </div>
      ) : (
        <div>
          {tests.map((test) => (
            <Link 
              key={test.id} 
              to={`/test/${test.id}`}
              style={{ textDecoration: 'none' }}
            >
              <div className="card" style={{ 
                cursor: 'pointer',
                transition: 'transform 0.2s',
              }}>
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                  <div>
                    <h3 style={{ marginBottom: '0.5rem' }}>
                      {test.questions.length} Questions
                    </h3>
                    <p style={{ color: '#94a3b8', fontSize: '0.875rem' }}>
                      {new Date(test.created_at).toLocaleDateString()} at{' '}
                      {new Date(test.created_at).toLocaleTimeString()}
                    </p>
                  </div>
                  
                  <div style={{ display: 'flex', gap: '1rem', alignItems: 'center' }}>
                    {test.status === 'graded' ? (
                      <>
                        <div style={{ textAlign: 'right' }}>
                          <p style={{ 
                            fontSize: '1.5rem', 
                            fontWeight: 'bold',
                            color: getScoreColor(test.total_score * 100)
                          }}>
                            {(test.total_score * 100).toFixed(0)}%
                          </p>
                          <p style={{ color: '#94a3b8', fontSize: '0.875rem' }}>
                            +{test.xp_earned} XP
                          </p>
                        </div>
                      </>
                    ) : (
                      <span className="badge badge-warning">Pending</span>
                    )}
                  </div>
                </div>
              </div>
            </Link>
          ))}
        </div>
      )}
    </div>
  )
}

function getScoreColor(score: number): string {
  if (score >= 80) return '#22c55e'
  if (score >= 60) return '#f59e0b'
  return '#ef4444'
}
