package impatience

import "azurpromilia/combat"

const (
	marksPerProc = 2
	strengthPct  = .10
	durationMS   = 15000
)

var Spirit = combat.Accessory{
	Rarity:  "金色",
	Tunings: []int{0},
	New:     func(combat.Attachment) combat.Card { return &card{} },
	Definition: combat.Definition{
		ID: "impatience", Name: "迫不及待", Levels: levels,
		Parameters: map[string]float64{"marksPerProc": marksPerProc, "strengthPct": strengthPct, "durationMS": durationMS},
	},
}

// 国服灵子 10219，各可选等级的面板原值。
var levels = map[int]combat.Stats{
	1:   {Attack: 66, Defense: 15, HP: 365, Strength: 35},
	10:  {Attack: 111, Defense: 25, HP: 610, Strength: 54},
	20:  {Attack: 160, Defense: 36, HP: 883, Strength: 74},
	30:  {Attack: 209, Defense: 47, HP: 1155, Strength: 93},
	40:  {Attack: 259, Defense: 58, HP: 1427, Strength: 113},
	50:  {Attack: 308, Defense: 69, HP: 1699, Strength: 132},
	60:  {Attack: 358, Defense: 80, HP: 1971, Strength: 152},
	70:  {Attack: 407, Defense: 91, HP: 2243, Strength: 171},
	80:  {Attack: 456, Defense: 102, HP: 2516, Strength: 191},
	90:  {Attack: 506, Defense: 113, HP: 2788, Strength: 210},
	100: {Attack: 555, Defense: 124, HP: 3060, Strength: 230},
}
