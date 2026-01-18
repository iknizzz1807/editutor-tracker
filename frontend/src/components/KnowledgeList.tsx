import { useState, useEffect } from 'react'
import { api, Knowledge } from '../services/api'

export default function KnowledgeList() {
  const [knowledge, setKnowledge] = useState<Knowledge[]>([])
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    api.getKnowledge().then(k => {
      setKnowledge(k)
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
      <h1 style={{ marginBottom: '2rem' }}>Knowledge Base</h1>

      {knowledge.length === 0 ? (
        <div className="card" style={{ textAlign: 'center' }}>
          <p style={{ color: '#94a3b8' }}>
            No knowledge items yet. Start using ai-editutor to build your knowledge base!
          </p>
        </div>
      ) : (
        <div>
          <p style={{ color: '#94a3b8', marginBottom: '1rem' }}>
            {knowledge.length} items in your knowledge base
          </p>

          {knowledge.map((item) => (
            <div key={item.id} className="card">
              <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: '0.5rem' }}>
                <div style={{ display: 'flex', gap: '0.5rem' }}>
                  {item.language && (
                    <span className="badge" style={{ background: '#334155' }}>
                      {item.language}
                    </span>
                  )}
                  <span className={`badge ${getTimesAskedBadge(item.times_asked)}`}>
                    Tested {item.times_asked}x
                  </span>
                </div>
                <span style={{ color: '#64748b', fontSize: '0.875rem' }}>
                  {new Date(item.created_at).toLocaleDateString()}
                </span>
              </div>

              <h3 style={{ marginBottom: '0.75rem', color: '#e2e8f0' }}>
                {item.question}
              </h3>

              <p style={{ 
                color: '#94a3b8', 
                fontSize: '0.9rem',
                maxHeight: '100px',
                overflow: 'hidden',
                textOverflow: 'ellipsis'
              }}>
                {item.answer.substring(0, 300)}
                {item.answer.length > 300 && '...'}
              </p>

              {item.filepath && (
                <p style={{ 
                  marginTop: '0.75rem', 
                  fontSize: '0.8rem', 
                  color: '#64748b' 
                }}>
                  From: {item.filepath}
                </p>
              )}
            </div>
          ))}
        </div>
      )}
    </div>
  )
}

function getTimesAskedBadge(times: number): string {
  if (times === 0) return 'badge-warning'
  if (times < 3) return 'badge-success'
  return ''
}
