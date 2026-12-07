package wovenwarmth

import "azurpromilia/combat"

const (
	name            = "编织温暖"
	defensePct      = .06
	healingReceived = .05
	durationMS      = 8000
)

var Spirit = combat.Accessory{
	Rarity: "紫色", Tunings: []int{0},
	New: func(combat.Attachment) combat.Card { return &card{} },
	Definition: combat.Definition{
		ID: "wovenwarmth", Name: name, Levels: levels,
		Parameters: map[string]float64{
			"defensePct":      defensePct,
			"healingReceived": healingReceived,
			"durationMS":      durationMS,
		},
	},
}

// 国服灵子 10217，各可选等级的面板原值。
var levels = map[int]combat.Stats{
	1:   {Attack: 53, Defense: 13, HP: 301, DefensePct: 0.0252},
	10:  {Attack: 89, Defense: 22, HP: 503, DefensePct: 0.0395},
	20:  {Attack: 128, Defense: 32, HP: 727, DefensePct: 0.0538},
	30:  {Attack: 168, Defense: 42, HP: 951, DefensePct: 0.068},
	40:  {Attack: 208, Defense: 52, HP: 1175, DefensePct: 0.0823},
	50:  {Attack: 247, Defense: 62, HP: 1399, DefensePct: 0.0966},
	60:  {Attack: 287, Defense: 72, HP: 1623, DefensePct: 0.1109},
	70:  {Attack: 326, Defense: 82, HP: 1848, DefensePct: 0.1252},
	80:  {Attack: 366, Defense: 92, HP: 2072, DefensePct: 0.1394},
	90:  {Attack: 405, Defense: 102, HP: 2296, DefensePct: 0.1537},
	100: {Attack: 445, Defense: 112, HP: 2520, DefensePct: 0.168},
}
