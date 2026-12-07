package catchsparkle

import "azurpromilia/combat"

const (
	attackPct  = .16
	recoveryMS = 2000
)

var Spirit = combat.Accessory{
	Rarity:  "金色",
	Tunings: []int{0},
	New:     func(combat.Attachment) combat.Card { return &card{} },
	Definition: combat.Definition{
		ID: "catchsparkle", Name: "捕捉「闪亮」", Levels: levels,
		Parameters: map[string]float64{"attackPct": attackPct, "recoveryMS": recoveryMS},
	},
}

// 国服灵子 10220，各可选等级的面板原值。
var levels = map[int]combat.Stats{
	1:   {Attack: 66, Defense: 16, HP: 352, AttackPct: 0.0308},
	10:  {Attack: 111, Defense: 27, HP: 589, AttackPct: 0.0482},
	20:  {Attack: 160, Defense: 39, HP: 851, AttackPct: 0.0656},
	30:  {Attack: 209, Defense: 51, HP: 1114, AttackPct: 0.083},
	40:  {Attack: 259, Defense: 63, HP: 1377, AttackPct: 0.1005},
	50:  {Attack: 308, Defense: 76, HP: 1639, AttackPct: 0.1179},
	60:  {Attack: 358, Defense: 88, HP: 1902, AttackPct: 0.1353},
	70:  {Attack: 407, Defense: 100, HP: 2164, AttackPct: 0.1527},
	80:  {Attack: 456, Defense: 112, HP: 2427, AttackPct: 0.1702},
	90:  {Attack: 506, Defense: 124, HP: 2689, AttackPct: 0.1876},
	100: {Attack: 555, Defense: 136, HP: 2952, AttackPct: 0.205},
}
