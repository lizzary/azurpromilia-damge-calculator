package rebirth

import "azurpromilia/combat"

const (
	windowMS   = 6000
	attackPct  = .18
	durationMS = 20000
)

var Spirit = combat.Accessory{
	Rarity:  "金色",
	Tunings: []int{0},
	New:     func(combat.Attachment) combat.Card { return &card{} },
	Definition: combat.Definition{
		ID: "rebirth", Name: "新生", Role: "赋予", Levels: levels,
		Parameters: map[string]float64{"heavyWindowMS": windowMS, "attackPct": attackPct, "durationMS": durationMS},
	},
}

// 国服灵子 10146，各可选等级的面板原值。
var levels = map[int]combat.Stats{
	1:   {Attack: 74, Defense: 19, HP: 443, HPPct: 0.045},
	10:  {Attack: 124, Defense: 32, HP: 740, HPPct: 0.0705},
	20:  {Attack: 179, Defense: 46, HP: 1069, HPPct: 0.096},
	30:  {Attack: 234, Defense: 60, HP: 1399, HPPct: 0.1215},
	40:  {Attack: 289, Defense: 75, HP: 1729, HPPct: 0.147},
	50:  {Attack: 344, Defense: 89, HP: 2059, HPPct: 0.1725},
	60:  {Attack: 399, Defense: 103, HP: 2389, HPPct: 0.198},
	70:  {Attack: 455, Defense: 117, HP: 2719, HPPct: 0.2235},
	80:  {Attack: 510, Defense: 132, HP: 3048, HPPct: 0.249},
	90:  {Attack: 565, Defense: 146, HP: 3378, HPPct: 0.2745},
	100: {Attack: 620, Defense: 160, HP: 3708, HPPct: 0.3},
}
