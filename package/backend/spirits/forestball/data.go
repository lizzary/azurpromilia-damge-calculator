package forestball

import "azurpromilia/combat"

const (
	name            = "林间舞会"
	damageBonus     = .10
	damageReduction = .10
	durationMS      = 24000
)

var Spirit = combat.Accessory{
	Rarity: "金色", Tunings: []int{0},
	New: func(combat.Attachment) combat.Card { return &card{} },
	Definition: combat.Definition{
		ID: "forestball", Name: name, Role: "赋予", Levels: levels,
		Parameters: map[string]float64{
			"damageBonus":     damageBonus,
			"damageReduction": damageReduction,
			"durationMS":      durationMS,
		},
	},
}

// 国服灵子 10240，各可选等级的面板原值。
var levels = map[int]combat.Stats{
	1:   {Attack: 72, Defense: 18, HP: 408, HPPct: 0.0428},
	10:  {Attack: 120, Defense: 30, HP: 682, HPPct: 0.067},
	20:  {Attack: 174, Defense: 44, HP: 986, HPPct: 0.0912},
	30:  {Attack: 228, Defense: 57, HP: 1291, HPPct: 0.1154},
	40:  {Attack: 282, Defense: 71, HP: 1595, HPPct: 0.1397},
	50:  {Attack: 335, Defense: 84, HP: 1899, HPPct: 0.1639},
	60:  {Attack: 389, Defense: 98, HP: 2203, HPPct: 0.1881},
	70:  {Attack: 443, Defense: 111, HP: 2507, HPPct: 0.2123},
	80:  {Attack: 497, Defense: 125, HP: 2812, HPPct: 0.2366},
	90:  {Attack: 550, Defense: 138, HP: 3116, HPPct: 0.2608},
	100: {Attack: 604, Defense: 152, HP: 3420, HPPct: 0.285},
}
