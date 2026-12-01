package game

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

var bestiaryMonsterOrder = []monsterKind{
	slimeKind,
	skeletonKind,
	gargoyleKind,
	wardenKind,
	wraithKind,
	bossKind,
}

func (m Model) openCodex() Model {
	if m.screen != screenCodex && (m.screen == screenSelect || m.screen == screenMode) {
		m.codexReturn = m.screen
	} else {
		m.codexReturn = screenSelect
	}
	m.screen = screenCodex
	m.codexTab = 0
	m.codexCursor = 0
	if m.progress == nil {
		m.progress = newProgressData()
	}
	return m
}

func (m Model) updateCodexKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "q":
		return m, tea.Quit
	case "esc", "backspace":
		m.screen = m.codexReturn
	case "tab", "left", "right":
		if m.codexTab == 0 {
			m.codexTab = 1
		} else {
			m.codexTab = 0
		}
		m.codexCursor = 0
	case "up", "k":
		m.codexCursor = max(0, m.codexCursor-1)
	case "down", "j":
		count := m.codexEntryCount()
		if count > 0 {
			m.codexCursor = min(count-1, m.codexCursor+1)
		}
	}
	return m, nil
}

func (m Model) codexEntryCount() int {
	book := m.books[m.selected]
	if m.codexTab == 0 {
		return len(m.codexWords(book))
	}
	return len(m.codexMonsters(book))
}

func (m Model) codexWords(book Wordbook) []Word {
	if m.progress == nil {
		return nil
	}
	words := make([]Word, 0, len(book.Words))
	for _, word := range book.Words {
		entry := m.progress.storedWord(book.ID, word.Term)
		if entry != nil && entry.Seen > 0 {
			words = append(words, word)
		}
	}
	return words
}

func (m Model) codexMonsters(book Wordbook) []monster {
	if m.progress == nil {
		return nil
	}
	monsters := make([]monster, 0, len(bestiaryMonsterOrder))
	for _, kind := range bestiaryMonsterOrder {
		entry := m.progress.storedMonster(book.ID, monsterSpecs[kind].id)
		if entry == nil || entry.Encounters == 0 {
			continue
		}
		monster := newMonster(kind, point{})
		monsters = append(monsters, monster)
	}
	return monsters
}

func (m Model) codexView() string {
	width := min(78, max(64, m.width-4))
	book := m.books[m.selected]
	words := m.codexWords(book)
	monsters := m.codexMonsters(book)

	tabWords := mutedStyle.Render(fmt.Sprintf("WORDS %d", len(words)))
	tabMonsters := mutedStyle.Render(fmt.Sprintf("MONSTERS %d", len(monsters)))
	if m.codexTab == 0 {
		tabWords = selectedStyle.Render("[ WORDS " + fmt.Sprintf("%d", len(words)) + " ]")
	} else {
		tabMonsters = selectedStyle.Render("[ MONSTERS " + fmt.Sprintf("%d", len(monsters)) + " ]")
	}

	lines := []string{
		titleStyle.Render("TL // LEXICON CODEX"),
		mutedStyle.Render("ARCHIVE  " + book.Name + "  //  MEMORY RECORDS"),
		"",
		tabWords + "    " + tabMonsters,
		"",
	}
	if m.codexTab == 0 {
		lines = append(lines, m.codexWordPage(words, width)...)
	} else {
		lines = append(lines, m.codexMonsterPage(monsters, width)...)
	}
	lines = append(lines, mutedStyle.Render("TAB 切换图鉴 · ↑↓ / J/K 浏览 · ESC 返回 · Q 退出"))
	return panelStyle.Width(width).Render(strings.Join(lines, "\n"))
}

func (m Model) codexWordPage(words []Word, width int) []string {
	if len(words) == 0 {
		return []string{
			mutedStyle.Render("还没有遇到这个词书中的单词。"),
			"",
			textStyle.Render("先进入 STUDY 完整学习，或开始一场 RAID。"),
			mutedStyle.Render("遇到过的词会连同记忆状态记录在这里。"),
			"",
			"",
			"",
			"",
			"",
		}
	}
	cursor := min(m.codexCursor, len(words)-1)
	start := max(0, cursor-5)
	end := min(len(words), start+6)
	lines := make([]string, 0, 6)
	for index := start; index < end; index++ {
		word := words[index]
		entry := m.progress.storedWord(m.books[m.selected].ID, word.Term)
		status := wordStatus(entry, m.now())
		row := fmt.Sprintf("%-18s %-10s %s", word.Term, status, dueLabel(entry, m.now()))
		if index == cursor {
			lines = append(lines, selectedStyle.Render("▶ "+clipPlain(row, width-4)))
		} else {
			lines = append(lines, textStyle.Render("  "+clipPlain(row, width-4)))
		}
	}
	for len(lines) < 6 {
		lines = append(lines, "")
	}

	selected := words[cursor]
	entry := m.progress.storedWord(m.books[m.selected].ID, selected.Term)
	meta := selected.Phonetic + " · " + wordStatus(entry, m.now())
	if entry != nil {
		meta += fmt.Sprintf(" · 连对 %d · 见 %d 次", entry.Streak, entry.Seen)
	}
	lines = append(
		lines,
		mutedStyle.Render(strings.Repeat("─", max(20, width-4))),
		wordHeaderLine(selected),
		mutedStyle.Render(clipPlain(meta, width-4)),
		sectionStyle.Render("Definition"),
	)
	lines = append(lines, wrappedLimited(selected.Definition, max(16, width-6), 1, textStyle)...)
	lines = append(
		lines,
		textStyle.Render("中文  ")+textStyle.Render(selected.Meaning),
		mutedStyle.Render("NEXT  "+dueLabel(entry, m.now())),
	)
	return lines
}

func (m Model) codexMonsterPage(monsters []monster, width int) []string {
	if len(monsters) == 0 {
		return []string{
			mutedStyle.Render("还没有遭遇这个区域的敌人。"),
			"",
			textStyle.Render("进入 RAID，遇到怪物后图鉴会自动记录。"),
			"",
			"",
			"",
			"",
			"",
			"",
			"",
		}
	}
	cursor := min(m.codexCursor, len(monsters)-1)
	start := max(0, cursor-3)
	end := min(len(monsters), start+4)
	lines := make([]string, 0, 4)
	for index := start; index < end; index++ {
		monster := monsters[index]
		entry := m.progress.storedMonster(m.books[m.selected].ID, monster.spec().id)
		row := fmt.Sprintf("%s  %-20s 遭遇 %d  击杀 %d", monster.spec().glyph, monster.spec().name, entry.Encounters, entry.Kills)
		if index == cursor {
			lines = append(lines, monsterStyle(monster.kind).Render("▶ "+clipPlain(row, width-4)))
		} else {
			lines = append(lines, textStyle.Render("  "+clipPlain(row, width-4)))
		}
	}
	for len(lines) < 4 {
		lines = append(lines, "")
	}

	selected := monsters[cursor]
	entry := m.progress.storedMonster(m.books[m.selected].ID, selected.spec().id)
	lines = append(lines, "")
	lines = append(lines, monsterStyle(selected.kind).Render(selected.spec().name+" // "+selected.spec().chinese))
	art := monsterArt(selected.kind)
	for _, row := range art[:min(5, len(art))] {
		lines = append(lines, monsterStyle(selected.kind).Render(row))
	}
	lines = append(
		lines,
		mutedStyle.Render(clipPlain(fmt.Sprintf("遭遇 %d · 击杀 %d · %s", entry.Encounters, entry.Kills, selected.spec().mechanic), width-4)),
	)
	return lines
}
