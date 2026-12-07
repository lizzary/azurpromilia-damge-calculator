package kitchensecret

import "azurpromilia/combat"

const (
	strengthPctPerStack = .075
	durationMS          = 20000
	maxStacks           = 3
)

var Spirit = combat.Accessory{
	Rarity: "金色", Tunings: []int{0},
	New: func(combat.Attachment) combat.Card { return &card{} },
	Definition: combat.Definition{
		ID: "kitchensecret", Name: "厨房的秘密", Role: "猛攻", Levels: levels,
		Parameters: map[string]float64{
			"strengthPctPerStack": strengthPctPerStack,
			"durationMS":          durationMS,
			"maxStacks":           maxStacks,
		},
	},
}

// 国服灵子 10037，各可选等级的面板原值。
var levels = map[int]combat.Stats{
	1:   {Attack: 78, Defense: 18, HP: 430, Strength: 41},
	10:  {Attack: 130, Defense: 30, HP: 718, Strength: 63},
	20:  {Attack: 187, Defense: 43, HP: 1038, Strength: 86},
	30:  {Attack: 245, Defense: 56, HP: 1358, Strength: 109},
	40:  {Attack: 303, Defense: 69, HP: 1679, Strength: 132},
	50:  {Attack: 361, Defense: 82, HP: 1999, Strength: 155},
	60:  {Attack: 419, Defense: 95, HP: 2319, Strength: 178},
	70:  {Attack: 477, Defense: 109, HP: 2639, Strength: 201},
	80:  {Attack: 534, Defense: 122, HP: 2960, Strength: 224},
	90:  {Attack: 592, Defense: 135, HP: 3280, Strength: 247},
	100: {Attack: 650, Defense: 148, HP: 3600, Strength: 270},
}
