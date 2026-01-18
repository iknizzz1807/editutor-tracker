package handlers

import (
	"net/http"
	"strconv"

	"editutor-tracker/internal/config"
	"editutor-tracker/internal/database"
	"editutor-tracker/internal/services"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	db          *database.DB
	cfg         *config.Config
	testService *services.TestService
}

func New(db *database.DB, cfg *config.Config) *Handler {
	return &Handler{
		db:          db,
		cfg:         cfg,
		testService: services.NewTestService(db, cfg),
	}
}

// =============================================================================
// Knowledge Handlers
// =============================================================================

func (h *Handler) ListKnowledge(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	knowledge, err := h.db.ListKnowledge(limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, knowledge)
}

func (h *Handler) GetKnowledgeStats(c *gin.Context) {
	stats, err := h.db.GetKnowledgeStats()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// =============================================================================
// Test Handlers
// =============================================================================

func (h *Handler) GenerateTest(c *gin.Context) {
	var req database.GenerateTestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.NumQuestions <= 0 {
		req.NumQuestions = 5
	}
	if req.NumExpansion < 0 {
		req.NumExpansion = 0
	}

	test, err := h.testService.GenerateTest(req.NumQuestions, req.NumExpansion)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, test)
}

func (h *Handler) SubmitTest(c *gin.Context) {
	var req database.SubmitTestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	test, err := h.testService.SubmitTest(req.TestID, req.Answers)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, test)
}

func (h *Handler) GetTestHistory(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	tests, err := h.db.ListTests(limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, tests)
}

func (h *Handler) GetTest(c *gin.Context) {
	id := c.Param("id")

	test, err := h.db.GetTest(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "test not found"})
		return
	}

	c.JSON(http.StatusOK, test)
}

// =============================================================================
// Progress Handlers
// =============================================================================

func (h *Handler) GetProgress(c *gin.Context) {
	progress, err := h.db.GetProgress()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Calculate XP needed for next level
	thresholds := []int{0, 500, 1500, 3500, 7000, 12000, 20000, 32000, 50000, 75000, 100000}
	nextLevelXP := 0
	currentLevelXP := 0

	if progress.Level < len(thresholds) {
		nextLevelXP = thresholds[progress.Level]
		if progress.Level > 0 {
			currentLevelXP = thresholds[progress.Level-1]
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"total_xp":         progress.TotalXP,
		"level":            progress.Level,
		"tests_completed":  progress.TestsCompleted,
		"current_level_xp": currentLevelXP,
		"next_level_xp":    nextLevelXP,
		"xp_in_level":      progress.TotalXP - currentLevelXP,
		"xp_to_next_level": nextLevelXP - progress.TotalXP,
	})
}
