package dreampledge

import "azurpromilia/combat"

const (
	attackPctPerStack = .044
	durationMS        = 20000
	maxStacks         = 5
	cooldownMS        = 2800
)

var Spirit = combat.Accessory{
	Rarity: "金色", Tunings: []int{0},
	New: func(combat.Attachment) combat.Card { return &card{} },
	Definition: combat.Definition{
		ID: "dreampledge", Name: "一梦千约", Role: "增幅", Levels: levels,
		Parameters: map[string]float64{
			"attackPctPerStack": attackPctPerStack,
			"durationMS":        durationMS,
			"maxStacks":         maxStacks,
			"cooldownMS":        cooldownMS,
		},
	},
}

// 国服灵子 10083，各可选等级的面板原值。
var levels = map[int]combat.Stats{
	1:   {Attack: 76, Defense: 21, HP: 417, Strength: 41},
	10:  {Attack: 127, Defense: 35, HP: 697, Strength: 63},
	20:  {Attack: 183, Defense: 50, HP: 1007, Strength: 86},
	30:  {Attack: 240, Defense: 65, HP: 1318, Strength: 109},
	40:  {Attack: 296, Defense: 81, HP: 1628, Strength: 132},
	50:  {Attack: 353, Defense: 96, HP: 1939, Strength: 155},
	60:  {Attack: 409, Defense: 111, HP: 2250, Strength: 178},
	70:  {Attack: 466, Defense: 127, HP: 2560, Strength: 201},
	80:  {Attack: 522, Defense: 142, HP: 2871, Strength: 224},
	90:  {Attack: 579, Defense: 158, HP: 3181, Strength: 247},
	100: {Attack: 635, Defense: 173, HP: 3492, Strength: 270},
}
