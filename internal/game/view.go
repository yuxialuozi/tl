package game

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
)

// View implements tea.Model.
func (m Model) View() string {
	if m.width > 0 && (m.width < 80 || m.height < 23) {
		return lipgloss.JoinVertical(
			lipgloss.Left,
			warnStyle.Render("TL // LEXICON RAID"),
			"",
			textStyle.Render("Terminal too small for the raid UI."),
			mutedStyle.Render(fmt.Sprintf("Need at least 80x23, current: %dx%d", m.width, m.height)),
			"",
			mutedStyle.Render("Resize the terminal or press Q to quit."),
		)
	}

	switch m.screen {
	case screenSelect:
		return m.selectView()
	case screenMode:
		return m.modeView()
	case screenPlaying:
		return m.playingView()
	case screenStudy:
		return m.studyView()
	case screenSettlement:
		return m.settlementView()
	case screenCodex:
		return m.codexView()
	default:
		return ""
	}
}

func (m Model) selectView() string {
	width := min(82, max(66, m.width-8))
	title := lipgloss.JoinVertical(
		lipgloss.Left,
		titleStyle.Render("████████╗██╗     "),
		titleStyle.Render("╚══██╔══╝██║     "),
		titleStyle.Render("   ██║   ██║     "),
		titleStyle.Render("   ██║   ██║     "),
		titleStyle.Render("   ██║   ███████╗"),
		titleStyle.Render("   ╚═╝   ╚══════╝"),
		"",
		accentStyle.Render("L E X I C O N   R A I D"),
		mutedStyle.Render("VOCABULARY DUNGEON // STUDY OR RAID"),
	)

	var bookLines []string
	for index, book := range m.books {
		line := fmt.Sprintf("%-22s %s  %s", book.Name, book.Description, mutedStyle.Render(fmt.Sprintf("%d WORDS", len(book.Words))))
		if index == m.selected {
			line = selectedStyle.Render("▶ " + line)
		} else {
			line = "  " + line
		}
		bookLines = append(bookLines, line)
	}
	menu := panelStyle.Width(width).Render(strings.Join(bookLines, "\n"))
	stats := m.progress.stats(m.books[m.selected], m.now())
	history := m.progress.history(m.books[m.selected].ID)

	footerLines := []string{
		"",
		textStyle.Render("↑/↓ 或 J/K 选择词书    ENTER 选择模式    L 图鉴    Q 退出"),
		mutedStyle.Render(fmt.Sprintf("MEMORY  seen %d/%d · due %d · mastered %d · W%d/L%d", stats.Seen, stats.Total, stats.Due, stats.Mastered, history.Victories, history.Defeats)),
		mutedStyle.Render("完整学习 · 记忆曲线复习 · 15 分钟词汇 Raid"),
	}
	if m.progressWarning != "" {
		footerLines = append(footerLines, dangerStyle.Render(clipPlain(m.progressWarning, width)))
	}
	footer := lipgloss.JoinVertical(lipgloss.Left, footerLines...)

	return lipgloss.JoinVertical(lipgloss.Left, title, "", menu, footer)
}

func (m Model) playingView() string {
	if m.run == nil {
		return "raid state unavailable"
	}
	if m.run.paused {
		return m.pausedView()
	}
	header := m.playingHeader()
	left := m.mapPanel()
	if m.run.inCombat {
		left = m.encounterPanel()
	}
	rightWidth := max(40, m.width-lipgloss.Width(left)-4)
	right := m.explorePanel(rightWidth)
	footer := mutedStyle.Render(" WASD / ↑↓←→ 移动 · 碰撞怪物开战 · 踩到 ? 拾取 · Q 退出")
	if m.run.bagOpen {
		right = m.bagPanel(rightWidth)
		footer = mutedStyle.Render(" ↑↓ / J/K 选择 · ENTER 使用 · E / ESC 关闭 · P 暂停 · Q 退出")
	} else if m.run.awaitingSkill {
		right = m.skillPanel(rightWidth)
		footer = mutedStyle.Render(" ↑↓ / J/K 选择 · ENTER 确认 · 1-3 快捷 · P 暂停 · Q 退出")
	} else if m.run.inCombat {
		right = m.battlePanel(rightWidth)
		if m.run.combatLocked {
			footer = mutedStyle.Render(" ENTER 继续 · P 暂停 · Q 退出")
		} else {
			footer = mutedStyle.Render(" ↑↓ 选择 · ENTER 答题 · A-D 快捷 · F 爆发 · E 背包 · P 暂停")
		}
	} else {
		footer = mutedStyle.Render(" WASD / ↑↓←→ 移动 · 碰撞怪物开战 · E 背包 · P 暂停 · Q 退出")
	}
	body := lipgloss.JoinHorizontal(lipgloss.Top, left, right)
	return lipgloss.JoinVertical(lipgloss.Left, header, body, footer)
}

func (m Model) playingHeader() string {
	run := m.run
	left := titleStyle.Render("TL // LEXICON RAID")
	timeLabel := "TIME " + formatRemaining(run.remaining)
	if run.combatLocked {
		timeLabel = "TIME HELD"
	}
	right := fmt.Sprintf(
		"%s   %s   %s   %s",
		accentStyle.Render(timeLabel),
		textStyle.Render("COMBO "+fmt.Sprintf("%02d", run.combo)),
		textStyle.Render(fmt.Sprintf("WORDS %d", run.correct)),
		mutedStyle.Render(run.book.Name),
	)
	gap := m.width - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 1 {
		gap = 1
	}
	return left + strings.Repeat(" ", gap) + right
}

func (m Model) mapPanel() string {
	run := m.run
	lines := []string{
		titleStyle.Render("SECTOR MAP") + "  " + mutedStyle.Render(run.sector),
	}

	pathPositions := make(map[point]bool, len(run.dungeon.path))
	for _, p := range run.dungeon.path {
		pathPositions[p] = true
	}

	for y, row := range run.dungeon.grid {
		var line strings.Builder
		for x, cell := range row {
			p := point{x: x, y: y}
			switch {
			case p == run.player:
				line.WriteString(playerStyle.Render("@"))
			case run.hasMonsterAt(p):
				line.WriteString(monsterStyle(run.monsterKindAt(p)).Render(run.monsterGlyphAt(p)))
			case run.hasItemAt(p):
				line.WriteString(lootStyle.Render("?"))
			case cell == '#':
				line.WriteString(wallStyle.Render("#"))
			case pathPositions[p]:
				line.WriteString(pathStyle.Render("·"))
			default:
				line.WriteString(mutedStyle.Render("."))
			}
		}
		lines = append(lines, line.String())
	}

	lines = append(
		lines,
		mutedStyle.Render(strings.Repeat("─", mapWidth)),
		textStyle.Render("PLAYER  ")+hpBar(run.playerHP, run.playerMaxHP, 17),
		comboStyle(run.combo).Render(fmt.Sprintf("COMBO %02d %s", run.combo, comboRankName(run.combo))),
		textStyle.Render("BURST   ")+momentumBar(run.momentum, 17),
	)
	return panelStyle.Width(mapWidth + 2).Render(strings.Join(lines, "\n"))
}

func (m Model) explorePanel(width int) string {
	run := m.run
	stats := m.progress.stats(run.book, m.now())
	lines := []string{
		accentStyle.Render("SECTOR // EXPLORATION"),
		textStyle.Render("WASD 移动 · 碰到怪物进入战斗"),
		textStyle.Render("HP ") + hpBar(run.playerHP, run.playerMaxHP, 16) + textStyle.Render(fmt.Sprintf(" %d/%d", run.playerHP, run.playerMaxHP)),
		textStyle.Render("MOMENTUM ") + momentumBar(run.momentum, 16) + momentumSuffix(run),
		textStyle.Render(fmt.Sprintf("SRS      %d/%d seen · %d due", stats.Seen, stats.Total, stats.Due)),
		textStyle.Render("WEAPON   ") + textStyle.Render(weaponLabel(run)),
		textStyle.Render("PASSIVE  ") + mutedStyle.Render(clipPlain(passiveSummary(run), max(12, width-12))),
		textStyle.Render("[E] 背包  ") + mutedStyle.Render(consumableSummary(run)),
		"",
		sectionStyle.Render("MONSTERS"),
		monsterLegend(run),
		mutedStyle.Render("? 道具   @ 玩家   · 通路"),
		"",
		mutedStyle.Render(strings.Repeat("─", max(20, width-2))),
		sectionStyle.Render("SYSTEM LOG"),
	}
	lines = append(lines, logLines(run, 5, width)...)
	return panelStyle.Width(width + 2).Render(strings.Join(lines, "\n"))
}

func (m Model) battlePanel(width int) string {
	run := m.run
	if run.combat == nil {
		return "combat state unavailable"
	}
	if run.combatLocked {
		return m.resultPanel(width)
	}
	surgeIn := comboSurgeEvery - run.combo%comboSurgeEvery
	nextSurge := surgeBonus(run.combo+surgeIn) - surgeBonus(run.combo)
	comboLine := fmt.Sprintf("COMBO %02d · %s · %dHIT +%d", run.combo, comboRankName(run.combo), surgeIn, nextSurge)
	comboLine = clipPlain(comboLine, max(12, width-2))
	lines := []string{
		accentStyle.Render("TARGET LOCK // 选择中文释义"),
		playerHealthLine(run, 18),
		textStyle.Render("MOMENTUM  ") + momentumBar(run.momentum, 18) + momentumSuffix(run),
		comboStyle(run.combo).Render(comboLine),
		"",
		wordHeaderLine(run.question.word),
	}
	if run.question.word.Phonetic != "" {
		lines = append(lines, mutedStyle.Render(run.question.word.Phonetic))
	}
	lines = append(lines, m.questionLines()...)
	lines = append(
		lines,
		"",
		textStyle.Render(clipPlain(inventoryLine(run), max(16, width-2))),
		mutedStyle.Render(strings.Repeat("─", max(20, width-2))),
		sectionStyle.Render("SYSTEM LOG"),
	)
	lines = append(lines, logLines(run, 2, width)...)
	return panelStyle.Width(width + 2).Render(strings.Join(lines, "\n"))
}

func (m Model) questionLines() []string {
	run := m.run
	lines := []string{textStyle.Render("选择正确的中文释义"), ""}
	labels := []string{"A", "B", "C", "D"}
	for index, option := range run.question.options {
		label := fmt.Sprintf("[%s] %s", labels[index], option)
		if index == run.answerCursor {
			lines = append(lines, selectedStyle.Render("▶ "+label))
		} else {
			lines = append(lines, optionStyle.Render("  "+label))
		}
	}
	return lines
}

func (m Model) resultPanel(width int) string {
	run := m.run
	word := run.question.word
	resultStyle := dangerStyle
	if run.lastCorrect {
		resultStyle = damageStyle
	}
	floater, hasFloater := run.latestFloater()
	if hasFloater {
		resultStyle = floaterStyle(floater.kind)
	}
	if !hasFloater {
		if strings.Contains(run.lastResult, "BURST") {
			resultStyle = burstStyle
		} else if strings.Contains(run.lastResult, "EXECUTION") {
			resultStyle = executeStyle
		}
	}
	resultLine := fmt.Sprintf("▶ %s // x%02d %s", run.lastResult, run.combo, comboRankName(run.combo))
	resultLine = clipPlain(resultLine, max(16, width-2))
	notes := strings.Join(run.lastNotes, " · ")
	summary := mutedStyle.Render(clipPlain(notes, max(16, width-2)))
	if hasFloater && floater.value > 0 {
		label := floater.label
		if label == "" || label == "HIT" {
			label = "DAMAGE"
		}
		damageText := fmt.Sprintf("%s %03d", label, floater.value)
		if floater.value >= maxCombatDamage {
			damageText += " MAX"
		}
		damage := floaterStyle(floater.kind).Render(damageText)
		noteWidth := max(8, width-len(damageText)-5)
		if notes != "" {
			summary = damage + mutedStyle.Render(" · "+clipPlain(notes, noteWidth))
		} else {
			summary = damage
		}
	} else if notes == "" {
		summary = "READ THE CARD // PRESS ENTER"
	}
	lines := []string{
		resultStyle.Render(resultLine),
		playerHealthLine(run, 18),
		summary,
		"",
		wordHeaderLine(word),
		mutedStyle.Render(word.Phonetic),
		"",
		sectionStyle.Render("Definition"),
	}
	lines = append(lines, wrappedLimited(word.Definition, max(16, width-4), 2, textStyle)...)
	lines = append(
		lines,
		"",
		sectionStyle.Render("中文"),
		textStyle.Render(word.Meaning),
		"",
		sectionStyle.Render("Examples"),
	)
	for _, example := range word.Examples[:min(1, len(word.Examples))] {
		lines = append(lines, wrappedLimited("- "+example, max(16, width-4), 2, textStyle)...)
	}
	if run.pendingKill && run.lastLoot != "" {
		lines = append(lines, warnStyle.Render("LOOT // "+clipPlain(run.lastLoot, max(12, width-10))))
	}
	entry := m.progress.storedWord(run.book.ID, word.Term)
	lines = append(lines, mutedStyle.Render(clipPlain("SRS // "+wordStatus(entry, m.now())+" · "+dueLabel(entry, m.now()), max(16, width-2))))
	lines = append(
		lines,
		"",
		accentStyle.Render("ENTER 继续   P 暂停"),
	)
	panel := panelStyle
	if hasFloater {
		switch floater.kind {
		case floaterKill:
			panel = panelExecuteStyle
		case floaterBurst:
			panel = panelBurstStyle
		case floaterCrit, floaterCounter:
			panel = panelHitStyle
		case floaterHeal:
			panel = panelStyle.BorderForeground(heal)
		}
	}
	return panel.Width(width + 2).Render(strings.Join(lines, "\n"))
}

func (m Model) skillPanel(width int) string {
	run := m.run
	lines := []string{
		warnStyle.Render("LEVEL UP // 三选一技能"),
		playerHealthLine(run, 18),
		"",
	}
	lines = append(lines, m.skillLines(width)...)
	lines = append(lines, accentStyle.Render("↑↓ 选择 · ENTER 安装模块 · 1-3 快捷"))
	return panelStyle.Width(width + 2).Render(strings.Join(lines, "\n"))
}

func (m Model) skillLines(width int) []string {
	lines := []string{
		mutedStyle.Render("选择一个强化，继续本次 Raid"),
		"",
	}
	for index, skill := range m.run.skillChoices {
		descriptionWidth := max(8, width-lipgloss.Width(skill.Name)-8)
		choice := accentStyle.Render(fmt.Sprintf("[%d] %s", index+1, skill.Name)) + "  " + mutedStyle.Render(clipPlain(skill.Description, descriptionWidth))
		if index == m.run.skillCursor {
			choice = selectedStyle.Render("▶ ") + choice
		} else {
			choice = "  " + choice
		}
		lines = append(lines, choice)
	}
	lines = append(lines, "", "")
	return lines
}

func (m Model) pausedView() string {
	run := m.run
	width := min(76, max(58, m.width-8))
	lines := []string{
		titleStyle.Render("TL // PAUSED"),
		mutedStyle.Render("RUN CLOCK AND ANIMATION FROZEN"),
		"",
		textStyle.Render("ARCHIVE  ") + titleStyle.Render(run.book.Name),
		textStyle.Render("TIME     ") + accentStyle.Render(formatRemaining(run.remaining)),
		playerHealthLine(run, 22),
	}
	if run.inCombat && run.combat != nil {
		lines = append(lines, textStyle.Render("ENEMY    ")+dangerStyle.Render(run.combat.enemy.label()))
	}
	lines = append(
		lines,
		textStyle.Render(fmt.Sprintf("COMBO    %02d   WORDS %d   KILLS %d", run.combo, run.correct, run.kills)),
		"",
		accentStyle.Render("P 继续    Q 退出"),
	)
	return panelStyle.Width(width).Render(strings.Join(lines, "\n"))
}

func wordHeaderLine(word Word) string {
	header := titleStyle.Render(word.Term)
	meta := make([]string, 0, 2)
	if word.PartOfSpeech != "" {
		meta = append(meta, word.PartOfSpeech)
	}
	if word.Category != "" {
		meta = append(meta, word.Category)
	}
	if len(meta) > 0 {
		header += mutedStyle.Render(" · " + strings.Join(meta, " · "))
	}
	return header
}

func wrappedLimited(text string, width, maxLines int, style lipgloss.Style) []string {
	lines := wrapText(text, width)
	if len(lines) == 0 {
		return nil
	}
	if len(lines) > maxLines {
		lines = lines[:maxLines]
		lines[len(lines)-1] = clipPlain(lines[len(lines)-1], max(1, width-1)) + "…"
	}
	for index := range lines {
		lines[index] = style.Render(lines[index])
	}
	return lines
}

func wrapText(text string, width int) []string {
	if width <= 0 || strings.TrimSpace(text) == "" {
		return nil
	}

	lines := make([]string, 0, 3)
	for _, paragraph := range strings.Split(text, "\n") {
		words := strings.Fields(paragraph)
		if len(words) == 0 {
			continue
		}
		line := ""
		for _, word := range words {
			if lipgloss.Width(word) > width {
				if line != "" {
					lines = append(lines, line)
					line = ""
				}
				parts := splitByWidth(word, width)
				if len(parts) > 1 {
					lines = append(lines, parts[:len(parts)-1]...)
				}
				line = parts[len(parts)-1]
				continue
			}
			candidate := word
			if line != "" {
				candidate = line + " " + word
			}
			if lipgloss.Width(candidate) <= width {
				line = candidate
				continue
			}
			lines = append(lines, line)
			line = word
		}
		if line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

func splitByWidth(text string, width int) []string {
	parts := make([]string, 0, 2)
	var current strings.Builder
	used := 0
	for _, char := range text {
		charWidth := lipgloss.Width(string(char))
		if used > 0 && used+charWidth > width {
			parts = append(parts, current.String())
			current.Reset()
			used = 0
		}
		current.WriteRune(char)
		used += charWidth
	}
	if current.Len() > 0 {
		parts = append(parts, current.String())
	}
	return parts
}

func (m Model) settlementView() string {
	run := m.run
	if run == nil {
		return "no run data"
	}
	outcomeStyle := titleStyle
	subtitle := "RAID TERMINATED"
	switch run.outcome {
	case outcomeVictory:
		outcomeStyle = titleStyle
		subtitle = "BOSS PURGED // SECTOR CLEARED"
	case outcomeTimeout:
		outcomeStyle = warnStyle
		subtitle = "FIFTEEN MINUTES ELAPSED // LINK CLOSED"
	case outcomeDefeat:
		outcomeStyle = dangerStyle
		subtitle = "PLAYER SIGNAL LOST"
	}

	total := run.correct + run.wrong
	accuracy := 0.0
	if total > 0 {
		accuracy = float64(run.correct) / float64(total) * 100
	}
	stats := m.progress.stats(run.book, m.now())
	history := m.progress.history(run.book.ID)
	const boxInner = 46
	boxTitle := "RUN COMPLETE // " + string(run.outcome)
	lines := []string{
		outcomeStyle.Render("╔" + strings.Repeat("═", boxInner) + "╗"),
		outcomeStyle.Render("║ " + fmt.Sprintf("%-*s", boxInner-2, boxTitle) + " ║"),
		outcomeStyle.Render("╚" + strings.Repeat("═", boxInner) + "╝"),
		"",
		accentStyle.Render(subtitle),
		"",
		textStyle.Render("ARCHIVE      " + run.book.Name),
		textStyle.Render(fmt.Sprintf("BOOK RECORD  %dW / %dL · LAST %s", history.Victories, history.Defeats, lastOutcomeLabel(history.LastOutcome))),
		textStyle.Render(fmt.Sprintf("ENEMIES      %d", run.kills)),
		textStyle.Render(fmt.Sprintf("CORRECT      %d", run.correct)),
		textStyle.Render(fmt.Sprintf("WRONG        %d", run.wrong)),
		textStyle.Render(fmt.Sprintf("ACCURACY     %.1f%%", accuracy)),
		textStyle.Render(fmt.Sprintf("MAX COMBO    %d · BEST HIT %d", run.maxCombo, run.bestHit)),
		textStyle.Render("WEAPON       " + weaponLabel(run)),
		textStyle.Render(fmt.Sprintf("LOOT         %d items", len(run.loot))),
		textStyle.Render(fmt.Sprintf("BURSTS       %d", run.bursts)),
		textStyle.Render(fmt.Sprintf("ARCHIVE      %d/%d words seen · %d mastered", stats.Seen, stats.Total, stats.Mastered)),
		textStyle.Render(fmt.Sprintf("SRS DUE      %d words", stats.Due)),
		textStyle.Render("ELAPSED      " + formatElapsed(run.elapsed)),
		"",
		mutedStyle.Render("ENTER / R 再来一轮（同词书）    ESC 返回词书选择    Q 退出"),
	}
	return panelStyle.Width(min(76, max(62, m.width-8))).Render(strings.Join(lines, "\n"))
}

func (r *runState) hasMonsterAt(pos point) bool {
	return r.monsterAt(pos) >= 0
}

func (r *runState) monsterKindAt(pos point) monsterKind {
	index := r.monsterAt(pos)
	if index < 0 {
		return slimeKind
	}
	return r.monsters[index].kind
}

func (r *runState) monsterGlyphAt(pos point) string {
	index := r.monsterAt(pos)
	if index < 0 {
		return "?"
	}
	return r.monsters[index].spec().glyph
}

func (r *runState) hasItemAt(pos point) bool {
	return r.itemAt(pos) >= 0
}

func monsterStyle(kind monsterKind) lipgloss.Style {
	switch kind {
	case skeletonKind:
		return skeletonStyle
	case gargoyleKind:
		return gargoyleStyle
	case wardenKind:
		return wardenStyle
	case wraithKind:
		return wraithStyle
	case bossKind:
		return bossStyle
	default:
		return slimeStyle
	}
}

func monsterLegend(run *runState) string {
	counts := map[monsterKind]int{}
	for _, monster := range run.monsters {
		counts[monster.kind]++
	}
	return slimeStyle.Render(fmt.Sprintf("s%d ", counts[slimeKind])) +
		skeletonStyle.Render(fmt.Sprintf("k%d ", counts[skeletonKind])) +
		gargoyleStyle.Render(fmt.Sprintf("g%d ", counts[gargoyleKind])) +
		wardenStyle.Render(fmt.Sprintf("W%d ", counts[wardenKind])) +
		wraithStyle.Render(fmt.Sprintf("w%d ", counts[wraithKind])) +
		bossStyle.Render(fmt.Sprintf("B%d", counts[bossKind]))
}

func inventoryLine(run *runState) string {
	return "[E] 背包 · " + consumableSummary(run) + " · SHIELD " + shieldLabel(run.shield)
}

func playerHealthLine(run *runState, barWidth int) string {
	return textStyle.Render("PLAYER HP  ") +
		hpBar(run.playerHP, run.playerMaxHP, barWidth) +
		textStyle.Render(fmt.Sprintf(" %d/%d", run.playerHP, run.playerMaxHP))
}

func consumableSummary(run *runState) string {
	return fmt.Sprintf("药%d 专%d 炸%d 卷%d",
		run.inventory["health_potion"],
		run.inventory["focus_potion"],
		run.inventory["bomb"],
		run.inventory["ward_scroll"],
	)
}

func weaponLabel(run *runState) string {
	if run.equippedWeapon == "" || run.equippedWeapon == "无" {
		if run.weaponBonus > 0 {
			return fmt.Sprintf("徒手 +%d", run.weaponBonus)
		}
		return "无"
	}
	return fmt.Sprintf("%s +%d", run.equippedWeapon, run.weaponBonus)
}

func questionSourceLabel(source string) string {
	switch source {
	case "NEW":
		return "NEW WORD"
	case "DUE":
		return "DUE REVIEW"
	default:
		return "REVIEW"
	}
}

func passiveSummary(run *runState) string {
	parts := make([]string, 0, 5)
	if run.critChance > 0 {
		parts = append(parts, fmt.Sprintf("CRIT %d%%", run.critChance))
	}
	if run.lifesteal > 0 {
		parts = append(parts, fmt.Sprintf("LEECH %d", run.lifesteal))
	}
	if run.comboBonus > 3 {
		parts = append(parts, fmt.Sprintf("COMBO +%d", run.comboBonus-3))
	}
	if run.memoryRing {
		parts = append(parts, fmt.Sprintf("MEMORY +%d", run.memoryBonus))
	}
	if run.guardCharm {
		parts = append(parts, "GUARD")
	}
	if len(parts) == 0 {
		return "NONE"
	}
	return strings.Join(parts, " · ")
}

func logLines(run *runState, count, width int) []string {
	start := max(0, len(run.logs)-count)
	lines := make([]string, 0, count)
	for _, entry := range run.logs[start:] {
		lines = append(lines, mutedStyle.Render("> ")+textStyle.Render(clipPlain(entry, width-2)))
	}
	for len(lines) < count {
		lines = append(lines, mutedStyle.Render(">"))
	}
	return lines
}

func clipPlain(value string, width int) string {
	if width <= 0 {
		return ""
	}
	if lipgloss.Width(value) <= width {
		return value
	}
	const suffix = "..."
	if width <= len(suffix) {
		return suffix[:width]
	}
	limit := width - len(suffix)
	var result strings.Builder
	used := 0
	for _, char := range value {
		part := string(char)
		partWidth := lipgloss.Width(part)
		if used+partWidth > limit {
			break
		}
		result.WriteString(part)
		used += partWidth
	}
	return result.String() + suffix
}

func hpBar(value, maximum, width int) string {
	if maximum <= 0 {
		return mutedStyle.Render(strings.Repeat("░", width))
	}
	filled := int(math.Round(float64(max(value, 0)) / float64(maximum) * float64(width)))
	filled = min(width, max(0, filled))
	color := neonGreen
	if filled <= width/4 {
		color = bossRed
	} else if filled <= width/2 {
		color = amber
	}
	return lipgloss.NewStyle().Foreground(color).Render(strings.Repeat("█", filled)) +
		mutedStyle.Render(strings.Repeat("░", width-filled))
}

func momentumBar(value, width int) string {
	filled := min(width, max(0, int(math.Round(float64(value)/float64(maxMomentum)*float64(width)))))
	style := accentStyle
	if value >= maxMomentum {
		style = burstStyle
	}
	return style.Render(strings.Repeat("◆", filled)) + mutedStyle.Render(strings.Repeat("◇", width-filled))
}

func momentumSuffix(run *runState) string {
	if run.momentum >= maxMomentum {
		if !run.inCombat {
			return burstStyle.Render("  CHARGED")
		}
		return burstStyle.Render(fmt.Sprintf("  [F] %d", burstDamage(run)))
	}
	return mutedStyle.Render(fmt.Sprintf("  %d/%d", run.momentum, maxMomentum))
}

func comboRankName(combo int) string {
	switch {
	case combo >= 20:
		return "LEXICAL STORM"
	case combo >= 15:
		return "OVERDRIVE"
	case combo >= 10:
		return "SURGE II"
	case combo >= 5:
		return "SURGE I"
	case combo >= 3:
		return "FLOW"
	default:
		return "READY"
	}
}

func comboStyle(combo int) lipgloss.Style {
	switch {
	case combo >= 15:
		return executeStyle
	case combo >= 10:
		return burstStyle
	case combo >= 5:
		return warnStyle
	case combo >= 3:
		return damageStyle
	default:
		return mutedStyle
	}
}

func activeComboStyle(run *runState) lipgloss.Style {
	style := comboStyle(run.combo)
	if run.comboFlash > 0 {
		style = style.Bold(true).Underline(true)
	}
	return style
}

func shieldLabel(enabled bool) string {
	if enabled {
		return accentStyle.Render("ON")
	}
	return mutedStyle.Render("OFF")
}

func formatRemaining(duration time.Duration) string {
	if duration <= 0 {
		return "00:00"
	}
	seconds := int(math.Ceil(duration.Seconds()))
	return fmt.Sprintf("%02d:%02d", seconds/60, seconds%60)
}

func formatElapsed(duration time.Duration) string {
	if duration < 0 {
		duration = 0
	}
	seconds := int(duration.Seconds())
	return fmt.Sprintf("%02d:%02d", seconds/60, seconds%60)
}

func lastOutcomeLabel(outcome runOutcome) string {
	switch outcome {
	case outcomeVictory:
		return "WIN"
	case outcomeTimeout:
		return "TIMEOUT"
	case outcomeDefeat:
		return "LOSS"
	default:
		return "NONE"
	}
}
