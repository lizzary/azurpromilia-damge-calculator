package eveningmemory

import "azurpromilia/combat"

const (
	name          = "星晚的追忆"
	requiredMarks = 2
	skillBonus    = 0.135
)

var Spirit = combat.Accessory{
	Rarity: "紫色", Tunings: []int{0},
	New: func(combat.Attachment) combat.Card { return card{} },
	Definition: combat.Definition{
		ID: "eveningmemory", Name: name, Role: "猛攻", Levels: levels,
		Parameters: map[string]float64{
			"requiredMarks": requiredMarks,
			"skillBonus":    skillBonus,
		},
	},
}

// 国服灵子 10078，定弦 0 的可选等级面板。
var levels = map[int]combat.Stats{
	1:   {Attack: 59, Defense: 13, HP: 322, Strength: 31},
	10:  {Attack: 98, Defense: 22, HP: 539, Strength: 48},
	20:  {Attack: 142, Defense: 31, HP: 779, Strength: 66},
	30:  {Attack: 186, Defense: 41, HP: 1019, Strength: 83},
	40:  {Attack: 229, Defense: 50, HP: 1259, Strength: 100},
	50:  {Attack: 273, Defense: 60, HP: 1499, Strength: 118},
	60:  {Attack: 317, Defense: 70, HP: 1739, Strength: 135},
	70:  {Attack: 361, Defense: 79, HP: 1980, Strength: 153},
	80:  {Attack: 404, Defense: 89, HP: 2220, Strength: 170},
	90:  {Attack: 448, Defense: 98, HP: 2460, Strength: 188},
	100: {Attack: 492, Defense: 108, HP: 2700, Strength: 205},
}
