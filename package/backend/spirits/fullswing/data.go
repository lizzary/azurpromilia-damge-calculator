package fullswing

import "azurpromilia/combat"

const (
	attackPct  = .032
	durationMS = 24000
)

var Spirit = combat.Accessory{
	Rarity:  "金色",
	Tunings: []int{0},
	New:     func(combat.Attachment) combat.Card { return &card{} },
	Definition: combat.Definition{
		ID: "fullswing", Name: "热火朝天", Levels: levels,
		Parameters: map[string]float64{"attackPctPerElement": attackPct, "durationMS": durationMS},
	},
}

// 国服灵子 10196，各可选等级的面板原值。
var levels = map[int]combat.Stats{
	1:   {Attack: 64, Defense: 16, HP: 365, AttackPct: 0.0308},
	10:  {Attack: 108, Defense: 27, HP: 610, AttackPct: 0.0482},
	20:  {Attack: 156, Defense: 39, HP: 883, AttackPct: 0.0656},
	30:  {Attack: 204, Defense: 51, HP: 1155, AttackPct: 0.083},
	40:  {Attack: 252, Defense: 63, HP: 1427, AttackPct: 0.1005},
	50:  {Attack: 300, Defense: 76, HP: 1699, AttackPct: 0.1179},
	60:  {Attack: 348, Defense: 88, HP: 1971, AttackPct: 0.1353},
	70:  {Attack: 396, Defense: 100, HP: 2243, AttackPct: 0.1527},
	80:  {Attack: 444, Defense: 112, HP: 2516, AttackPct: 0.1702},
	90:  {Attack: 492, Defense: 124, HP: 2788, AttackPct: 0.1876},
	100: {Attack: 540, Defense: 136, HP: 3060, AttackPct: 0.205},
}
