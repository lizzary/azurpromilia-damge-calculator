package arrowedge

import "azurpromilia/combat"

const (
	damageBonus = .16
	durationMS  = 24000
)

var Spirit = combat.Accessory{
	Rarity:  "金色",
	Tunings: []int{0},
	New:     func(combat.Attachment) combat.Card { return &card{actions: make(map[combat.Action]bool)} },
	Definition: combat.Definition{
		ID: "arrowedge", Name: "利箭锋芒", Levels: levels,
		Parameters: map[string]float64{"damage": damageBonus, "durationMS": durationMS},
	},
}

// 国服灵子 10221，各可选等级的面板原值。
var levels = map[int]combat.Stats{
	1:   {Attack: 66, Defense: 16, HP: 352, CritDamage: 0.0638},
	10:  {Attack: 111, Defense: 27, HP: 589, CritDamage: 0.0999},
	20:  {Attack: 160, Defense: 39, HP: 851, CritDamage: 0.136},
	30:  {Attack: 209, Defense: 51, HP: 1114, CritDamage: 0.1721},
	40:  {Attack: 259, Defense: 63, HP: 1377, CritDamage: 0.2083},
	50:  {Attack: 308, Defense: 76, HP: 1639, CritDamage: 0.2444},
	60:  {Attack: 358, Defense: 88, HP: 1902, CritDamage: 0.2805},
	70:  {Attack: 407, Defense: 100, HP: 2164, CritDamage: 0.3166},
	80:  {Attack: 456, Defense: 112, HP: 2427, CritDamage: 0.3528},
	90:  {Attack: 506, Defense: 124, HP: 2689, CritDamage: 0.3889},
	100: {Attack: 555, Defense: 136, HP: 2952, CritDamage: 0.425},
}
