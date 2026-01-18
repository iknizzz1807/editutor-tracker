package watcher

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"editutor-tracker/internal/database"

	"github.com/fsnotify/fsnotify"
)

// Watcher watches for changes in knowledge JSON files
type Watcher struct {
	path    string
	db      *database.DB
	watcher *fsnotify.Watcher
	done    chan bool
}

// New creates a new file watcher
func New(path string, db *database.DB) (*Watcher, error) {
	w, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}

	return &Watcher{
		path:    path,
		db:      db,
		watcher: w,
		done:    make(chan bool),
	}, nil
}

// Start begins watching for file changes
func (w *Watcher) Start() {
	err := w.watcher.Add(w.path)
	if err != nil {
		log.Printf("Warning: Failed to watch directory %s: %v", w.path, err)
		return
	}

	log.Printf("Watching for changes in: %s", w.path)

	for {
		select {
		case event, ok := <-w.watcher.Events:
			if !ok {
				return
			}

			// Only handle JSON files
			if !strings.HasSuffix(event.Name, ".json") {
				continue
			}

			if event.Op&fsnotify.Write == fsnotify.Write || event.Op&fsnotify.Create == fsnotify.Create {
				log.Printf("File changed: %s", event.Name)
				w.importFile(event.Name)
			}

		case err, ok := <-w.watcher.Errors:
			if !ok {
				return
			}
			log.Printf("Watcher error: %v", err)

		case <-w.done:
			return
		}
	}
}

// Stop stops the watcher
func (w *Watcher) Stop() {
	close(w.done)
	w.watcher.Close()
}

// ImportAll imports all existing JSON files
func (w *Watcher) ImportAll() error {
	files, err := filepath.Glob(filepath.Join(w.path, "*.json"))
	if err != nil {
		return err
	}

	imported := 0
	for _, file := range files {
		if err := w.importFile(file); err != nil {
			log.Printf("Failed to import %s: %v", file, err)
		} else {
			imported++
		}
	}

	log.Printf("Imported %d knowledge files", imported)
	return nil
}

// importFile imports a single JSON file
func (w *Watcher) importFile(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	// Try to parse as array first (ai-editutor format)
	var entries []knowledgeEntry
	if err := json.Unmarshal(data, &entries); err != nil {
		// Try as single entry
		var entry knowledgeEntry
		if err := json.Unmarshal(data, &entry); err != nil {
			return err
		}
		entries = []knowledgeEntry{entry}
	}

	for _, entry := range entries {
		k := &database.Knowledge{
			ID:                 entry.ID,
			Question:           entry.Question,
			Answer:             entry.Answer,
			Language:           entry.Language,
			Filepath:           entry.Filepath,
			TimesAsked:         0,
			PreviousVariations: []string{},
			CreatedAt:          parseTimestamp(entry.Timestamp),
			UpdatedAt:          time.Now(),
		}

		if err := w.db.UpsertKnowledge(k); err != nil {
			log.Printf("Failed to upsert knowledge %s: %v", k.ID, err)
		}
	}

	return nil
}

// knowledgeEntry represents the JSON format from ai-editutor
type knowledgeEntry struct {
	ID        string   `json:"id"`
	Timestamp int64    `json:"timestamp"`
	Mode      string   `json:"mode"`
	Question  string   `json:"question"`
	Answer    string   `json:"answer"`
	Language  string   `json:"language"`
	Filepath  string   `json:"filepath"`
	Tags      []string `json:"tags"`
}

func parseTimestamp(ts int64) time.Time {
	if ts == 0 {
		return time.Now()
	}
	return time.Unix(ts, 0)
}
