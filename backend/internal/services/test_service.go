package services

import (
	"fmt"
	"math"
	"time"

	"editutor-tracker/internal/config"
	"editutor-tracker/internal/database"
	"editutor-tracker/internal/llm"

	"github.com/google/uuid"
)

type TestService struct {
	db        *database.DB
	llmClient *llm.Client
}

func NewTestService(db *database.DB, cfg *config.Config) *TestService {
	return &TestService{
		db:        db,
		llmClient: llm.NewClient(cfg.GeminiAPIKey, cfg.GeminiModel),
	}
}

// GenerateTest creates a new test with N questions from knowledge + M expansion questions
func (s *TestService) GenerateTest(numQuestions, numExpansion int) (*database.Test, error) {
	// Select knowledge with weighted random
	knowledge, err := s.db.SelectKnowledgeWeighted(numQuestions)
	if err != nil {
		return nil, fmt.Errorf("failed to select knowledge: %w", err)
	}

	if len(knowledge) == 0 {
		return nil, fmt.Errorf("no knowledge available")
	}

	// Build prompt for LLM
	knowledgeForTest := make([]llm.KnowledgeForTest, len(knowledge))
	for i, k := range knowledge {
		knowledgeForTest[i] = llm.KnowledgeForTest{
			ID:                 k.ID,
			Question:           k.Question,
			Answer:             k.Answer,
			TimesAsked:         k.TimesAsked,
			PreviousVariations: k.PreviousVariations,
		}
	}

	userPrompt := llm.BuildGenerateTestPrompt(knowledgeForTest, len(knowledge), numExpansion)

	// Call LLM to generate test
	var result struct {
		Questions []database.TestQuestion `json:"questions"`
	}

	if err := s.llmClient.QueryJSON(llm.GenerateTestSystemPrompt, userPrompt, &result); err != nil {
		return nil, fmt.Errorf("failed to generate test: %w", err)
	}

	// Add source info to questions
	knowledgeMap := make(map[string]database.Knowledge)
	for _, k := range knowledge {
		knowledgeMap[k.ID] = k
	}

	for i := range result.Questions {
		q := &result.Questions[i]
		q.Index = i
		if k, ok := knowledgeMap[q.KnowledgeID]; ok {
			q.SourceQuestion = k.Question
			q.SourceAnswer = k.Answer
			q.TimesAsked = k.TimesAsked
		}
	}

	// Create test record
	test := &database.Test{
		ID:        uuid.New().String(),
		Questions: result.Questions,
		Status:    "pending",
		CreatedAt: time.Now(),
	}

	if err := s.db.CreateTest(test); err != nil {
		return nil, fmt.Errorf("failed to save test: %w", err)
	}

	return test, nil
}

// SubmitTest grades a test and calculates XP
func (s *TestService) SubmitTest(testID string, answers []database.TestAnswer) (*database.Test, error) {
	// Get test
	test, err := s.db.GetTest(testID)
	if err != nil {
		return nil, fmt.Errorf("test not found: %w", err)
	}

	if test.Status != "pending" {
		return nil, fmt.Errorf("test already submitted")
	}

	// Build grading prompt
	questionsForGrade := make([]llm.TestQuestionForGrade, len(test.Questions))
	for i, q := range test.Questions {
		questionsForGrade[i] = llm.TestQuestionForGrade{
			Type:           q.Type,
			Question:       q.Question,
			Options:        q.Options,
			SourceQuestion: q.SourceQuestion,
			SourceAnswer:   q.SourceAnswer,
		}
	}

	answersForGrade := make([]llm.AnswerForGrade, len(answers))
	for i, a := range answers {
		answersForGrade[i] = llm.AnswerForGrade{
			Index:  a.Index,
			Answer: a.Answer,
		}
	}

	userPrompt := llm.BuildGradeTestPrompt(questionsForGrade, answersForGrade)

	// Call LLM to grade
	var gradeResult database.TestResults
	if err := s.llmClient.QueryJSON(llm.GradeTestSystemPrompt, userPrompt, &gradeResult); err != nil {
		return nil, fmt.Errorf("failed to grade test: %w", err)
	}

	// Calculate XP for each question
	totalXP := 0
	totalScore := 0.0

	for i := range gradeResult.Questions {
		qr := &gradeResult.Questions[i]
		q := test.Questions[i]

		xp := s.calculateXP(q, qr.Score)
		qr.XPEarned = xp
		totalXP += xp
		totalScore += qr.Score
	}

	gradeResult.TotalXP = totalXP

	// Update test
	now := time.Now()
	test.Answers = answers
	test.Results = &gradeResult
	test.Status = "graded"
	test.TotalScore = totalScore / float64(len(test.Questions))
	test.XPEarned = totalXP
	test.SubmittedAt = &now

	if err := s.db.UpdateTestWithResults(test); err != nil {
		return nil, fmt.Errorf("failed to save results: %w", err)
	}

	// Update knowledge times_asked
	for i, q := range test.Questions {
		if q.KnowledgeID != "" {
			variation := gradeResult.Questions[i].Feedback // Use feedback as variation record
			s.db.UpdateKnowledgeAfterTest(q.KnowledgeID, test.Questions[i].Question)
			_ = variation // Logged in UpdateKnowledgeAfterTest
		}
	}

	// Update user progress
	s.db.AddXP(totalXP)

	return test, nil
}

// calculateXP calculates XP for a single question
func (s *TestService) calculateXP(q database.TestQuestion, score float64) int {
	baseXP := 100.0

	// Diminishing returns for repeated questions
	// times=0 -> 1.0, times=1 -> 0.9, times=5 -> 0.5, times=10+ -> 0.3
	repeatMultiplier := math.Max(0.3, 1.0-float64(q.TimesAsked)*0.1)

	// Bonus for expansion questions
	expansionBonus := 1.0
	if q.IsExpansion {
		expansionBonus = 1.5
	}

	xp := baseXP * score * repeatMultiplier * expansionBonus

	return int(math.Round(xp))
}
