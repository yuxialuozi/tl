package game

import (
	"fmt"
	"strings"
)

func (m Model) encounterPanel() string {
	run := m.run
	if run == nil || run.combat == nil {
		return panelStyle.Width(mapWidth + 2).Render(mutedStyle.Render("ENCOUNTER DATA LOST"))
	}
	enemy := run.combat.enemy
	style := monsterStyle(enemy.kind)
	if run.hitFlash > 0 {
		style = style.Bold(true).Underline(true)
	}
	if run.pendingKill {
		style = executeStyle
	}

	lines := []string{
		titleStyle.Render("FIRST PERSON // ENCOUNTER"),
		dangerStyle.Render(enemy.spec().name),
		dangerStyle.Render("ENEMY HP  ") + hpBar(enemy.hp, enemy.maxHP, 12) + textStyle.Render(fmt.Sprintf(" %d/%d", enemy.hp, enemy.maxHP)),
		textStyle.Render(shortEnemyStatus(run.combat)),
		"",
	}
	if run.burstFlash > 0 {
		banner := "▚ LEXICON BURST ▞"
		if run.impactTicks%2 == 0 {
			banner = "▞ LEXICON BURST ▚"
		}
		lines = append(lines, burstStyle.Render(banner))
	}
	shake := impactShake(run)
	sparks := impactSparks(run)
	art := monsterArt(enemy.kind)
	if run.pendingKill {
		for index, line := range art {
			line = strings.ReplaceAll(line, "o o", "x x")
			line = strings.ReplaceAll(line, "O O", "X X")
			art[index] = line
		}
	}
	for _, line := range art {
		lines = append(lines, style.Render(shake+line+sparks))
	}
	if run.combo >= 3 {
		lines = append(lines, activeComboStyle(run).Render(fmt.Sprintf("COMBO x%d // %s", run.combo, comboRankName(run.combo))))
	}
	if floater, ok := run.latestFloater(); ok {
		lines = append(lines, renderImpact(floater)...)
	} else {
		lines = append(lines, mutedStyle.Render("AWAITING STRIKE"))
	}
	lines = append(lines, renderFloaterFeed(run))

	panel := panelStyle.Width(mapWidth + 2)
	switch {
	case run.pendingKill:
		panel = panelExecuteStyle.Width(mapWidth + 2)
	case run.burstFlash > 0:
		panel = panelBurstStyle.Width(mapWidth + 2)
	case run.hurtFlash > 0:
		panel = panelHurtStyle.Width(mapWidth + 2)
	case run.hitFlash > 0:
		panel = panelHitStyle.Width(mapWidth + 2)
	}
	return panel.Render(strings.Join(lines, "\n"))
}

func (m Model) bagPanel(width int) string {
	run := m.run
	entries := run.bagEntries()
	lines := []string{
		accentStyle.Render("FIELD PACK // CONSUMABLES"),
		playerHealthLine(run, 18),
		mutedStyle.Render("选择一个道具使用，数量为 0 的道具不会显示"),
		"",
	}
	if len(entries) == 0 {
		lines = append(lines, mutedStyle.Render("背包中没有可使用的消耗品。"))
	} else {
		run.bagSelection = min(run.bagSelection, len(entries)-1)
		for index, entry := range entries {
			line := fmt.Sprintf("%s x%d  [%s]", entry.item.name, entry.count, rarityName(entry.item.rarity))
			if index == run.bagSelection {
				lines = append(lines, selectedStyle.Render("▶ "+line))
			} else {
				lines = append(lines, textStyle.Render("  "+line))
			}
			detail := entry.item.english + " · " + entry.item.description
			lines = append(lines, mutedStyle.Render("  "+clipPlain(detail, max(12, width-4))))
		}
	}
	lines = append(
		lines,
		"",
		textStyle.Render("SHIELD  ")+shieldLabel(run.shield),
		mutedStyle.Render(strings.Repeat("─", max(20, width-2))),
		sectionStyle.Render("SYSTEM LOG"),
	)
	lines = append(lines, logLines(run, 3, width)...)
	return panelStyle.Width(width + 2).Render(strings.Join(lines, "\n"))
}

func shortEnemyStatus(combat *combatState) string {
	enemy := combat.enemy
	if enemy.hp <= 0 {
		return "TARGET ERASED // SIGNAL ZERO"
	}
	status := "NO COUNTER"
	switch enemy.kind {
	case skeletonKind:
		status = fmt.Sprintf("COUNTER %d", enemy.counterDamage())
	case gargoyleKind:
		status = fmt.Sprintf("WARD %d/%d · HIT %d", enemy.guard, enemy.spec().guard, enemy.counterDamage())
	case wardenKind:
		status = fmt.Sprintf("ARMOR %d · BREAK AT COMBO %d · HIT %d", enemy.armor, enemy.spec().breakCombo, enemy.counterDamage())
	case wraithKind:
		status = fmt.Sprintf("DRAIN %d/HIT · HIT %d", enemy.spec().drain, enemy.counterDamage())
	case bossKind:
		status = fmt.Sprintf("PHASE %d/3 · WARD %d · HIT %d", enemy.phase, enemy.guard, enemy.counterDamage())
	}
	return status
}
