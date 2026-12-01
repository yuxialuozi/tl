package game

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const progressVersion = 1

var reviewIntervals = []time.Duration{
	10 * time.Minute,
	24 * time.Hour,
	3 * 24 * time.Hour,
	7 * 24 * time.Hour,
	14 * 24 * time.Hour,
	30 * 24 * time.Hour,
	60 * 24 * time.Hour,
	120 * 24 * time.Hour,
	240 * 24 * time.Hour,
}

type progressData struct {
	Version int                      `json:"version"`
	Books   map[string]*bookProgress `json:"books"`
}

type bookProgress struct {
	Words       map[string]*wordProgress    `json:"words"`
	Monsters    map[string]*monsterProgress `json:"monsters"`
	Raids       int                         `json:"raids"`
	Victories   int                         `json:"victories"`
	Defeats     int                         `json:"defeats"`
	LastOutcome string                      `json:"last_outcome"`
	LastPlayed  time.Time                   `json:"last_played"`
}

type wordProgress struct {
	Seen          int       `json:"seen"`
	Correct       int       `json:"correct"`
	Wrong         int       `json:"wrong"`
	Streak        int       `json:"streak"`
	BestStreak    int       `json:"best_streak"`
	Lapses        int       `json:"lapses"`
	IntervalIndex int       `json:"interval_index"`
	Due           time.Time `json:"due"`
	LastSeen      time.Time `json:"last_seen"`
}

type monsterProgress struct {
	Encounters int       `json:"encounters"`
	Kills      int       `json:"kills"`
	FirstSeen  time.Time `json:"first_seen"`
	LastSeen   time.Time `json:"last_seen"`
}

type bookStats struct {
	Total    int
	Seen     int
	Due      int
	Mastered int
}

type runHistory struct {
	Raids       int
	Victories   int
	Defeats     int
	LastOutcome runOutcome
	LastPlayed  time.Time
}

func newProgressData() *progressData {
	return &progressData{
		Version: progressVersion,
		Books:   map[string]*bookProgress{},
	}
}

// DefaultProgressPath returns the local JSON file used for vocabulary memory.
func DefaultProgressPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("find configuration directory: %w", err)
	}
	return filepath.Join(dir, "tl", "progress.json"), nil
}

func loadProgress(path string) (*progressData, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return newProgressData(), nil
	}
	if err != nil {
		return nil, fmt.Errorf("read progress %s: %w", path, err)
	}

	progress := newProgressData()
	if err := json.Unmarshal(data, progress); err != nil {
		return nil, fmt.Errorf("parse progress %s: %w", path, err)
	}
	if progress.Version > progressVersion {
		return nil, fmt.Errorf("progress version %d is newer than supported version %d", progress.Version, progressVersion)
	}
	progress.Version = progressVersion
	normalizeProgress(progress)
	return progress, nil
}

func saveProgress(path string, progress *progressData) error {
	if path == "" {
		return nil
	}
	normalizeProgress(progress)
	data, err := json.MarshalIndent(progress, "", "  ")
	if err != nil {
		return fmt.Errorf("encode progress: %w", err)
	}
	data = append(data, '\n')

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create progress directory: %w", err)
	}
	file, err := os.CreateTemp(dir, ".progress-*.tmp")
	if err != nil {
		return fmt.Errorf("create progress file: %w", err)
	}
	tempPath := file.Name()
	defer os.Remove(tempPath)

	if err := file.Chmod(0o600); err != nil {
		file.Close()
		return fmt.Errorf("secure progress file: %w", err)
	}
	if _, err := file.Write(data); err != nil {
		file.Close()
		return fmt.Errorf("write progress: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close progress: %w", err)
	}
	if err := os.Rename(tempPath, path); err != nil {
		return fmt.Errorf("replace progress: %w", err)
	}
	return nil
}

func normalizeProgress(progress *progressData) {
	if progress.Books == nil {
		progress.Books = map[string]*bookProgress{}
	}
	for id, book := range progress.Books {
		if book == nil {
			book = &bookProgress{}
			progress.Books[id] = book
		}
		if book.Words == nil {
			book.Words = map[string]*wordProgress{}
		}
		if book.Monsters == nil {
			book.Monsters = map[string]*monsterProgress{}
		}
		for term, word := range book.Words {
			if word == nil {
				delete(book.Words, term)
			}
		}
		for kind, monster := range book.Monsters {
			if monster == nil {
				delete(book.Monsters, kind)
			}
		}
	}
}

func (p *progressData) book(id string) *bookProgress {
	normalizeProgress(p)
	book := p.Books[id]
	if book == nil {
		book = &bookProgress{
			Words:    map[string]*wordProgress{},
			Monsters: map[string]*monsterProgress{},
		}
		p.Books[id] = book
	}
	return book
}

func (p *progressData) word(bookID, term string) *wordProgress {
	book := p.book(bookID)
	term = strings.ToLower(strings.TrimSpace(term))
	word := book.Words[term]
	if word == nil {
		word = &wordProgress{}
		book.Words[term] = word
	}
	return word
}

func (p *progressData) storedWord(bookID, term string) *wordProgress {
	if p == nil || p.Books == nil {
		return nil
	}
	book := p.Books[bookID]
	if book == nil || book.Words == nil {
		return nil
	}
	return book.Words[strings.ToLower(strings.TrimSpace(term))]
}

func (p *progressData) recordSeen(bookID string, word Word, now time.Time) {
	if p == nil {
		return
	}
	entry := p.word(bookID, word.Term)
	entry.Seen++
	entry.LastSeen = now
}

func (p *progressData) recordAnswer(bookID, term string, correct bool, now time.Time) *wordProgress {
	if p == nil {
		return &wordProgress{}
	}
	entry := p.word(bookID, term)
	entry.LastSeen = now
	if correct {
		entry.Correct++
		entry.Streak++
		entry.BestStreak = max(entry.BestStreak, entry.Streak)
		entry.IntervalIndex = min(len(reviewIntervals)-1, entry.Streak-1)
		entry.Due = now.Add(reviewIntervals[entry.IntervalIndex])
		return entry
	}

	entry.Wrong++
	entry.Lapses++
	entry.Streak = 0
	entry.IntervalIndex = 0
	entry.Due = now.Add(2 * time.Minute)
	return entry
}

func (p *progressData) recordMonster(bookID, monsterID string, kill bool, now time.Time) {
	if p == nil {
		return
	}
	book := p.book(bookID)
	entry := book.Monsters[monsterID]
	if entry == nil {
		entry = &monsterProgress{FirstSeen: now}
		book.Monsters[monsterID] = entry
	}
	entry.Encounters++
	entry.LastSeen = now
	if kill {
		entry.Kills++
	}
}

func (p *progressData) recordRun(bookID string, outcome runOutcome, now time.Time) {
	if p == nil {
		return
	}
	book := p.book(bookID)
	book.Raids++
	if outcome == outcomeVictory {
		book.Victories++
	} else {
		book.Defeats++
	}
	book.LastOutcome = string(outcome)
	book.LastPlayed = now
}

func (p *progressData) history(bookID string) runHistory {
	if p == nil || p.Books == nil {
		return runHistory{}
	}
	book := p.Books[bookID]
	if book == nil {
		return runHistory{}
	}
	return runHistory{
		Raids:       book.Raids,
		Victories:   book.Victories,
		Defeats:     book.Defeats,
		LastOutcome: runOutcome(book.LastOutcome),
		LastPlayed:  book.LastPlayed,
	}
}

func (p *progressData) storedMonster(bookID, monsterID string) *monsterProgress {
	if p == nil || p.Books == nil {
		return nil
	}
	book := p.Books[bookID]
	if book == nil || book.Monsters == nil {
		return nil
	}
	return book.Monsters[monsterID]
}

func (p *progressData) stats(book Wordbook, now time.Time) bookStats {
	stats := bookStats{Total: len(book.Words)}
	for _, word := range book.Words {
		entry := p.storedWord(book.ID, word.Term)
		if entry == nil || entry.Seen == 0 {
			continue
		}
		stats.Seen++
		if isMastered(entry) {
			stats.Mastered++
		}
		if isDue(entry, now) {
			stats.Due++
		}
	}
	return stats
}

func (p *progressData) reviewWords(book Wordbook, now time.Time) []Word {
	words := make([]Word, 0, len(book.Words))
	for _, word := range book.Words {
		entry := p.storedWord(book.ID, word.Term)
		if entry == nil || entry.Seen == 0 {
			continue
		}
		if isDue(entry, now) || (entry.Wrong > 0 && entry.Streak < 3) {
			words = append(words, word)
		}
	}
	sort.SliceStable(words, func(i, j int) bool {
		left := p.storedWord(book.ID, words[i].Term)
		right := p.storedWord(book.ID, words[j].Term)
		if left.Due.Equal(right.Due) {
			return left.Wrong > right.Wrong
		}
		return left.Due.Before(right.Due)
	})
	return words
}

func (p *progressData) reviewCount(book Wordbook, now time.Time) int {
	return len(p.reviewWords(book, now))
}

func (p *progressData) dueWords(book Wordbook, now time.Time) []Word {
	words := make([]Word, 0, len(book.Words))
	for _, word := range book.Words {
		entry := p.storedWord(book.ID, word.Term)
		if entry != nil && entry.Seen > 0 && isDue(entry, now) {
			words = append(words, word)
		}
	}
	sort.SliceStable(words, func(i, j int) bool {
		left := p.storedWord(book.ID, words[i].Term)
		right := p.storedWord(book.ID, words[j].Term)
		if left.Due.Equal(right.Due) {
			return left.Lapses > right.Lapses
		}
		return left.Due.Before(right.Due)
	})
	return words
}

func (p *progressData) unseenWords(book Wordbook) []Word {
	words := make([]Word, 0, len(book.Words))
	for _, word := range book.Words {
		entry := p.storedWord(book.ID, word.Term)
		if entry == nil || entry.Seen == 0 {
			words = append(words, word)
		}
	}
	return words
}

func isDue(entry *wordProgress, now time.Time) bool {
	return entry != nil && entry.Seen > 0 && !entry.Due.IsZero() && !entry.Due.After(now)
}

func isMastered(entry *wordProgress) bool {
	return entry != nil && entry.Streak >= 5
}

func wordStatus(entry *wordProgress, now time.Time) string {
	if entry == nil || entry.Seen == 0 {
		return "UNSEEN"
	}
	switch {
	case isMastered(entry):
		return "MASTERED"
	case isDue(entry, now):
		return "DUE"
	case entry.Correct == 0 && entry.Wrong == 0:
		return "LEARNING"
	case entry.Streak == 0:
		return "RELEARN"
	default:
		return "LEARNING"
	}
}

func dueLabel(entry *wordProgress, now time.Time) string {
	if entry == nil || entry.Seen == 0 {
		return "尚未出现"
	}
	if entry.Due.IsZero() {
		return "等待首次作答"
	}
	if !entry.Due.After(now) {
		return "现在复习"
	}
	remaining := entry.Due.Sub(now)
	switch {
	case remaining < time.Hour:
		minutes := max(1, int(remaining.Minutes()))
		return fmt.Sprintf("%d 分钟后", minutes)
	case remaining < 24*time.Hour:
		hours := max(1, int(remaining.Hours()))
		return fmt.Sprintf("%d 小时后", hours)
	default:
		days := max(1, int(remaining.Hours()/24))
		return fmt.Sprintf("%d 天后", days)
	}
}
