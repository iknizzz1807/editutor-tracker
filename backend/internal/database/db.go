package database

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"math/rand"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type DB struct {
	conn *sql.DB
}

func New(path string) (*DB, error) {
	conn, err := sql.Open("sqlite3", path+"?_foreign_keys=on")
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Test connection
	if err := conn.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return &DB{conn: conn}, nil
}

func (db *DB) Close() error {
	return db.conn.Close()
}

// =============================================================================
// Knowledge CRUD
// =============================================================================

func (db *DB) UpsertKnowledge(k *Knowledge) error {
	variations, _ := json.Marshal(k.PreviousVariations)

	_, err := db.conn.Exec(`
		INSERT INTO knowledge (id, question, answer, language, filepath, times_asked, previous_variations, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			question = excluded.question,
			answer = excluded.answer,
			language = excluded.language,
			filepath = excluded.filepath,
			updated_at = excluded.updated_at
	`, k.ID, k.Question, k.Answer, k.Language, k.Filepath, k.TimesAsked, variations, k.CreatedAt, time.Now())

	return err
}

func (db *DB) GetKnowledge(id string) (*Knowledge, error) {
	row := db.conn.QueryRow(`
		SELECT id, question, answer, language, filepath, times_asked, previous_variations, created_at, updated_at
		FROM knowledge WHERE id = ?
	`, id)

	var k Knowledge
	var variations string
	err := row.Scan(&k.ID, &k.Question, &k.Answer, &k.Language, &k.Filepath, &k.TimesAsked, &variations, &k.CreatedAt, &k.UpdatedAt)
	if err != nil {
		return nil, err
	}

	json.Unmarshal([]byte(variations), &k.PreviousVariations)
	return &k, nil
}

func (db *DB) ListKnowledge(limit, offset int) ([]Knowledge, error) {
	rows, err := db.conn.Query(`
		SELECT id, question, answer, language, filepath, times_asked, previous_variations, created_at, updated_at
		FROM knowledge
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?
	`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []Knowledge
	for rows.Next() {
		var k Knowledge
		var variations string
		if err := rows.Scan(&k.ID, &k.Question, &k.Answer, &k.Language, &k.Filepath, &k.TimesAsked, &variations, &k.CreatedAt, &k.UpdatedAt); err != nil {
			return nil, err
		}
		json.Unmarshal([]byte(variations), &k.PreviousVariations)
		items = append(items, k)
	}

	return items, nil
}

// SelectKnowledgeWeighted selects N knowledge items with weighted random
// Items with lower times_asked have higher probability
func (db *DB) SelectKnowledgeWeighted(n int) ([]Knowledge, error) {
	// Get all knowledge
	rows, err := db.conn.Query(`
		SELECT id, question, answer, language, filepath, times_asked, previous_variations, created_at, updated_at
		FROM knowledge
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var allItems []Knowledge
	for rows.Next() {
		var k Knowledge
		var variations string
		if err := rows.Scan(&k.ID, &k.Question, &k.Answer, &k.Language, &k.Filepath, &k.TimesAsked, &variations, &k.CreatedAt, &k.UpdatedAt); err != nil {
			return nil, err
		}
		json.Unmarshal([]byte(variations), &k.PreviousVariations)
		allItems = append(allItems, k)
	}

	if len(allItems) == 0 {
		return nil, nil
	}

	if n >= len(allItems) {
		return allItems, nil
	}

	// Calculate weights: weight = 1 / (times_asked + 1)
	weights := make([]float64, len(allItems))
	totalWeight := 0.0
	for i, item := range allItems {
		weights[i] = 1.0 / float64(item.TimesAsked+1)
		totalWeight += weights[i]
	}

	// Weighted random selection
	selected := make([]Knowledge, 0, n)
	selectedIdx := make(map[int]bool)

	for len(selected) < n {
		r := rand.Float64() * totalWeight
		cumulative := 0.0

		for i, w := range weights {
			if selectedIdx[i] {
				continue
			}
			cumulative += w
			if r <= cumulative {
				selected = append(selected, allItems[i])
				selectedIdx[i] = true
				totalWeight -= w
				break
			}
		}
	}

	return selected, nil
}

func (db *DB) UpdateKnowledgeAfterTest(id string, questionVariation string) error {
	// Get current knowledge
	k, err := db.GetKnowledge(id)
	if err != nil {
		return err
	}

	// Append variation
	k.PreviousVariations = append(k.PreviousVariations, questionVariation)
	variations, _ := json.Marshal(k.PreviousVariations)

	// Update
	_, err = db.conn.Exec(`
		UPDATE knowledge SET times_asked = times_asked + 1, previous_variations = ?, updated_at = ?
		WHERE id = ?
	`, variations, time.Now(), id)

	return err
}

func (db *DB) GetKnowledgeStats() (*KnowledgeStats, error) {
	stats := &KnowledgeStats{
		ByLanguage: make(map[string]int),
	}

	// Total count
	db.conn.QueryRow(`SELECT COUNT(*) FROM knowledge`).Scan(&stats.Total)

	// By times_asked
	db.conn.QueryRow(`SELECT COUNT(*) FROM knowledge WHERE times_asked = 0`).Scan(&stats.NeverAsked)
	db.conn.QueryRow(`SELECT COUNT(*) FROM knowledge WHERE times_asked = 1`).Scan(&stats.AskedOnce)
	db.conn.QueryRow(`SELECT COUNT(*) FROM knowledge WHERE times_asked > 1`).Scan(&stats.AskedMultiple)

	// By language
	rows, err := db.conn.Query(`SELECT COALESCE(language, 'unknown'), COUNT(*) FROM knowledge GROUP BY language`)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var lang string
			var count int
			rows.Scan(&lang, &count)
			stats.ByLanguage[lang] = count
		}
	}

	return stats, nil
}

// =============================================================================
// Test CRUD
// =============================================================================

func (db *DB) CreateTest(t *Test) error {
	questions, _ := json.Marshal(t.Questions)

	_, err := db.conn.Exec(`
		INSERT INTO tests (id, questions, status, total_score, xp_earned, created_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`, t.ID, questions, t.Status, t.TotalScore, t.XPEarned, t.CreatedAt)

	return err
}

func (db *DB) GetTest(id string) (*Test, error) {
	row := db.conn.QueryRow(`
		SELECT id, questions, answers, results, status, total_score, xp_earned, created_at, submitted_at
		FROM tests WHERE id = ?
	`, id)

	var t Test
	var questionsJSON, answersJSON, resultsJSON sql.NullString
	var submittedAt sql.NullTime

	err := row.Scan(&t.ID, &questionsJSON, &answersJSON, &resultsJSON, &t.Status, &t.TotalScore, &t.XPEarned, &t.CreatedAt, &submittedAt)
	if err != nil {
		return nil, err
	}

	if questionsJSON.Valid {
		json.Unmarshal([]byte(questionsJSON.String), &t.Questions)
	}
	if answersJSON.Valid {
		json.Unmarshal([]byte(answersJSON.String), &t.Answers)
	}
	if resultsJSON.Valid {
		json.Unmarshal([]byte(resultsJSON.String), &t.Results)
	}
	if submittedAt.Valid {
		t.SubmittedAt = &submittedAt.Time
	}

	return &t, nil
}

func (db *DB) UpdateTestWithResults(t *Test) error {
	answers, _ := json.Marshal(t.Answers)
	results, _ := json.Marshal(t.Results)

	_, err := db.conn.Exec(`
		UPDATE tests SET answers = ?, results = ?, status = ?, total_score = ?, xp_earned = ?, submitted_at = ?
		WHERE id = ?
	`, answers, results, t.Status, t.TotalScore, t.XPEarned, t.SubmittedAt, t.ID)

	return err
}

func (db *DB) ListTests(limit int) ([]Test, error) {
	rows, err := db.conn.Query(`
		SELECT id, questions, answers, results, status, total_score, xp_earned, created_at, submitted_at
		FROM tests
		ORDER BY created_at DESC
		LIMIT ?
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tests []Test
	for rows.Next() {
		var t Test
		var questionsJSON, answersJSON, resultsJSON sql.NullString
		var submittedAt sql.NullTime

		if err := rows.Scan(&t.ID, &questionsJSON, &answersJSON, &resultsJSON, &t.Status, &t.TotalScore, &t.XPEarned, &t.CreatedAt, &submittedAt); err != nil {
			return nil, err
		}

		if questionsJSON.Valid {
			json.Unmarshal([]byte(questionsJSON.String), &t.Questions)
		}
		if answersJSON.Valid {
			json.Unmarshal([]byte(answersJSON.String), &t.Answers)
		}
		if resultsJSON.Valid {
			json.Unmarshal([]byte(resultsJSON.String), &t.Results)
		}
		if submittedAt.Valid {
			t.SubmittedAt = &submittedAt.Time
		}

		tests = append(tests, t)
	}

	return tests, nil
}

// =============================================================================
// User Progress
// =============================================================================

func (db *DB) GetProgress() (*UserProgress, error) {
	row := db.conn.QueryRow(`SELECT id, total_xp, level, tests_completed, updated_at FROM user_progress WHERE id = 1`)

	var p UserProgress
	err := row.Scan(&p.ID, &p.TotalXP, &p.Level, &p.TestsCompleted, &p.UpdatedAt)
	if err == sql.ErrNoRows {
		// Initialize progress if not exists
		p = UserProgress{ID: 1, TotalXP: 0, Level: 1, TestsCompleted: 0, UpdatedAt: time.Now()}
		db.conn.Exec(`INSERT INTO user_progress (id, total_xp, level, tests_completed, updated_at) VALUES (1, 0, 1, 0, ?)`, time.Now())
		return &p, nil
	}
	if err != nil {
		return nil, err
	}

	return &p, nil
}

func (db *DB) AddXP(xp int) (*UserProgress, error) {
	p, err := db.GetProgress()
	if err != nil {
		return nil, err
	}

	p.TotalXP += xp
	p.TestsCompleted++
	p.Level = calculateLevel(p.TotalXP)
	p.UpdatedAt = time.Now()

	_, err = db.conn.Exec(`
		UPDATE user_progress SET total_xp = ?, level = ?, tests_completed = ?, updated_at = ?
		WHERE id = 1
	`, p.TotalXP, p.Level, p.TestsCompleted, p.UpdatedAt)

	return p, err
}

// calculateLevel returns level based on XP
// Level thresholds: 1=0, 2=500, 3=1500, 4=3500, 5=7000, 6=12000, ...
func calculateLevel(xp int) int {
	thresholds := []int{0, 500, 1500, 3500, 7000, 12000, 20000, 32000, 50000, 75000, 100000}
	for i := len(thresholds) - 1; i >= 0; i-- {
		if xp >= thresholds[i] {
			return i + 1
		}
	}
	return 1
}
