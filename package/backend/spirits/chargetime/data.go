package chargetime

import "azurpromilia/combat"

const (
	breakPct    = .18
	breakMS     = 6000
	heavyDamage = .14
	damageMS    = 24000
)

var Spirit = combat.Accessory{
	Rarity:  "金色",
	Tunings: []int{0},
	New:     func(combat.Attachment) combat.Card { return &card{} },
	Definition: combat.Definition{
		ID: "chargetime", Name: "充能时间", Role: "破坏", Levels: levels,
		Parameters: map[string]float64{"heavyBreakEfficiency": breakPct, "breakDurationMS": breakMS, "heavyDamage": heavyDamage, "damageDurationMS": damageMS},
	},
}

// 国服灵子 10147，各可选等级的面板原值。
var levels = map[int]combat.Stats{
	1:   {Attack: 76, Defense: 19, HP: 430, BreakPower: 27},
	10:  {Attack: 127, Defense: 32, HP: 718, BreakPower: 42},
	20:  {Attack: 183, Defense: 46, HP: 1038, BreakPower: 58},
	30:  {Attack: 240, Defense: 60, HP: 1358, BreakPower: 73},
	40:  {Attack: 296, Defense: 75, HP: 1679, BreakPower: 88},
	50:  {Attack: 353, Defense: 89, HP: 1999, BreakPower: 104},
	60:  {Attack: 409, Defense: 103, HP: 2319, BreakPower: 119},
	70:  {Attack: 466, Defense: 117, HP: 2639, BreakPower: 134},
	80:  {Attack: 522, Defense: 132, HP: 2960, BreakPower: 149},
	90:  {Attack: 579, Defense: 146, HP: 3280, BreakPower: 165},
	100: {Attack: 635, Defense: 160, HP: 3600, BreakPower: 180},
}
