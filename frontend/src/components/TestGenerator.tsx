import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { api } from '../services/api'

export default function TestGenerator() {
  const [numQuestions, setNumQuestions] = useState(5)
  const [numExpansion, setNumExpansion] = useState(2)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const navigate = useNavigate()

  const handleGenerate = async () => {
    setLoading(true)
    setError('')
    
    try {
      const test = await api.generateTest(numQuestions, numExpansion)
      navigate(`/test/${test.id}`)
    } catch (err: any) {
      setError(err.message || 'Failed to generate test')
      setLoading(false)
    }
  }

  return (
    <div>
      <h1 style={{ marginBottom: '2rem' }}>Generate New Test</h1>

      <div className="card">
        <div style={{ marginBottom: '1.5rem' }}>
          <label style={{ display: 'block', marginBottom: '0.5rem', color: '#94a3b8' }}>
            Questions from Knowledge Base
          </label>
          <input
            type="number"
            min="1"
            max="20"
            value={numQuestions}
            onChange={(e) => setNumQuestions(parseInt(e.target.value) || 1)}
            style={{ maxWidth: '200px' }}
          />
          <p style={{ fontSize: '0.875rem', color: '#64748b', marginTop: '0.5rem' }}>
            These questions test what you've learned
          </p>
        </div>

        <div style={{ marginBottom: '1.5rem' }}>
          <label style={{ display: 'block', marginBottom: '0.5rem', color: '#94a3b8' }}>
            Expansion Questions (Related Topics)
          </label>
          <input
            type="number"
            min="0"
            max="10"
            value={numExpansion}
            onChange={(e) => setNumExpansion(parseInt(e.target.value) || 0)}
            style={{ maxWidth: '200px' }}
          />
          <p style={{ fontSize: '0.875rem', color: '#64748b', marginTop: '0.5rem' }}>
            Bonus questions to expand your knowledge (1.5x XP)
          </p>
        </div>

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

        <button 
          className="btn btn-primary" 
          onClick={handleGenerate}
          disabled={loading}
          style={{ opacity: loading ? 0.7 : 1 }}
        >
          {loading ? 'Generating...' : 'Generate Test'}
        </button>
      </div>

      <div className="card" style={{ background: '#1a2332' }}>
        <h3 style={{ marginBottom: '1rem' }}>How it works</h3>
        <ul style={{ color: '#94a3b8', paddingLeft: '1.5rem' }}>
          <li style={{ marginBottom: '0.5rem' }}>
            Questions are selected from your knowledge base with weighted randomness
          </li>
          <li style={{ marginBottom: '0.5rem' }}>
            Topics you haven't reviewed recently are prioritized
          </li>
          <li style={{ marginBottom: '0.5rem' }}>
            Each time a topic is tested, questions become more challenging
          </li>
          <li style={{ marginBottom: '0.5rem' }}>
            Expansion questions cover related concepts you might not know
          </li>
        </ul>
      </div>
    </div>
  )
}
