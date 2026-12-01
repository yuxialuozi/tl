package game

type monsterKind int

const (
	slimeKind monsterKind = iota
	skeletonKind
	gargoyleKind
	wardenKind
	wraithKind
	bossKind
)

type monsterSpec struct {
	id         string
	name       string
	chinese    string
	glyph      string
	mechanic   string
	hp         int
	counter    int
	guard      int
	armor      int
	breakCombo int
	drain      int
}

var monsterSpecs = map[monsterKind]monsterSpec{
	slimeKind: {
		id:       "slime",
		name:     "SLIME",
		chinese:  "史莱姆",
		glyph:    "s",
		mechanic: "不会反击，适合稳定连击。",
		hp:       55,
		counter:  0,
		guard:    0,
	},
	skeletonKind: {
		id:       "skeleton",
		name:     "SKELETON",
		chinese:  "骷髅兵",
		glyph:    "k",
		mechanic: "答错后会反击。",
		hp:       95,
		counter:  10,
		guard:    0,
	},
	gargoyleKind: {
		id:       "gargoyle",
		name:     "GARGOYLE",
		chinese:  "石像鬼",
		glyph:    "g",
		mechanic: "护盾需要连续答对才能击破；答错会重置护盾。",
		hp:       150,
		counter:  12,
		guard:    2,
	},
	wardenKind: {
		id:         "warden",
		name:       "IRON WARDEN",
		chinese:    "铁甲卫士",
		glyph:      "W",
		mechanic:   "重甲会削减每次伤害；连续答对 4 次击碎重甲。",
		hp:         185,
		counter:    11,
		armor:      8,
		breakCombo: 4,
	},
	wraithKind: {
		id:       "wraith",
		name:     "ECHO WRAITH",
		chinese:  "回响幽魂",
		glyph:    "w",
		mechanic: "每次命中都会吸走 5 HP，但生命较低且掉落更好。",
		hp:       125,
		counter:  9,
		drain:    5,
	},
	bossKind: {
		id:       "boss",
		name:     "THE OBLIVION PARSER",
		chinese:  "词渊领主",
		glyph:    "B",
		mechanic: "三阶段 Boss，血量下降会获得护盾并强化反击。",
		hp:       360,
		counter:  14,
		guard:    0,
	},
}

type monster struct {
	kind  monsterKind
	pos   point
	hp    int
	maxHP int
	guard int
	armor int
	phase int
}

func newMonster(kind monsterKind, pos point) monster {
	spec := monsterSpecs[kind]
	return monster{
		kind:  kind,
		pos:   pos,
		hp:    spec.hp,
		maxHP: spec.hp,
		guard: spec.guard,
		armor: spec.armor,
		phase: 1,
	}
}

func (m monster) spec() monsterSpec {
	return monsterSpecs[m.kind]
}

func (m monster) label() string {
	spec := m.spec()
	return spec.name + " // " + spec.chinese
}

func (m monster) counterDamage() int {
	damage := m.spec().counter
	if m.kind == bossKind && m.phase > 1 {
		damage += (m.phase - 1) * 5
	}
	return damage
}

func (m monster) phaseForHP() int {
	if m.kind != bossKind || m.maxHP <= 0 {
		return 1
	}
	ratio := float64(m.hp) / float64(m.maxHP)
	switch {
	case ratio <= 1.0/3.0:
		return 3
	case ratio <= 2.0/3.0:
		return 2
	default:
		return 1
	}
}
