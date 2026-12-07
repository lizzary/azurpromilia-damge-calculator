package maidrest

import "azurpromilia/combat"

const (
	name        = "女仆的疗养日"
	heavyDamage = .12
	durationMS  = 5000
)

var Spirit = combat.Accessory{
	Rarity:  "紫色",
	Tunings: []int{0},
	New:     func(combat.Attachment) combat.Card { return &card{} },
	Definition: combat.Definition{
		ID: "maidrest", Name: name, Role: "破坏", Levels: levels,
		Parameters: map[string]float64{"heavyDamage": heavyDamage, "durationMS": durationMS},
	},
}

// 国服灵子 10130，各可选等级的面板原值。
var levels = map[int]combat.Stats{
	1:   {Attack: 57, Defense: 14, HP: 322, BreakPower: 20},
	10:  {Attack: 95, Defense: 24, HP: 539, BreakPower: 32},
	20:  {Attack: 138, Defense: 35, HP: 779, BreakPower: 43},
	30:  {Attack: 180, Defense: 45, HP: 1019, BreakPower: 55},
	40:  {Attack: 222, Defense: 56, HP: 1259, BreakPower: 66},
	50:  {Attack: 265, Defense: 67, HP: 1499, BreakPower: 78},
	60:  {Attack: 307, Defense: 77, HP: 1739, BreakPower: 89},
	70:  {Attack: 350, Defense: 88, HP: 1980, BreakPower: 101},
	80:  {Attack: 392, Defense: 99, HP: 2220, BreakPower: 112},
	90:  {Attack: 435, Defense: 109, HP: 2460, BreakPower: 124},
	100: {Attack: 477, Defense: 120, HP: 2700, BreakPower: 135},
}
