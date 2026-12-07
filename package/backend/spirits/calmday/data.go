package calmday

import "azurpromilia/combat"

const (
	name        = "今日风平浪静"
	attackPct   = .045
	damageBonus = .045
	durationMS  = 15000
)

var Spirit = combat.Accessory{
	Rarity: "紫色", Tunings: []int{0},
	New: func(combat.Attachment) combat.Card { return &card{} },
	Definition: combat.Definition{
		ID: "calmday", Name: name, Levels: levels,
		Parameters: map[string]float64{
			"attackPct":   attackPct,
			"damageBonus": damageBonus,
			"durationMS":  durationMS,
		},
	},
}

// 国服灵子 10252，各可选等级的面板原值。
var levels = map[int]combat.Stats{
	1:   {Attack: 53, Defense: 13, HP: 301, AttackPct: 0.0252},
	10:  {Attack: 89, Defense: 22, HP: 503, AttackPct: 0.0395},
	20:  {Attack: 128, Defense: 32, HP: 727, AttackPct: 0.0538},
	30:  {Attack: 168, Defense: 42, HP: 951, AttackPct: 0.068},
	40:  {Attack: 208, Defense: 52, HP: 1175, AttackPct: 0.0823},
	50:  {Attack: 247, Defense: 62, HP: 1399, AttackPct: 0.0966},
	60:  {Attack: 287, Defense: 72, HP: 1623, AttackPct: 0.1109},
	70:  {Attack: 326, Defense: 82, HP: 1848, AttackPct: 0.1252},
	80:  {Attack: 366, Defense: 92, HP: 2072, AttackPct: 0.1394},
	90:  {Attack: 405, Defense: 102, HP: 2296, AttackPct: 0.1537},
	100: {Attack: 445, Defense: 112, HP: 2520, AttackPct: 0.168},
}
