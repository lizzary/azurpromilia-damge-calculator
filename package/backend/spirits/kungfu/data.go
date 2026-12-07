package kungfu

import "azurpromilia/combat"

const (
	name          = "功夫是这样的！"
	requiredMarks = 2
	attackPct     = 0.09
	durationMS    = 12000
)

var Spirit = combat.Accessory{
	Rarity: "紫色", Tunings: []int{0},
	New: func(combat.Attachment) combat.Card { return card{} },
	Definition: combat.Definition{
		ID: "kungfu", Name: name, Role: "增幅", Levels: levels,
		Parameters: map[string]float64{
			"requiredMarks": requiredMarks,
			"attackPct":     attackPct,
			"durationMS":    durationMS,
		},
	},
}

// 国服灵子 10011，定弦 0 的可选等级面板。
var levels = map[int]combat.Stats{
	1:   {Attack: 59, Defense: 13, HP: 322, HPPct: 0.0338},
	10:  {Attack: 98, Defense: 22, HP: 539, HPPct: 0.0529},
	20:  {Attack: 142, Defense: 31, HP: 779, HPPct: 0.072},
	30:  {Attack: 186, Defense: 41, HP: 1019, HPPct: 0.0911},
	40:  {Attack: 229, Defense: 50, HP: 1259, HPPct: 0.1103},
	50:  {Attack: 273, Defense: 60, HP: 1499, HPPct: 0.1294},
	60:  {Attack: 317, Defense: 70, HP: 1739, HPPct: 0.1485},
	70:  {Attack: 361, Defense: 79, HP: 1980, HPPct: 0.1676},
	80:  {Attack: 404, Defense: 89, HP: 2220, HPPct: 0.1868},
	90:  {Attack: 448, Defense: 98, HP: 2460, HPPct: 0.2059},
	100: {Attack: 492, Defense: 108, HP: 2700, HPPct: 0.225},
}
