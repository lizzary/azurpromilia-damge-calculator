package accumulation

import "azurpromilia/combat"

const (
	attackPctPerStack  = .032
	intervalMS         = 1000
	maxStacks          = 5
	outOfCombatResetMS = 5000
)

var Spirit = combat.Accessory{
	Rarity:  "金色",
	Tunings: []int{0},
	New:     func(combat.Attachment) combat.Card { return &card{} },
	Definition: combat.Definition{
		ID: "accumulation", Name: "点滴积累", Levels: levels,
		Parameters: map[string]float64{"attackPctPerStack": attackPctPerStack, "intervalMS": intervalMS, "maxStacks": maxStacks, "outOfCombatResetMS": outOfCombatResetMS},
	},
}

// 国服灵子 10218，各可选等级的面板原值。
var levels = map[int]combat.Stats{
	1:   {Attack: 66, Defense: 15, HP: 365, AttackPct: 0.0308},
	10:  {Attack: 111, Defense: 25, HP: 610, AttackPct: 0.0482},
	20:  {Attack: 160, Defense: 36, HP: 883, AttackPct: 0.0656},
	30:  {Attack: 209, Defense: 47, HP: 1155, AttackPct: 0.083},
	40:  {Attack: 259, Defense: 58, HP: 1427, AttackPct: 0.1005},
	50:  {Attack: 308, Defense: 69, HP: 1699, AttackPct: 0.1179},
	60:  {Attack: 358, Defense: 80, HP: 1971, AttackPct: 0.1353},
	70:  {Attack: 407, Defense: 91, HP: 2243, AttackPct: 0.1527},
	80:  {Attack: 456, Defense: 102, HP: 2516, AttackPct: 0.1702},
	90:  {Attack: 506, Defense: 113, HP: 2788, AttackPct: 0.1876},
	100: {Attack: 555, Defense: 124, HP: 3060, AttackPct: 0.205},
}
