package waitfordinner

import "azurpromilia/combat"

const (
	name       = "美味稍等片刻"
	attackPct  = .045
	durationMS = 24000
)

var Spirit = combat.Accessory{
	Rarity: "紫色", Tunings: []int{0},
	New: func(combat.Attachment) combat.Card { return &card{} },
	Definition: combat.Definition{
		ID: "waitfordinner", Name: name, Levels: levels,
		Parameters: map[string]float64{
			"attackPct":  attackPct,
			"durationMS": durationMS,
		},
	},
}

// 国服灵子 10225，各可选等级的面板原值。
var levels = map[int]combat.Stats{
	1:   {Attack: 53, Defense: 13, HP: 301, Strength: 29},
	10:  {Attack: 89, Defense: 22, HP: 503, Strength: 45},
	20:  {Attack: 128, Defense: 32, HP: 727, Strength: 61},
	30:  {Attack: 168, Defense: 42, HP: 951, Strength: 77},
	40:  {Attack: 208, Defense: 52, HP: 1175, Strength: 93},
	50:  {Attack: 247, Defense: 62, HP: 1399, Strength: 109},
	60:  {Attack: 287, Defense: 72, HP: 1623, Strength: 125},
	70:  {Attack: 326, Defense: 82, HP: 1848, Strength: 142},
	80:  {Attack: 366, Defense: 92, HP: 2072, Strength: 158},
	90:  {Attack: 405, Defense: 102, HP: 2296, Strength: 174},
	100: {Attack: 445, Defense: 112, HP: 2520, Strength: 190},
}
