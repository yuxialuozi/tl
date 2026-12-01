package game

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestProgressSaveLoadAndIntervals(t *testing.T) {
	now := time.Date(2026, 12, 1, 9, 0, 0, 0, time.Local)
	progress := newProgressData()
	word := Word{Term: "memory"}
	progress.recordSeen("cet4", word, now)
	entry := progress.recordAnswer("cet4", word.Term, true, now)
	if entry.Seen != 1 || entry.Correct != 1 || entry.Streak != 1 {
		t.Fatalf("entry after correct = %+v", entry)
	}
	if want := now.Add(reviewIntervals[0]); !entry.Due.Equal(want) {
		t.Fatalf("due = %v, want %v", entry.Due, want)
	}
	progress.recordRun("cet4", outcomeVictory, now)
	progress.recordRun("cet4", outcomeTimeout, now.Add(time.Minute))

	path := filepath.Join(t.TempDir(), "tl", "progress.json")
	if err := saveProgress(path, progress); err != nil {
		t.Fatalf("saveProgress() error = %v", err)
	}
	loaded, err := loadProgress(path)
	if err != nil {
		t.Fatalf("loadProgress() error = %v", err)
	}
	loadedEntry := loaded.storedWord("cet4", "memory")
	if loadedEntry == nil || loadedEntry.Correct != 1 || loadedEntry.Streak != 1 {
		t.Fatalf("loaded entry = %+v", loadedEntry)
	}
	history := loaded.history("cet4")
	if history.Raids != 2 || history.Victories != 1 || history.Defeats != 1 || history.LastOutcome != outcomeTimeout {
		t.Fatalf("loaded history = %+v", history)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm()&0o077 != 0 {
		t.Fatalf("progress permissions = %o, want private", info.Mode().Perm())
	}

	wrongAt := now.Add(time.Hour)
	entry = loaded.recordAnswer("cet4", "memory", false, wrongAt)
	if entry.Streak != 0 || entry.Lapses != 1 || entry.Wrong != 1 {
		t.Fatalf("entry after wrong = %+v", entry)
	}
	if want := wrongAt.Add(2 * time.Minute); !entry.Due.Equal(want) {
		t.Fatalf("wrong due = %v, want %v", entry.Due, want)
	}
}

func TestProgressLoadMissingFileStartsEmpty(t *testing.T) {
	progress, err := loadProgress(filepath.Join(t.TempDir(), "missing.json"))
	if err != nil {
		t.Fatalf("loadProgress() error = %v", err)
	}
	if progress == nil || len(progress.Books) != 0 {
		t.Fatalf("progress = %+v, want empty", progress)
	}
}

func TestRaidDurationIsFifteenMinutes(t *testing.T) {
	if RunDuration != 15*time.Minute {
		t.Fatalf("RunDuration = %v, want 15m", RunDuration)
	}
}

func TestRaidQuestionSelectionPrioritizesNewAndDueWords(t *testing.T) {
	model := combatModel(t, slimeKind)
	if model.run.questionSource != "NEW" {
		t.Fatalf("first question source = %q, want NEW", model.run.questionSource)
	}

	book := model.run.book
	now := model.now()
	for _, word := range book.Words {
		model.progress.recordSeen(book.ID, word, now)
		model.progress.recordAnswer(book.ID, word.Term, true, now.Add(-48*time.Hour))
	}
	dueWord := book.Words[0]
	dueEntry := model.progress.storedWord(book.ID, dueWord.Term)
	dueEntry.Due = now.Add(-time.Hour)
	for _, word := range book.Words[1:] {
		entry := model.progress.storedWord(book.ID, word.Term)
		entry.Due = now.Add(24 * time.Hour)
	}

	word, source, ok := model.pickQuestionWord()
	if !ok || source != "DUE" || word.Term != dueWord.Term {
		t.Fatalf("picked = %q (%s, %v), want due word %q", word.Term, source, ok, dueWord.Term)
	}
}

func TestRaidQuestionPoolCoversEveryWordBeforeRepeating(t *testing.T) {
	model := combatModel(t, slimeKind)
	seen := map[string]bool{model.run.question.word.Term: true}
	for index := 1; index < len(model.run.book.Words); index++ {
		model.nextQuestion()
		if model.run.questionSource != "NEW" {
			t.Fatalf("question %d source = %q, want NEW", index+1, model.run.questionSource)
		}
		if seen[model.run.question.word.Term] {
			t.Fatalf("word %q repeated before full coverage", model.run.question.word.Term)
		}
		seen[model.run.question.word.Term] = true
	}
	if len(seen) != len(model.run.book.Words) {
		t.Fatalf("covered %d words, want %d", len(seen), len(model.run.book.Words))
	}
}

func TestStudyAnswersWriteMemoryCurve(t *testing.T) {
	model := NewModel(31)
	model.selected = 0
	model = model.startStudy(studyFull)
	word := model.study.words[0]

	updated, _ := model.updateStudyKey("enter")
	model = updated.(Model)
	updated, _ = model.updateStudyKey("2")
	model = updated.(Model)
	entry := model.progress.storedWord(model.books[0].ID, word.Term)
	if entry == nil || entry.Seen != 1 || entry.Correct != 1 || entry.Streak != 1 {
		t.Fatalf("known word progress = %+v", entry)
	}
	if !entry.Due.After(model.now()) {
		t.Fatalf("known word due = %v, want future", entry.Due)
	}

	word = model.study.words[1]
	updated, _ = model.updateStudyKey("enter")
	model = updated.(Model)
	updated, _ = model.updateStudyKey("1")
	model = updated.(Model)
	entry = model.progress.storedWord(model.books[0].ID, word.Term)
	if entry == nil || entry.Wrong != 1 || entry.Streak != 0 || entry.Lapses != 1 {
		t.Fatalf("unknown word progress = %+v", entry)
	}
}
