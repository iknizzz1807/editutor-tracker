package database

import "time"

// Knowledge represents a Q&A entry from ai-editutor
type Knowledge struct {
	ID                 string    `json:"id"`
	Question           string    `json:"question"`
	Answer             string    `json:"answer"`
	Language           string    `json:"language,omitempty"`
	Filepath           string    `json:"filepath,omitempty"`
	TimesAsked         int       `json:"times_asked"`
	PreviousVariations []string  `json:"previous_variations"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

// Test represents a generated test
type Test struct {
	ID          string         `json:"id"`
	Questions   []TestQuestion `json:"questions"`
	Answers     []TestAnswer   `json:"answers,omitempty"`
	Results     *TestResults   `json:"results,omitempty"`
	TotalScore  float64        `json:"total_score"`
	XPEarned    int            `json:"xp_earned"`
	Status      string         `json:"status"` // "pending", "submitted", "graded"
	CreatedAt   time.Time      `json:"created_at"`
	SubmittedAt *time.Time     `json:"submitted_at,omitempty"`
}

// TestQuestion represents a single question in a test
type TestQuestion struct {
	Index          int      `json:"index"`
	KnowledgeID    string   `json:"knowledge_id,omitempty"` // Empty for expansion questions
	IsExpansion    bool     `json:"is_expansion"`
	Type           string   `json:"type"` // "multiple_choice", "essay"
	Question       string   `json:"question"`
	Options        []string `json:"options,omitempty"` // For multiple choice
	SourceQuestion string   `json:"source_question,omitempty"`
	SourceAnswer   string   `json:"source_answer,omitempty"`
	TimesAsked     int      `json:"times_asked"`
}

// TestAnswer represents user's answer to a question
type TestAnswer struct {
	Index  int    `json:"index"`
	Answer string `json:"answer"`
}

// TestResults represents grading results from LLM
type TestResults struct {
	Questions []QuestionResult `json:"questions"`
	Summary   string           `json:"summary"`
	TotalXP   int              `json:"total_xp"`
}

// QuestionResult represents grading for a single question
type QuestionResult struct {
	Index       int      `json:"index"`
	Score       float64  `json:"score"` // 0.0 - 1.0
	IsCorrect   bool     `json:"is_correct"`
	Feedback    string   `json:"feedback"`
	Explanation string   `json:"explanation,omitempty"`
	Suggestions []string `json:"suggestions,omitempty"`
	XPEarned    int      `json:"xp_earned"`
}

// UserProgress represents user's overall progress
type UserProgress struct {
	ID             int       `json:"id"`
	TotalXP        int       `json:"total_xp"`
	Level          int       `json:"level"`
	TestsCompleted int       `json:"tests_completed"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// KnowledgeStats represents statistics about knowledge base
type KnowledgeStats struct {
	Total         int            `json:"total"`
	NeverAsked    int            `json:"never_asked"`
	AskedOnce     int            `json:"asked_once"`
	AskedMultiple int            `json:"asked_multiple"`
	ByLanguage    map[string]int `json:"by_language"`
}

// GenerateTestRequest represents request to generate a test
type GenerateTestRequest struct {
	NumQuestions int `json:"num_questions"` // N questions from knowledge
	NumExpansion int `json:"num_expansion"` // M expansion questions
}

// SubmitTestRequest represents request to submit test answers
type SubmitTestRequest struct {
	TestID  string       `json:"test_id"`
	Answers []TestAnswer `json:"answers"`
}
