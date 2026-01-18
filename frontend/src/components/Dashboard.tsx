import { useState, useEffect } from 'react'
import { Link } from 'react-router-dom'
import { api } from '../services/api'

interface Progress {
  total_xp: number
  level: number
  tests_completed: number
  current_level_xp: number
  next_level_xp: number
  xp_in_level: number
  xp_to_next_level: number
}

interface KnowledgeStats {
  total: number
  never_asked: number
  asked_once: number
  asked_multiple: number
}

export default function Dashboard() {
  const [progress, setProgress] = useState<Progress | null>(null)
  const [stats, setStats] = useState<KnowledgeStats | null>(null)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    Promise.all([
      api.getProgress(),
      api.getKnowledgeStats(),
    ]).then(([p, s]) => {
      setProgress(p)
      setStats(s)
      setLoading(false)
    }).catch(err => {
      console.error(err)
      setLoading(false)
    })
  }, [])

  if (loading) {
    return <div className="card">Loading...</div>
  }

  const xpProgress = progress 
    ? (progress.xp_in_level / (progress.next_level_xp - progress.current_level_xp)) * 100
    : 0

  return (
    <div>
      <h1 style={{ marginBottom: '2rem' }}>Dashboard</h1>

      {/* Level Card */}
      <div className="card">
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '1rem' }}>
          <div>
            <h2 style={{ fontSize: '2rem', marginBottom: '0.25rem' }}>Level {progress?.level || 1}</h2>
            <p style={{ color: '#94a3b8' }}>{progress?.total_xp || 0} Total XP</p>
          </div>
          <div style={{ textAlign: 'right' }}>
            <p style={{ color: '#94a3b8', fontSize: '0.875rem' }}>
              {progress?.xp_to_next_level || 0} XP to next level
            </p>
          </div>
        </div>
        
        <div className="progress-bar">
          <div className="progress-fill" style={{ width: `${xpProgress}%` }} />
        </div>
      </div>

      {/* Stats Grid */}
      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(200px, 1fr))', gap: '1rem', marginBottom: '2rem' }}>
        <div className="card" style={{ textAlign: 'center' }}>
          <h3 style={{ fontSize: '2rem', color: '#3b82f6' }}>{progress?.tests_completed || 0}</h3>
          <p style={{ color: '#94a3b8' }}>Tests Completed</p>
        </div>
        
        <div className="card" style={{ textAlign: 'center' }}>
          <h3 style={{ fontSize: '2rem', color: '#22c55e' }}>{stats?.total || 0}</h3>
          <p style={{ color: '#94a3b8' }}>Knowledge Items</p>
        </div>
        
        <div className="card" style={{ textAlign: 'center' }}>
          <h3 style={{ fontSize: '2rem', color: '#f59e0b' }}>{stats?.never_asked || 0}</h3>
          <p style={{ color: '#94a3b8' }}>Never Tested</p>
        </div>
      </div>

      {/* Quick Actions */}
      <div className="card">
        <h3 style={{ marginBottom: '1rem' }}>Quick Actions</h3>
        <div style={{ display: 'flex', gap: '1rem' }}>
          <Link to="/test">
            <button className="btn btn-primary">Start New Test</button>
          </Link>
          <Link to="/knowledge">
            <button className="btn btn-secondary">Browse Knowledge</button>
          </Link>
        </div>
      </div>
    </div>
  )
}
