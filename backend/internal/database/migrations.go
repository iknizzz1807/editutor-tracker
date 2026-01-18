package database

func (db *DB) Migrate() error {
	schema := `
	CREATE TABLE IF NOT EXISTS knowledge (
		id TEXT PRIMARY KEY,
		question TEXT NOT NULL,
		answer TEXT NOT NULL,
		language TEXT,
		filepath TEXT,
		times_asked INTEGER DEFAULT 0,
		previous_variations TEXT DEFAULT '[]',
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	);

	CREATE TABLE IF NOT EXISTS tests (
		id TEXT PRIMARY KEY,
		questions TEXT NOT NULL,
		answers TEXT,
		results TEXT,
		status TEXT NOT NULL DEFAULT 'pending',
		total_score REAL DEFAULT 0,
		xp_earned INTEGER DEFAULT 0,
		created_at DATETIME NOT NULL,
		submitted_at DATETIME
	);

	CREATE TABLE IF NOT EXISTS user_progress (
		id INTEGER PRIMARY KEY DEFAULT 1,
		total_xp INTEGER DEFAULT 0,
		level INTEGER DEFAULT 1,
		tests_completed INTEGER DEFAULT 0,
		updated_at DATETIME NOT NULL
	);

	CREATE INDEX IF NOT EXISTS idx_knowledge_times_asked ON knowledge(times_asked);
	CREATE INDEX IF NOT EXISTS idx_knowledge_language ON knowledge(language);
	CREATE INDEX IF NOT EXISTS idx_tests_status ON tests(status);
	CREATE INDEX IF NOT EXISTS idx_tests_created_at ON tests(created_at);
	`

	_, err := db.conn.Exec(schema)
	return err
}
