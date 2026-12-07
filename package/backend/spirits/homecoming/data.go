package homecoming

import "azurpromilia/combat"

const (
	name             = "归来"
	breakPctPerStack = .034
	maxStacks        = 5
	durationMS       = 4000
)

var Spirit = combat.Accessory{
	Rarity:  "紫色",
	Tunings: []int{0},
	New:     func(combat.Attachment) combat.Card { return &card{} },
	Definition: combat.Definition{
		ID: "homecoming", Name: name, Role: "破坏", Levels: levels,
		Parameters: map[string]float64{"breakPctPerStack": breakPctPerStack, "maxStacks": maxStacks, "durationMS": durationMS},
	},
}

// 国服灵子 10101，各可选等级的面板原值。
var levels = map[int]combat.Stats{
	1:   {Attack: 59, Defense: 13, HP: 322, BreakPower: 20},
	10:  {Attack: 98, Defense: 22, HP: 539, BreakPower: 32},
	20:  {Attack: 142, Defense: 31, HP: 779, BreakPower: 43},
	30:  {Attack: 186, Defense: 41, HP: 1019, BreakPower: 55},
	40:  {Attack: 229, Defense: 50, HP: 1259, BreakPower: 66},
	50:  {Attack: 273, Defense: 60, HP: 1499, BreakPower: 78},
	60:  {Attack: 317, Defense: 70, HP: 1739, BreakPower: 89},
	70:  {Attack: 361, Defense: 79, HP: 1980, BreakPower: 101},
	80:  {Attack: 404, Defense: 89, HP: 2220, BreakPower: 112},
	90:  {Attack: 448, Defense: 98, HP: 2460, BreakPower: 124},
	100: {Attack: 492, Defense: 108, HP: 2700, BreakPower: 135},
}
