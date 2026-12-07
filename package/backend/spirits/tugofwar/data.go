package tugofwar

import "azurpromilia/combat"

const (
	name       = "拉锯！战！"
	attackPct  = .09
	cooldownMS = 12000
	durationMS = 15000
)

var Spirit = combat.Accessory{
	Rarity: "紫色", Tunings: []int{0},
	New: func(combat.Attachment) combat.Card { return &card{} },
	Definition: combat.Definition{
		ID: "tugofwar", Name: name, Levels: levels,
		Parameters: map[string]float64{
			"attackPct":  attackPct,
			"cooldownMS": cooldownMS,
			"durationMS": durationMS,
		},
	},
}

// 国服灵子 10222，各可选等级的面板原值。
var levels = map[int]combat.Stats{
	1:   {Attack: 55, Defense: 13, HP: 288, AttackPct: 0.0252},
	10:  {Attack: 92, Defense: 22, HP: 481, AttackPct: 0.0395},
	20:  {Attack: 133, Defense: 32, HP: 696, AttackPct: 0.0538},
	30:  {Attack: 174, Defense: 42, HP: 910, AttackPct: 0.068},
	40:  {Attack: 215, Defense: 52, HP: 1125, AttackPct: 0.0823},
	50:  {Attack: 255, Defense: 62, HP: 1339, AttackPct: 0.0966},
	60:  {Attack: 296, Defense: 72, HP: 1554, AttackPct: 0.1109},
	70:  {Attack: 337, Defense: 82, HP: 1768, AttackPct: 0.1252},
	80:  {Attack: 378, Defense: 92, HP: 1983, AttackPct: 0.1394},
	90:  {Attack: 419, Defense: 102, HP: 2197, AttackPct: 0.1537},
	100: {Attack: 460, Defense: 112, HP: 2412, AttackPct: 0.168},
}
