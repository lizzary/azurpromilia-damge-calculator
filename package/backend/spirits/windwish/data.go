package windwish

import "azurpromilia/combat"

const (
	name                = "风语之愿"
	strengthPctPerStack = .03
	maxStacks           = 4
	durationMS          = 6000
)

var Spirit = combat.Accessory{
	Rarity:  "紫色",
	Tunings: []int{0},
	New:     func(combat.Attachment) combat.Card { return &card{} },
	Definition: combat.Definition{
		ID: "windwish", Name: name, Role: "猛攻", Levels: levels,
		Parameters: map[string]float64{"strengthPctPerStack": strengthPctPerStack, "maxStacks": maxStacks, "durationMS": durationMS},
	},
}

// 国服灵子 10084，各可选等级的面板原值。
var levels = map[int]combat.Stats{
	1:   {Attack: 59, Defense: 14, HP: 309, Strength: 31},
	10:  {Attack: 98, Defense: 24, HP: 517, Strength: 48},
	20:  {Attack: 142, Defense: 35, HP: 748, Strength: 66},
	30:  {Attack: 186, Defense: 45, HP: 978, Strength: 83},
	40:  {Attack: 229, Defense: 56, HP: 1209, Strength: 100},
	50:  {Attack: 273, Defense: 67, HP: 1439, Strength: 118},
	60:  {Attack: 317, Defense: 77, HP: 1670, Strength: 135},
	70:  {Attack: 361, Defense: 88, HP: 1900, Strength: 153},
	80:  {Attack: 404, Defense: 99, HP: 2131, Strength: 170},
	90:  {Attack: 448, Defense: 109, HP: 2361, Strength: 188},
	100: {Attack: 492, Defense: 120, HP: 2592, Strength: 205},
}
