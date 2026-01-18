import { BrowserRouter, Routes, Route, Link, useLocation } from 'react-router-dom'
import Dashboard from './components/Dashboard'
import TestGenerator from './components/TestGenerator'
import TestTaker from './components/TestTaker'
import TestHistory from './components/TestHistory'
import KnowledgeList from './components/KnowledgeList'

function NavBar() {
  const location = useLocation()
  
  const isActive = (path: string) => location.pathname === path
  
  return (
    <nav style={{
      background: '#1e293b',
      padding: '1rem 2rem',
      display: 'flex',
      gap: '2rem',
      alignItems: 'center',
    }}>
      <Link to="/" style={{
        fontSize: '1.25rem',
        fontWeight: 'bold',
        color: '#3b82f6',
        textDecoration: 'none',
      }}>
        EduTutor Tracker
      </Link>
      
      <div style={{ display: 'flex', gap: '1rem' }}>
        {[
          { path: '/', label: 'Dashboard' },
          { path: '/test', label: 'New Test' },
          { path: '/history', label: 'History' },
          { path: '/knowledge', label: 'Knowledge' },
        ].map(({ path, label }) => (
          <Link
            key={path}
            to={path}
            style={{
              color: isActive(path) ? '#3b82f6' : '#94a3b8',
              textDecoration: 'none',
              padding: '0.5rem 1rem',
              borderRadius: '8px',
              background: isActive(path) ? 'rgba(59, 130, 246, 0.1)' : 'transparent',
            }}
          >
            {label}
          </Link>
        ))}
      </div>
    </nav>
  )
}

function App() {
  return (
    <BrowserRouter>
      <div style={{ minHeight: '100vh' }}>
        <NavBar />
        <main className="container">
          <Routes>
            <Route path="/" element={<Dashboard />} />
            <Route path="/test" element={<TestGenerator />} />
            <Route path="/test/:id" element={<TestTaker />} />
            <Route path="/history" element={<TestHistory />} />
            <Route path="/knowledge" element={<KnowledgeList />} />
          </Routes>
        </main>
      </div>
    </BrowserRouter>
  )
}

export default App
