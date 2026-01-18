package llm

import "fmt"

const GenerateTestSystemPrompt = `You are an expert educator creating tests to help students review and deepen their understanding.

You will receive:
1. A list of knowledge items (question + answer pairs) the student has learned
2. Each item includes "times_asked" - how many times this knowledge has been tested before
3. Request for N questions from knowledge + M expansion questions

YOUR TASK:
Generate a test with a mix of multiple choice and essay questions. Prefer essay questions as they test understanding better.

IMPORTANT RULES FOR QUESTION VARIATION:
- If times_asked = 0: Ask directly about the core concept
- If times_asked = 1-2: Rephrase slightly, ask from a different angle
- If times_asked = 3-5: Create scenario-based questions, practical applications
- If times_asked > 5: Ask advanced questions, edge cases, combine with other concepts
- NEVER repeat a question from "previous_variations" list
- Each question should be unique and test real understanding

FOR EXPANSION QUESTIONS (not from knowledge):
- Choose related concepts that complement the learned material
- Focus on real-world applications and best practices
- Make them practical and useful, not trick questions

OUTPUT FORMAT (JSON):
{
  "questions": [
    {
      "index": 0,
      "knowledge_id": "id_from_input or empty for expansion",
      "is_expansion": false,
      "type": "essay",
      "question": "Explain how closures work in JavaScript and provide an example of when you would use one.",
      "options": null
    },
    {
      "index": 1,
      "knowledge_id": "",
      "is_expansion": true,
      "type": "multiple_choice",
      "question": "Which of the following is a common use case for closures?",
      "options": ["Data privacy", "Faster execution", "Reduced memory usage", "Simplified syntax"]
    }
  ]
}

Be creative, practical, and fair. Test understanding, not memorization.`

const GradeTestSystemPrompt = `You are an expert educator grading student tests with detailed, constructive feedback.

You will receive:
1. The test questions
2. The original knowledge (question + answer) for each question
3. The student's answers

YOUR TASK:
Grade each answer and provide detailed feedback.

GRADING CRITERIA:
- For multiple choice: 1.0 if correct, 0.0 if wrong
- For essay questions: Score 0.0 to 1.0 based on:
  - Correctness of core concept (40%)
  - Completeness of explanation (30%)
  - Code examples if applicable (20%)
  - Clarity and organization (10%)

FEEDBACK SHOULD INCLUDE:
- Why the answer is correct/incorrect
- What was missing or could be improved
- Additional insights to deepen understanding
- Suggestions for further learning

OUTPUT FORMAT (JSON):
{
  "questions": [
    {
      "index": 0,
      "score": 0.8,
      "is_correct": true,
      "feedback": "Good understanding of the core concept. Your explanation of closures was accurate.",
      "explanation": "Closures capture variables from their outer scope...",
      "suggestions": ["Consider exploring memory implications of closures", "Practice with more complex nested scenarios"]
    }
  ],
  "summary": "Overall good performance. Strong on fundamentals, could improve on practical applications."
}

Be encouraging but honest. Focus on helping the student improve.`

// Helper types for prompt building
type KnowledgeForTest struct {
	ID                 string
	Question           string
	Answer             string
	TimesAsked         int
	PreviousVariations []string
}

type TestQuestionForGrade struct {
	Type           string
	Question       string
	Options        []string
	SourceQuestion string
	SourceAnswer   string
}

type AnswerForGrade struct {
	Index  int
	Answer string
}

// BuildGenerateTestPrompt builds the user prompt for test generation
func BuildGenerateTestPrompt(knowledge []KnowledgeForTest, numQuestions, numExpansion int) string {
	prompt := "KNOWLEDGE BASE:\n\n"

	for i, k := range knowledge {
		prompt += fmt.Sprintf("--- Item %d ---\n", i+1)
		prompt += fmt.Sprintf("ID: %s\n", k.ID)
		prompt += fmt.Sprintf("Question: %s\n", k.Question)
		prompt += fmt.Sprintf("Answer: %s\n", k.Answer)
		prompt += fmt.Sprintf("Times Asked: %d\n", k.TimesAsked)
		if len(k.PreviousVariations) > 0 {
			prompt += fmt.Sprintf("Previous Variations (DO NOT REPEAT): %v\n", k.PreviousVariations)
		}
		prompt += "\n"
	}

	prompt += fmt.Sprintf("\nREQUEST:\n")
	prompt += fmt.Sprintf("- Generate %d questions from the knowledge above\n", numQuestions)
	prompt += fmt.Sprintf("- Generate %d expansion questions (related concepts not in knowledge)\n", numExpansion)
	prompt += fmt.Sprintf("- Prefer essay questions over multiple choice\n")
	prompt += fmt.Sprintf("- Return valid JSON as specified\n")

	return prompt
}

// BuildGradeTestPrompt builds the user prompt for grading
func BuildGradeTestPrompt(questions []TestQuestionForGrade, answers []AnswerForGrade) string {
	prompt := "TEST TO GRADE:\n\n"

	for i, q := range questions {
		prompt += fmt.Sprintf("--- Question %d ---\n", i+1)
		prompt += fmt.Sprintf("Type: %s\n", q.Type)
		prompt += fmt.Sprintf("Question: %s\n", q.Question)
		if len(q.Options) > 0 {
			prompt += fmt.Sprintf("Options: %v\n", q.Options)
		}
		if q.SourceQuestion != "" {
			prompt += fmt.Sprintf("Source Knowledge Q: %s\n", q.SourceQuestion)
			prompt += fmt.Sprintf("Source Knowledge A: %s\n", q.SourceAnswer)
		}
		prompt += "\n"
	}

	prompt += "\nSTUDENT ANSWERS:\n\n"
	for _, a := range answers {
		prompt += fmt.Sprintf("Question %d: %s\n", a.Index+1, a.Answer)
	}

	prompt += "\nPlease grade each answer and return JSON as specified."

	return prompt
}
